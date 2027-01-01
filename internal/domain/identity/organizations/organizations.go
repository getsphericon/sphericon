// Package organizations holds the Organizations, what every Workspace belongs to (ADR 0411): the one
// a new Workspace goes to, and the step that places the Workspaces that have none.
package organizations

import (
	"context"
	"errors"
	"fmt"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/organization"
	entorganizationrole "github.com/getsphericon/sphericon/ent/organizationrole"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/idempotencykeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationaudit"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationfeed"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/organizationname"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// The unique constraints of the tables this package writes (ADR 0106).
var _ = db.Declare(
	db.Fault("organizationrole_user_id_organization_id", "a role written with a new Organization has no other; GiveBillingMemberIn keeps the one there is"),
)

var (
	// ErrNotFound is an Organization that does not exist or in which the caller has no role: the two
	// are not told apart.
	ErrNotFound = validation.NotFound("organizations: organization not found", i18n.ErrorsOrganizationNotFound)
	// ErrRevisionChanged means a change was made on a revision the Organization has moved past (ADR
	// 0119). Nothing is written.
	ErrRevisionChanged = validation.Conflict("organizations: organization changed since it was read", i18n.ErrorsOrganizationRevisionChanged).
				Coded(validation.CodeRevisionChanged)
)

// Caller is who acts in an Organization: the User, the role they hold there and the actor its
// Organization audit log names. A credential of the Organization (ADR 0412) sets TokenID; an
// Organization token has no User.
type Caller struct {
	OrganizationID int64
	UserID         int64
	TokenID        int64
	Role           orgrole.Role
	Actor          events.Actor
}

// Require refuses a caller whose role does not allow an operation that needs the role needs: an
// Organization Owner does whatever a Billing member does (memberships.RequireOrganizationRole).
func (c Caller) Require(needs orgrole.Role) error {
	return memberships.RequireOrganizationRole(c.Role, needs)
}

// Owner is the caller as the Organization Owner who acts in one of its Workspaces. That they own it
// is checked again by what acts there.
func (c Caller) Owner() memberships.OrganizationOwner {
	return memberships.OrganizationOwner{OrganizationID: c.OrganizationID, UserID: c.UserID, TokenID: c.TokenID, Actor: c.Actor}
}

// Module decides which Organization a Workspace belongs to, makes Workspaces in one and says who
// may act in it.
type Module struct {
	mode           config.Mode
	unscoped       *scoped.Unscoped
	audit          *organizationaudit.Log
	bus            *events.Bus
	keys           *idempotencykeys.Module
	workspaces     *workspaces.Module
	memberships    *memberships.Module
	defaultSendCap *suspension.DefaultSendCap
}

// Modules are the modules the Workspaces of an Organization are read, made and changed through.
// DefaultSendCap is the Send cap a created Workspace starts with (ADR 0146).
type Modules struct {
	Keys           *idempotencykeys.Module
	Workspaces     *workspaces.Module
	Memberships    *memberships.Module
	DefaultSendCap *suspension.DefaultSendCap
}

// New builds the module with the Instance's Mode, which says how Workspaces are grouped.
func New(mode config.Mode, unscoped *scoped.Unscoped, bus *events.Bus, mods Modules) *Module {
	return &Module{mode: mode, unscoped: unscoped, bus: bus, audit: organizationaudit.New(), keys: mods.Keys,
		workspaces: mods.Workspaces, memberships: mods.Memberships, defaultSendCap: mods.DefaultSendCap}
}

// LockHomeIn takes, until tx ends, the lock under which the Organization of creator's Workspaces is
// chosen or made, and answers who owns a new one: creator, and on selfhosted the Instance's first
// User.
func (m *Module) LockHomeIn(ctx context.Context, tx *ent.Client, creator *ent.User) (*ent.User, error) {
	owner := creator
	if !m.mode.SaaS() {
		first, err := firstUser(ctx, tx)
		if err != nil {
			return nil, err
		}
		owner = first
	}
	return owner, m.lockHomeIn(ctx, tx, owner)
}

// InstanceOrganizationIn is the one Organization of a selfhosted Instance, nil while it has none,
// and always nil on saas, which has one per Owner.
func (m *Module) InstanceOrganizationIn(ctx context.Context, tx *ent.Client) (*ent.Organization, error) {
	if m.mode.SaaS() {
		return nil, nil
	}
	found, err := tx.Organization.Query().Where(organization.DeletedAtIsNil()).Order(ent.Asc(organization.FieldID)).First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return found, err
}

// NamingDue reports whether the User userID is to name an Organization (ADR 0411): they have no
// role in one and no active Membership in a live Workspace, and on selfhosted the Instance has no
// Organization yet. Nothing records that they were asked.
func (m *Module) NamingDue(ctx context.Context, userID int64) (bool, error) {
	return m.namingDue(ctx, m.unscoped, userID)
}

// NamingDueIn is NamingDue on tx, under the lock of LockHomeIn.
func (m *Module) NamingDueIn(ctx context.Context, tx *ent.Client, userID int64) (bool, error) {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return false, err
	}
	return m.namingDue(ctx, u, userID)
}

