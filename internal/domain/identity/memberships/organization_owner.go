package memberships

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	entorganizationrole "github.com/getsphericon/sphericon/ent/organizationrole"
	"github.com/getsphericon/sphericon/ent/organizationtoken"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/access"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// OrganizationOwner is an Organization Owner who acts in a Workspace of their Organization by that
// role, with no Membership there (ADR 0411): the Organization, their User and the actor its Audit
// entries name. An Organization token (ADR 0412) acts as one with TokenID and no User.
type OrganizationOwner struct {
	OrganizationID int64
	UserID         int64
	TokenID        int64
	Actor          events.Actor
}

// OrganizationScope is the scope of the Workspace workspaceID for an Organization Owner, acting as
// by. A Workspace that is not of their Organization, or is deleted, is workspaces.ErrNotFound. What
// is written through it checks the role again in its own transaction.
func (ms *Module) OrganizationScope(ctx context.Context, by OrganizationOwner, workspaceID int64) (*scoped.Scoped, error) {
	of, err := ms.unscoped.Workspace.Query().
		Where(workspace.ID(workspaceID), workspace.OrganizationID(by.OrganizationID), workspaces.Live()).
		Exist(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the Organization of workspace %d: %w", workspaceID, err)
	}
	if !of {
		return nil, workspaces.ErrNotFound
	}
	return ms.bus.Act(ms.unscoped.Scoped(workspaceID), by.Actor), nil
}

// ErrOwnersRoleByOrganization refuses a Role change from the Organization that gives or takes the
// owner Role (ADR 0412): a Workspace's Owner is made and unmade in the Workspace.
var ErrOwnersRoleByOrganization = validation.ConflictField(FieldMember, "memberships: the owner Role is not changed from the Organization", i18n.ErrorsOrganizationOwnerRoleUnchanged)

// CheckRoleChangeForOrganizationIn is what ChangeRoleForOrganizationIn refuses, and the Membership
// it would change, loaded with its User: under the same locks, writing nothing.
func (ms *Module) CheckRoleChangeForOrganizationIn(ctx context.Context, ts *scoped.Scoped, by OrganizationOwner, in ChangeRoleInput) (*ent.Membership, error) {
	target, _, lockErr := lockedTarget(ctx, ts, membership.ID(in.ID))
	if lockErr != nil && !ent.IsNotFound(lockErr) {
		return nil, lockErr
	}
	if err := ms.requireOrganizationOwnerIn(ctx, ts, by); err != nil {
		return nil, err
	}
	if lockErr != nil {
		return nil, db.NotFoundAs(lockErr, ErrMemberNotFound)
	}
	if access.IsDeactivated(target) {
		return nil, ErrMemberDeactivated
	}
	if IsOwner(target.Role) || IsOwner(in.Role) {
		return nil, ErrOwnersRoleByOrganization
	}
	return target, nil
}

// ChangeRoleForOrganizationIn is ChangeRoleIn by an Organization Owner of the Organization the
// Workspace ts belongs to, who needs no Membership there, and only between the Roles below owner.
func (ms *Module) ChangeRoleForOrganizationIn(ctx context.Context, ts *scoped.Scoped, by OrganizationOwner, in ChangeRoleInput) (*ent.Membership, error) {
	target, err := ms.CheckRoleChangeForOrganizationIn(ctx, ts, by, in)
	if err != nil {
		return nil, err
	}
	return ms.changeRoleLocked(ctx, ts, by.Actor, target, in.Role)
}

// ReactivateForOrganizationIn is ReactivateIn by an Organization Owner of the Organization the
// Workspace ts belongs to, who needs no Membership there (ADR 0411). The role opens what an Owner of
// the Workspace may do to it, since they may make themself one: an Owner's Membership is
// reactivated too. Who is not an Organization Owner of it is refused as a caller without the
// Permission is.
func (ms *Module) ReactivateForOrganizationIn(ctx context.Context, ts *scoped.Scoped, by OrganizationOwner, targetID int64) (*ent.Membership, error) {
	target, owners, lockErr := lockedTarget(ctx, ts, membership.ID(targetID))
	if lockErr != nil && !ent.IsNotFound(lockErr) {
		return nil, lockErr
	}
	if err := ms.requireOrganizationOwnerIn(ctx, ts, by); err != nil {
		return nil, err
	}
	if lockErr != nil {
		return nil, db.NotFoundAs(lockErr, ErrMemberNotFound)
	}
	return ms.reactivateLocked(ctx, ts, by.Actor, memberrole.Owner, target, owners)
}

// DeactivateForOrganizationIn is DeactivateIn by an Organization Owner of the Organization the
// Workspace ts belongs to, who needs no Membership there, as ReactivateForOrganizationIn is of
// ReactivateIn: the only Owner is refused, so whoever acts takes the ownership first.
func (ms *Module) DeactivateForOrganizationIn(ctx context.Context, ts *scoped.Scoped, by OrganizationOwner, targetID int64) (*ent.Membership, error) {
	target, owners, lockErr := lockedTarget(ctx, ts, membership.ID(targetID))
	if lockErr != nil && !ent.IsNotFound(lockErr) {
		return nil, lockErr
	}
	if err := ms.requireOrganizationOwnerIn(ctx, ts, by); err != nil {
		return nil, err
	}
	if lockErr != nil {
		return nil, db.NotFoundAs(lockErr, ErrMemberNotFound)
	}
	return ms.deactivateLocked(ctx, ts, deactivator{actor: by.Actor, userID: by.UserID, role: memberrole.Owner}, target, owners)
}

