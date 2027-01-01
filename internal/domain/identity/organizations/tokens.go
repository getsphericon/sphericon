package organizations

// What an Organization token does with its Organization's Workspaces (ADR 0412): the Caller of
// these carries the token as its Actor and no User.

import (
	"context"
	"errors"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent/user"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	entorganizationrole "github.com/getsphericon/sphericon/ent/organizationrole"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/operation"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

var (
	// ErrNamedNotAnOwner refuses a Workspace's Owner who is no Organization Owner of its Organization.
	ErrNamedNotAnOwner = validation.RefuseField(fieldname.OwnerEmail, "organizations: the Owner named is no Organization Owner", i18n.ErrorsOrganizationWorkspaceOwnerNotOwner)
	// ErrNoOwner refuses a Workspace in an Organization that has no Organization Owner to own it.
	ErrNoOwner = validation.Conflict("organizations: the Organization has no Organization Owner", i18n.ErrorsOrganizationHasNoOwner)
)

// TokenWorkspaceInput is a Workspace an Organization token creates: its name and who is to own it,
// the person with the address OwnerEmail, or when it is nil the person MadeByID, who made the token,
// nil once they are deleted. Also runs in the transaction of the creation on the new Workspace's
// scope, which acts as the caller.
type TokenWorkspaceInput struct {
	Name       string
	OwnerEmail *string
	MadeByID   *int64
	Also       func(context.Context, *scoped.Scoped) error
}

// CreateWorkspaceByToken creates a Workspace in the caller's Organization by the rules of the
// frontend (CreateWorkspaceIn). A Workspace needs an Owner and a token is no person: the Owner named
// is an Organization Owner (ErrNamedNotAnOwner), by default the person who made the token while they
// still are one, otherwise the oldest.
//
// Under an Idempotency-Key the Workspace is made once (ADR 0245): an attempt that takes over one
// whose answer was lost gets the Workspace that one made, and in.Also does not run.
func (m *Module) CreateWorkspaceByToken(ctx context.Context, c Caller, in TokenWorkspaceInput) (*ent.Workspace, error) {
	var created *ent.Workspace
	err := m.bus.WithinTx(ctx, func(tx *ent.Client) error {
		rows, err := m.bus.UnscopedIn(tx)
		if err != nil {
			return err
		}
		key := operation.OrganizationFromContext(ctx)
		if key != 0 {
			made, err := m.keys.MadeWorkspace(ctx, rows, key)
			if err != nil {
				return err
			}
			if made != nil {
				if err := m.RequireOwnerIn(ctx, tx, c); err != nil {
					return err
				}
				created, err = tx.Workspace.Query().Where(workspace.ID(*made), workspace.OrganizationID(c.OrganizationID)).Only(ctx)
				return err
			}
		}
		owner, err := m.ownerForIn(ctx, tx, c, in)
		if err != nil {
			return err
		}
		created, err = m.CreateWorkspaceIn(ctx, tx, CreateWorkspaceInput{
			Creator: owner, Name: in.Name, OrganizationID: &c.OrganizationID, By: &c.Actor,
		})
		if err != nil {
			return err
		}
		if key != 0 {
			if err := m.keys.KeepWorkspace(ctx, rows, key, created.ID); err != nil {
				return err
			}
		}
		s, err := m.bus.JoinIn(tx, m.bus.Act(scoped.New(tx, created.ID), c.Actor))
		if err != nil {
			return err
		}
		return in.Also(ctx, s)
	})
	return created, err
}

// errPreviewed rolls back the creation PreviewWorkspaceByToken ran.
var errPreviewed = errors.New("organizations: previewed")

// PreviewWorkspaceByToken is who would own the Workspace CreateWorkspaceByToken would create now,
// under the same refusals: it runs the creation and rolls it back. in.Also is not called.
func (m *Module) PreviewWorkspaceByToken(ctx context.Context, c Caller, in TokenWorkspaceInput) (*ent.User, error) {
	var owner *ent.User
	err := m.bus.WithinTx(ctx, func(tx *ent.Client) error {
		var err error
		owner, err = m.ownerForIn(ctx, tx, c, in)
		if err != nil {
			return err
		}
		if _, err := m.CreateWorkspaceIn(ctx, tx, CreateWorkspaceInput{
			Creator: owner, Name: in.Name, OrganizationID: &c.OrganizationID, By: &c.Actor,
		}); err != nil {
			return err
		}
		return errPreviewed
	})
	if !errors.Is(err, errPreviewed) {
		return nil, err
	}
	return owner, nil
}

// ownerForIn is the Organization Owner who is to own the Workspace in describes, and takes the
// locks of the creation in the one order: the Owners' rows, the Owners' lock, the home lock
// (LockHomeIn) and then, by RequireOwnerIn, the Organization's row and the caller's token. A change
// of Owners and a User deletion take the User's row first too, and under the Owners' lock who they
// are does not change. It refuses a token revoked since the request was admitted.
func (m *Module) ownerForIn(ctx context.Context, tx *ent.Client, c Caller, in TokenWorkspaceInput) (*ent.User, error) {
	if _, err := tx.User.Query().
		Where(user.HasOrganizationRolesWith(entorganizationrole.OrganizationID(c.OrganizationID), entorganizationrole.RoleEQ(orgrole.Owner))).
		Order(ent.Asc(user.FieldID)).
		ForShare(func(o *sql.LockOptions) { o.Strength = sql.LockKeyShare }).
		All(ctx); err != nil {
		return nil, err
	}
	if err := m.LockOwnersIn(ctx, tx, c.OrganizationID); err != nil {
		return nil, err
	}
	owners, err := tx.OrganizationRole.Query().
		Where(entorganizationrole.OrganizationID(c.OrganizationID), entorganizationrole.RoleEQ(orgrole.Owner)).
		WithUser().
		Order(ent.Asc(entorganizationrole.FieldCreatedAt, entorganizationrole.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	owner, refused := chooseOwner(owners, in)
	if refused == nil {
		if _, err := m.LockHomeIn(ctx, tx, owner); err != nil {
			return nil, err
		}
	}
	if err := m.RequireOwnerIn(ctx, tx, c); err != nil {
		return nil, err
	}
	return owner, refused
}

// chooseOwner is the one of owners, the oldest first, who is to own the Workspace in describes.
func chooseOwner(owners []*ent.OrganizationRole, in TokenWorkspaceInput) (*ent.User, error) {
	if in.OwnerEmail != nil {
		address, err := emailaddress.Parse(*in.OwnerEmail)
		if err != nil {
			return nil, ErrNamedNotAnOwner
		}
		named, ok := lo.Find(owners, func(r *ent.OrganizationRole) bool { return r.Edges.User.Email == address })
		if !ok {
			return nil, ErrNamedNotAnOwner
		}
		return named.Edges.User, nil
	}
	if len(owners) == 0 {
		return nil, ErrNoOwner
	}
	maker, ok := lo.Find(owners, func(r *ent.OrganizationRole) bool { return in.MadeByID != nil && r.UserID == *in.MadeByID })
	if !ok {
		maker = owners[0]
	}
	return maker.Edges.User, nil
}

// Reaches refuses an Organization other than the caller's as one that is not there (ErrNotFound).
func (c Caller) Reaches(organizationID int64) error {
	if c.OrganizationID != organizationID {
		return ErrNotFound
	}
	return nil
}

// WorkspacesPage is every Workspace of the Organization id that is not yet erased, ascending by id,
// one page at a time.
func (m *Module) WorkspacesPage(ctx context.Context, id int64, p pagination.Params) (pagination.Page[*ent.Workspace], error) {
	return pagination.List(ctx, p, m.unscoped.Workspace.Query().
		Where(workspace.OrganizationID(id), workspace.ErasedAtIsNil()).
		Order(ent.Asc(workspace.FieldID)))
}

// Workspace is the Workspace workspaceID of the Organization id that is not yet erased, or
// ErrWorkspaceNotFound.
func (m *Module) Workspace(ctx context.Context, id, workspaceID int64) (*ent.Workspace, error) {
	found, err := m.unscoped.Workspace.Query().
		Where(workspace.ID(workspaceID), workspace.OrganizationID(id), workspace.ErasedAtIsNil()).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrWorkspaceNotFound
	}
	return found, err
}

// ScopeOf is the scope of the live Workspace workspaceID of the caller's Organization, acting as
// the caller (memberships.OrganizationScope); ErrWorkspaceNotFound for any other.
func (m *Module) ScopeOf(ctx context.Context, c Caller, workspaceID int64) (*scoped.Scoped, error) {
	s, err := m.memberships.OrganizationScope(ctx, c.Owner(), workspaceID)
	if errors.Is(err, workspaces.ErrNotFound) {
		return nil, ErrWorkspaceNotFound
	}
	return s, err
}

// ScopesOf is the scopes of the Workspaces ids of the caller's Organization that are not erased
// (memberships.OrganizationScopes); ErrWorkspaceNotFound when one is not.
func (m *Module) ScopesOf(ctx context.Context, c Caller, ids []int64) ([]*scoped.Scoped, error) {
	scopes, err := m.memberships.OrganizationScopes(ctx, c.Owner(), ids)
	if errors.Is(err, workspaces.ErrNotFound) {
		return nil, ErrWorkspaceNotFound
	}
	return scopes, err
}