func (m *Module) namingDue(ctx context.Context, u *scoped.Unscoped, userID int64) (bool, error) {
	role, err := u.OrganizationRole.Query().Where(entorganizationrole.UserID(userID)).Exist(ctx)
	if err != nil || role {
		return false, err
	}
	member, err := u.Membership.Query().
		Where(membership.UserID(userID), membership.DeactivatedAtIsNil(), membership.HasWorkspaceWith(workspace.DiscardedAtIsNil())).
		Exist(ctx)
	if err != nil || member {
		return false, err
	}
	if m.mode.SaaS() {
		return true, nil
	}
	named, err := u.Organization.Query().Where(organization.DeletedAtIsNil()).Exist(ctx)
	return !named && err == nil, err
}

// PlaceWorkspaces gives an Organization to every Workspace not yet erased that has none: those made
// before there were Organizations, and those the release before this one makes while an Upgrade
// rolls out (ADR 0368). A selfhosted Instance gets one Organization; on saas each oldest Owner gets
// one. It runs on every start and on a schedule, each Workspace in a transaction of its own, under
// the lock a creation takes, so a second run and a run of another instance change nothing. It also
// puts into the Service feed every Organization not in it yet (organizationfeed.Feed.PositionMissing).
func (m *Module) PlaceWorkspaces(ctx context.Context) error {
	err := m.bus.WithinTx(ctx, func(tx *ent.Client) error { return organizationfeed.NewFeed().PositionMissing(ctx, tx) })
	if err != nil {
		return fmt.Errorf("position the Organizations in the feed: %w", err)
	}
	ids, err := m.unscoped.Workspace.Query().
		Where(workspace.OrganizationIDIsNil(), workspace.ErasedAtIsNil()).
		Order(ent.Asc(workspace.FieldCreatedAt, workspace.FieldID)).
		IDs(ctx)
	if err != nil {
		return fmt.Errorf("list the Workspaces with no Organization: %w", err)
	}
	for _, id := range ids {
		if err := m.Place(ctx, id); err != nil {
			return fmt.Errorf("place workspace %d in an Organization: %w", id, err)
		}
	}
	return nil
}

// Admit is the User userID as the caller of an operation of the Organization id: ErrNotFound without
// a role there, which is so of a request with no signed-in User (zero). What the role allows is
// Caller.Require's to say. The Actor is the surface's to set.
func (m *Module) Admit(ctx context.Context, userID, id int64) (Caller, error) {
	held, err := m.unscoped.OrganizationRole.Query().
		Where(entorganizationrole.OrganizationID(id), entorganizationrole.UserID(userID)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return Caller{}, ErrNotFound
	}
	if err != nil {
		return Caller{}, fmt.Errorf("read the role in organization %d: %w", id, err)
	}
	return Caller{OrganizationID: id, UserID: userID, Role: held.Role}, nil
}

// RolesOf is the roles the User has, each with its Organization loaded, the oldest Organization
// first.
func (m *Module) RolesOf(ctx context.Context, userID int64) ([]*ent.OrganizationRole, error) {
	return m.unscoped.OrganizationRole.Query().
		Where(entorganizationrole.UserID(userID)).
		WithOrganization().
		Order(ent.Asc(entorganizationrole.FieldOrganizationID)).
		All(ctx)
}