// OrganizationScopes is the scope of each of the Workspaces ids of by's Organization that is not
// erased, a deleted one included, acting as by: what a request names is checked to be the
// Organization's before anything locks or writes it. workspaces.ErrNotFound when one is not. What is
// written through one checks the role again in its own transaction.
func (ms *Module) OrganizationScopes(ctx context.Context, by OrganizationOwner, ids []int64) ([]*scoped.Scoped, error) {
	found, err := ms.unerasedOf(ctx, by.OrganizationID, workspace.IDIn(ids...))
	if err != nil {
		return nil, err
	}
	if len(found) != len(lo.Uniq(ids)) {
		return nil, workspaces.ErrNotFound
	}
	return ms.scopesAs(by, found), nil
}

// UnerasedOrganizationScopes is OrganizationScopes of every Workspace of by's Organization that is
// not erased, in ascending Workspace id order: what is done to a person everywhere reaches each of
// them.
func (ms *Module) UnerasedOrganizationScopes(ctx context.Context, by OrganizationOwner) ([]*scoped.Scoped, error) {
	found, err := ms.unerasedOf(ctx, by.OrganizationID)
	if err != nil {
		return nil, err
	}
	return ms.scopesAs(by, found), nil
}

func (ms *Module) unerasedOf(ctx context.Context, organizationID int64, matching ...predicate.Workspace) ([]int64, error) {
	ids, err := ms.unscoped.Workspace.Query().
		Where(append(matching, workspace.OrganizationID(organizationID), workspace.ErasedAtIsNil())...).
		Order(ent.Asc(workspace.FieldID)).
		IDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the Workspaces of organization %d: %w", organizationID, err)
	}
	return ids, nil
}

func (ms *Module) scopesAs(by OrganizationOwner, ids []int64) []*scoped.Scoped {
	return lo.Map(ids, func(id int64, _ int) *scoped.Scoped { return ms.bus.Act(ms.unscoped.Scoped(id), by.Actor) })
}

// ErrOrganizationOwnerRequired refuses who may not act as an Organization Owner.
var ErrOrganizationOwnerRequired = validation.Denied("organizations: only an Organization Owner may", i18n.ErrorsOrganizationOwnerRequired).
	Coded(validation.CodePermissionRequired)

// RequireOrganizationRole refuses the role held an operation that needs the role needs
// (ErrOrganizationOwnerRequired): an Organization Owner does whatever a Billing member does.
func RequireOrganizationRole(held, needs orgrole.Role) error {
	if needs == orgrole.Owner && held != orgrole.Owner {
		return ErrOrganizationOwnerRequired
	}
	return nil
}

// RequireOrganizationOwnerIn is the one rule of who may still act as an Organization Owner, read on
// the transaction tx: a User still has the role, and the token they act with is not revoked
// (ErrOrganizationOwnerRequired). A token acts on its own, with no User. Their rows are held against
// a removal and a revocation until tx ends, so whichever of the two commits first wins. The role is
// held before the token, the order in which the loss of the role takes them, so that the two do not
// deadlock over an agent connection, which has both.
func (ms *Module) RequireOrganizationOwnerIn(ctx context.Context, tx events.InTx, by OrganizationOwner) error {
	u, err := ms.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	if by.TokenID == 0 || by.UserID != 0 {
		_, err = u.OrganizationRole.Query().
			Where(
				entorganizationrole.OrganizationID(by.OrganizationID),
				entorganizationrole.UserID(by.UserID),
				entorganizationrole.RoleEQ(orgrole.Owner),
			).
			ForShare().
			Only(ctx)
		if err != nil {
			return db.NotFoundAs(err, ErrOrganizationOwnerRequired)
		}
	}
	if by.TokenID == 0 {
		return nil
	}
	_, err = u.OrganizationToken.Query().
		Where(
			organizationtoken.ID(by.TokenID),
			organizationtoken.OrganizationID(by.OrganizationID),
			organizationtoken.RevokedAtIsNil(),
		).
		ForShare().
		Only(ctx)
	return db.NotFoundAs(err, ErrOrganizationOwnerRequired)
}

// requireOrganizationOwnerIn is RequireOrganizationOwnerIn of the Organization of the Workspace ts,
// which has to be by's.
func (ms *Module) requireOrganizationOwnerIn(ctx context.Context, ts *scoped.Scoped, by OrganizationOwner) error {
	ws, err := ts.Workspace(ctx)
	if err != nil {
		return err
	}
	if lo.FromPtr(ws.OrganizationID) != by.OrganizationID {
		return ErrOrganizationOwnerRequired
	}
	return ms.RequireOrganizationOwnerIn(ctx, ts, by)
}
