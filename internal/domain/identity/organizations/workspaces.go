package organizations

import (
	"context"
	"errors"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	entorganizationrole "github.com/getsphericon/sphericon/ent/organizationrole"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/organizationname"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

var (
	// ErrNotChosen refuses a creator who owns several Organizations and names none.
	ErrNotChosen = validation.RefuseField(fieldname.OrganizationID, "organizations: the Organization of the Workspace is not chosen", i18n.ErrorsOrganizationNotChosen)
	// ErrNameRequired refuses a creator who owns no Organization and names none of their own.
	ErrNameRequired = validation.RefuseField(fieldname.OrganizationName, "organizations: the new Organization has no name", i18n.ErrorsOrganizationNameRequired)
	// ErrSuspendedWorkspace refuses, on saas, a Workspace beside a suspended one (ADR 0411), so that
	// a suspended sender does not go on from the next.
	ErrSuspendedWorkspace = validation.Conflict("organizations: a Workspace of the Organization is suspended", i18n.ErrorsWorkspaceSuspendedInOrganization).
				Coded(validation.CodeWorkspaceSuspendedInOrganization)
	// ErrWorkspaceNotFound is a Workspace that is not a live one of the caller's Organization.
	ErrWorkspaceNotFound = validation.NotFound("organizations: workspace not found", i18n.ErrorsWorkspaceNotFound)
)

// CreateWorkspaceInput is a Workspace to create: its Verified Owner and its name, with the
// Organization it goes to where the creator has a say (saas): the one of theirs they chose, nil
// when they chose none, and the name of a new one for a creator who owns none.
type CreateWorkspaceInput struct {
	Creator          *ent.User
	Name             string
	OrganizationID   *int64
	OrganizationName string
	// By is who creates it for the Creator, an Organization token; nil when the Creator does.
	By *events.Actor
}

// CreateWorkspaceIn creates the Workspace in describes in tx, the transaction of the bus, with its
// Owner and the default Send cap (memberships.CreateWorkspaceIn), in the Organization the rules of
// ADR 0411 put it in. Every surface that creates a Workspace goes through it, the first one of a
// Sign-up apart (signup.Naming), whose Organization is new.
//
// A selfhosted Instance has one Organization, which every Workspace joins, made here when there is
// none; naming another is ErrNotFound. On saas the creator is an Organization Owner of the one they
// name (ErrNotFound without a role there, memberships.ErrOrganizationOwnerRequired for a Billing member) or of the only one
// they own; who owns several names one (ErrNotChosen), who owns none names a new one of theirs
// (ErrNameRequired). There it is refused with ErrSuspendedWorkspace while a live Workspace of the
// Organization is suspended.
func (m *Module) CreateWorkspaceIn(ctx context.Context, tx *ent.Client, in CreateWorkspaceInput) (*ent.Workspace, error) {
	name, err := validation.Name(in.Name)
	if err != nil {
		return nil, err
	}
	owner, err := m.LockHomeIn(ctx, tx, in.Creator)
	if err != nil {
		return nil, err
	}
	home, err := m.chooseIn(ctx, tx, owner, name, in)
	if err != nil {
		return nil, err
	}
	if m.mode.SaaS() {
		if err := refuseBesideSuspendedIn(ctx, tx, home); err != nil {
			return nil, err
		}
	}
	sendCap, err := m.defaultSendCap.StartingIn(ctx, tx)
	if err != nil {
		return nil, err
	}
	return m.memberships.CreateWorkspaceIn(ctx, tx, memberships.CreateWorkspaceInput{
		Creator: in.Creator, Name: name, SendCap: sendCap, OrganizationID: home, By: in.By,
	})
}

// chooseIn is the Organization the Workspace named name goes to, under the lock of LockHomeIn,
// which answered owner.
func (m *Module) chooseIn(ctx context.Context, tx *ent.Client, owner *ent.User, name string, in CreateWorkspaceInput) (int64, error) {
	if !m.mode.SaaS() {
		home, err := m.homeIn(ctx, tx, owner, name)
		if err == nil && in.OrganizationID != nil && *in.OrganizationID != home {
			return 0, ErrNotFound
		}
		return home, err
	}
	roles := tx.OrganizationRole.Query().Where(entorganizationrole.UserID(in.Creator.ID))
	if in.OrganizationID != nil {
		held, err := roles.Where(entorganizationrole.OrganizationID(*in.OrganizationID)).Only(ctx)
		if ent.IsNotFound(err) {
			return 0, ErrNotFound
		}
		if err != nil {
			return 0, err
		}
		if err := (Caller{Role: held.Role}).Require(orgrole.Owner); err != nil {
			return 0, err
		}
		return *in.OrganizationID, m.HoldIn(ctx, tx, *in.OrganizationID)
	}
	owned, err := roles.Where(entorganizationrole.RoleEQ(orgrole.Owner)).All(ctx)
	switch {
	case err != nil:
		return 0, err
	case len(owned) == 1:
		err := m.HoldIn(ctx, tx, owned[0].OrganizationID)
		if errors.Is(err, ErrNotFound) {
			// Deleted while the lock was waited for: the roles are read again.
			return m.chooseIn(ctx, tx, owner, name, in)
		}
		return owned[0].OrganizationID, err
	case len(owned) > 1:
		return 0, ErrNotChosen
	case strings.TrimSpace(in.OrganizationName) == "":
		return 0, ErrNameRequired
	}
	founded, err := m.FoundIn(ctx, tx, owner, in.OrganizationName)
	if err != nil {
		return 0, err
	}
	return founded.ID, nil
}

// refuseBesideSuspendedIn is ErrSuspendedWorkspace while a live Workspace of the Organization is
// suspended. It holds every Workspace of it not yet erased against a change until tx ends: a
// suspension in flight is waited for and then seen, and one that comes later waits for the
// creation, so the two do not pass each other. A deleted one is held too, which a restore may be
// making live.
func refuseBesideSuspendedIn(ctx context.Context, tx *ent.Client, organizationID int64) error {
	held, err := tx.Workspace.Query().
		Where(workspace.OrganizationID(organizationID), workspace.ErasedAtIsNil()).
		Order(ent.Asc(workspace.FieldID)).
		ForShare().
		All(ctx)
	if err != nil {
		return err
	}
	if lo.ContainsBy(held, func(w *ent.Workspace) bool { return w.DiscardedAt == nil && suspension.Is(w) }) {
		return ErrSuspendedWorkspace
	}
	return nil
}

// CreationOffer is what the creation of a Workspace asks a User besides its name: the
// Organizations they may choose among, whether they name a new one, and the name its field is
// filled in with.
type CreationOffer struct {
	Organizations []*ent.Organization
	NameRequired  bool
	Name          string
}

// CreationOffer answers what usr is asked (CreateWorkspaceIn): nothing on selfhosted.
func (m *Module) CreationOffer(ctx context.Context, usr *ent.User) (CreationOffer, error) {
	if !m.mode.SaaS() {
		return CreationOffer{}, nil
	}
	roles, err := m.RolesOf(ctx, usr.ID)
	if err != nil {
		return CreationOffer{}, err
	}
	owned := lo.FilterMap(roles, func(r *ent.OrganizationRole, _ int) (*ent.Organization, bool) {
		return r.Edges.Organization, r.Role == orgrole.Owner
	})
	if len(owned) > 0 {
		return CreationOffer{Organizations: owned}, nil
	}
	name, _ := organizationname.FromAddress(usr.Email)
	return CreationOffer{NameRequired: true, Name: name}, nil
}

// Workspace is a Workspace of an Organization with its Owners, their Users loaded.
type Workspace struct {
	Workspace *ent.Workspace
	Owners    []*ent.Membership
}

// Workspaces is every Workspace of the Organization id that is not yet erased, the oldest first.
func (m *Module) Workspaces(ctx context.Context, id int64) ([]Workspace, error) {
	found, err := m.unscoped.Workspace.Query().
		Where(workspace.OrganizationID(id), workspace.ErasedAtIsNil()).
		Order(ent.Asc(workspace.FieldCreatedAt, workspace.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	owners, err := m.memberships.OwnersOf(ctx, lo.Map(found, func(w *ent.Workspace, _ int) int64 { return w.ID })...)
	if err != nil {
		return nil, err
	}
	of := lo.GroupBy(owners, func(o *ent.Membership) int64 { return o.WorkspaceID })
	return lo.Map(found, func(w *ent.Workspace, _ int) Workspace {
		return Workspace{Workspace: w, Owners: of[w.ID]}
	}), nil
}

// TakeOwnership makes the caller an Owner of the live Workspace workspaceID of their Organization,
// whatever their Membership there was (memberships.TakeOwnershipIn), under the Workspace's lock and
// then the Owners' lock. Any other Workspace is ErrWorkspaceNotFound.
func (m *Module) TakeOwnership(ctx context.Context, c Caller, workspaceID int64) error {
	if err := c.Require(orgrole.Owner); err != nil {
		return err
	}
	s, err := m.ScopeOf(ctx, c, workspaceID)
	if err != nil {
		return err
	}
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		if err := m.HoldActorIn(ctx, ts, c); err != nil {
			return err
		}
		if err := m.LockOwnersIn(ctx, ts, c.OrganizationID); err != nil {
			return err
		}
		if err := m.RequireOwnerIn(ctx, ts, c); err != nil {
			return err
		}
		// Read again under the lock: a deletion in flight is waited for, then seen.
		ws, err := m.workspaces.Get(ctx, ts)
		if ent.IsNotFound(err) {
			return ErrWorkspaceNotFound
		}
		if err != nil {
			return err
		}
		if ws.DiscardedAt != nil {
			return ErrWorkspaceNotFound
		}
		return m.memberships.TakeOwnershipIn(ctx, ts, c.UserID, c.Actor)
	})
}

// HoldActorIn holds the User a write will reference before taking the Owners'
// lock. A token acting on its own has no User. RequireOwnerIn checks the role afterwards.
func (m *Module) HoldActorIn(ctx context.Context, tx events.InTx, c Caller) error {
	if c.UserID == 0 {
		return nil
	}
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	_, err = memberships.NewUserHold().KeyShare(ctx, u.User, c.UserID)
	if ent.IsNotFound(err) {
		return memberships.RequireOrganizationRole("", orgrole.Owner)
	}
	return err
}

// RequireOwnerIn refuses a caller who may no longer act as an Organization Owner
// (memberships.ErrOrganizationOwnerRequired), on the transaction tx: their role, and the credential they act with, are held
// against a removal and a revocation until it ends (memberships.RequireOrganizationOwnerIn). The
// Organization's row is held first (HoldIn), the order of its deletion, which ends the roles:
// ErrNotFound for a deleted one. Every write on an Organization calls it in its transaction.
func (m *Module) RequireOwnerIn(ctx context.Context, tx events.InTx, c Caller) error {
	if err := m.HoldIn(ctx, tx, c.OrganizationID); err != nil {
		return err
	}
	return m.memberships.RequireOrganizationOwnerIn(ctx, tx, c.Owner())
}

// RoleInInput is a User and an Organization.
type RoleInInput struct {
	OrganizationID int64
	UserID         int64
}

// RoleIn is the role the User has in the Organization, with the User loaded, read on the
// transaction tx; nil when they have none.
func (m *Module) RoleIn(ctx context.Context, tx events.InTx, in RoleInInput) (*ent.OrganizationRole, error) {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return nil, err
	}
	held, err := u.OrganizationRole.Query().
		Where(entorganizationrole.OrganizationID(in.OrganizationID), entorganizationrole.UserID(in.UserID)).
		WithUser().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return held, err
}

// WorkspacesInInput names Workspaces of one Organization.
type WorkspacesInInput struct {
	OrganizationID int64
	IDs            []int64
}

// WorkspacesIn loads, on the transaction tx, the Workspaces of in, which are
// of its Organization and not erased. ErrWorkspaceNotFound when one of them is none.
func (m *Module) WorkspacesIn(ctx context.Context, tx events.InTx, in WorkspacesInInput) ([]*ent.Workspace, error) {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return nil, err
	}
	found, err := u.Workspace.Query().
		Where(workspace.IDIn(in.IDs...), workspace.OrganizationID(in.OrganizationID), workspace.ErasedAtIsNil()).
		All(ctx)
	if err == nil && len(found) != len(in.IDs) {
		return nil, ErrWorkspaceNotFound
	}
	return found, err
}