// OwnerNames are the names of the Organization Owners of each of the Organizations ids, the one
// longest in the role first. An Organization may have none.
func (m *Module) OwnerNames(ctx context.Context, ids []int64) (map[int64][]string, error) {
	owners, err := m.unscoped.OrganizationRole.Query().
		Where(entorganizationrole.OrganizationIDIn(ids...), entorganizationrole.RoleEQ(orgrole.Owner)).
		WithUser().
		Order(ent.Asc(entorganizationrole.FieldCreatedAt, entorganizationrole.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	names := map[int64][]string{}
	for _, owner := range owners {
		names[owner.OrganizationID] = append(names[owner.OrganizationID], owner.Edges.User.Name)
	}
	return names, nil
}

// Get is the live Organization id.
func (m *Module) Get(ctx context.Context, id int64) (*ent.Organization, error) {
	o, err := m.unscoped.Organization.Query().Where(organization.ID(id), organization.DeletedAtIsNil()).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrNotFound
	}
	return o, err
}

// RenameInput is the new name, and the revision of the Organization the edit was made on.
type RenameInput struct {
	Name     string
	Revision int64
}

// Rename renames the caller's Organization and records it in the Organization audit log, in one
// transaction: ErrRevisionChanged when the Organization has moved past the revision. The name it
// has already changes and records nothing. No Workspace is renamed with it.
func (m *Module) Rename(ctx context.Context, c Caller, in RenameInput) (*ent.Organization, error) {
	name, err := validation.Name(in.Name)
	if err != nil {
		return nil, err
	}
	var renamed *ent.Organization
	err = m.bus.WithinTx(ctx, func(tx *ent.Client) error {
		if err := m.LockOwnersIn(ctx, tx, c.OrganizationID); err != nil {
			return err
		}
		// Held against a concurrent rename, so the entry names the name this one replaces.
		was, err := tx.Organization.Query().Where(organization.ID(c.OrganizationID), organization.DeletedAtIsNil()).
			ForUpdate(func(o *sql.LockOptions) { o.Strength = sql.LockNoKeyUpdate }).
			Only(ctx)
		if ent.IsNotFound(err) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := m.RequireOwnerIn(ctx, tx, c); err != nil {
			return err
		}
		if was.Revision != in.Revision {
			return ErrRevisionChanged
		}
		if was.Name == name {
			renamed = was
			return nil
		}
		renamed, err = tx.Organization.UpdateOneID(was.ID).SetName(name).Save(ctx)
		if err != nil {
			return err
		}
		return m.audit.Record(ctx, tx, organizationaudit.RecordInput{
			OrganizationID: was.ID, Actor: c.Actor, Entry: organizationaudit.Rename(was.Name, name),
		})
	})
	return renamed, err
}

// Place gives an Organization to the Workspace id when it has none, as PlaceWorkspaces does, for an
// operation that needs it before that has run.
func (m *Module) Place(ctx context.Context, id int64) error {
	return m.bus.WithinTx(ctx, func(tx *ent.Client) error {
		return m.placeIn(ctx, tx, id)
	})
}

// ByID is the Organizations with the ids, by id.
func (m *Module) ByID(ctx context.Context, ids []int64) (map[int64]*ent.Organization, error) {
	found, err := m.unscoped.Organization.Query().Where(organization.IDIn(ids...)).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.KeyBy(found, func(o *ent.Organization) int64 { return o.ID }), nil
}

// placeIn places the Workspace id. On saas its Owner is the one whose Membership is oldest; a
// Workspace in its deletion window may have none left, and then gets an Organization of its own.
func (m *Module) placeIn(ctx context.Context, tx *ent.Client, id int64) error {
	owner, err := m.placingOwnerIn(ctx, tx, id)
	if err != nil {
		return err
	}
	if err := m.lockHomeIn(ctx, tx, owner); err != nil {
		return err
	}
	// Read under the lock: a run beside this one may have placed it. Its row is held from here: the
	// Organization it goes to may be made next, which takes the Service feeds' lock, and no row
	// another transaction can hold is waited for under that lock.
	ws, err := tx.Workspace.Query().
		Where(workspace.ID(id), workspace.OrganizationIDIsNil(), workspace.ErasedAtIsNil()).
		ForUpdate(func(o *sql.LockOptions) { o.Strength = sql.LockNoKeyUpdate }).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	home, err := m.homeIn(ctx, tx, owner, ws.Name)
	if err != nil {
		return err
	}
	return m.workspaces.PlaceIn(ctx, tx, id, home)
}

// placingOwnerIn is the User whose Organization the Workspace id is placed in, nil for none.
func (m *Module) placingOwnerIn(ctx context.Context, tx *ent.Client, id int64) (*ent.User, error) {
	if !m.mode.SaaS() {
		return firstUser(ctx, tx)
	}
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return nil, err
	}
	oldest, err := u.Scoped(id).Membership().Query().
		Where(memberships.OwnerRole()).
		Order(ent.Asc(membership.FieldCreatedAt, membership.FieldID)).
		WithUser().
		First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return oldest.Edges.User, nil
}

// lockHomeIn takes the lock under which the Organization of owner's Workspaces is chosen: the
// Instance's on selfhosted, which has one Organization.
func (m *Module) lockHomeIn(ctx context.Context, tx *ent.Client, owner *ent.User) error {
	var id int64
	if m.mode.SaaS() && owner != nil {
		id = owner.ID
	}
	return m.bus.LockIn(ctx, tx, postgres.OrganizationHomeKey(id))
}

// homeIn is the existing Organization of owner's Workspaces, or a new one they own, under the lock
// of lockHomeIn, held against its deletion (HoldIn). A nil owner gets an Organization nobody owns.
func (m *Module) homeIn(ctx context.Context, tx *ent.Client, owner *ent.User, workspaceName string) (int64, error) {
	homes := tx.Organization.Query().Where(organization.DeletedAtIsNil())
	if m.mode.SaaS() {
		var ownerID int64
		if owner != nil {
			ownerID = owner.ID
		}
		homes = homes.Where(organization.HasRolesWith(entorganizationrole.UserID(ownerID), entorganizationrole.RoleEQ(orgrole.Owner)))
	}
	id, err := homes.Order(ent.Asc(organization.FieldID)).FirstID(ctx)
	if err == nil {
		if err = m.HoldIn(ctx, tx, id); errors.Is(err, ErrNotFound) {
			// Deleted while the lock was waited for: there is another, or a new one.
			return m.homeIn(ctx, tx, owner, workspaceName)
		}
		return id, err
	}
	if !ent.IsNotFound(err) {
		return 0, err
	}
	name, err := m.nameIn(ctx, tx, owner, workspaceName)
	if err != nil {
		return 0, err
	}
	created, err := m.FoundIn(ctx, tx, owner, name)
	if err != nil {
		return 0, err
	}
	return created.ID, nil
}

// FoundIn makes an Organization named name that owner owns, in tx under the lock of LockHomeIn. A
// nil owner gets an Organization nobody owns.
func (m *Module) FoundIn(ctx context.Context, tx *ent.Client, owner *ent.User, name string) (*ent.Organization, error) {
	name, err := validation.Name(name)
	if err != nil {
		return nil, err
	}
	if owner != nil {
		// The owner's row is held before the Organization takes the Service feed's lock: the role
		// below refers to it, and a change of their address holds the row and then waits for that lock.
		if _, err := tx.User.Query().Where(user.ID(owner.ID)).
			ForShare(func(o *sql.LockOptions) { o.Strength = sql.LockKeyShare }).
			Only(ctx); err != nil {
			return nil, fmt.Errorf("hold the Organization's owner %d: %w", owner.ID, err)
		}
	}
	created, err := tx.Organization.Create().SetName(name).Save(ctx)
	if err != nil || owner == nil {
		return created, err
	}
	err = tx.OrganizationRole.Create().
		SetOrganizationID(created.ID).
		SetUserID(owner.ID).
		SetRole(orgrole.Owner).
		Exec(ctx)
	return created, err
}

// nameIn names a new Organization of owner (ADR 0411): by the company of their address, without one
// by the oldest Workspace they own there, and by workspaceName when they own none yet. On saas
// "there" is the Workspace named workspaceName, the first put into it: placing goes oldest first, and
// another Workspace they own may be in another Owner's Organization.
func (m *Module) nameIn(ctx context.Context, tx *ent.Client, owner *ent.User, workspaceName string) (string, error) {
	if owner == nil {
		return workspaceName, nil
	}
	if name, ok := organizationname.FromAddress(owner.Email); ok {
		return name, nil
	}
	if m.mode.SaaS() {
		return workspaceName, nil
	}
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return "", err
	}
	oldest, err := u.Membership.Query().
		Where(membership.UserID(owner.ID), memberships.OwnerRole()).
		QueryWorkspace().
		Where(workspace.ErasedAtIsNil()).
		Order(ent.Asc(workspace.FieldCreatedAt, workspace.FieldID)).
		First(ctx)
	if ent.IsNotFound(err) {
		return workspaceName, nil
	}
	if err != nil {
		return "", err
	}
	return oldest.Name, nil
}

// firstUser is the Instance's first User: the oldest one whose email is verified, nil for none.
func firstUser(ctx context.Context, tx *ent.Client) (*ent.User, error) {
	first, err := tx.User.Query().
		Where(user.EmailVerifiedAtNotNil()).
		Order(ent.Asc(user.FieldCreatedAt, user.FieldID)).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return first, err
}
