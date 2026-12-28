package memberships

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/organization"
	entorganizationrole "github.com/getsphericon/sphericon/ent/organizationrole"
	"github.com/getsphericon/sphericon/ent/organizationtoken"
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
func (ms *Module) OrganizationScope(ctx context.Context, by OrganizationOwner, workspaceID int64) (*ent.Scoped, error) {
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
func (ms *Module) CheckRoleChangeForOrganizationIn(ctx context.Context, ts *ent.Scoped, by OrganizationOwner, in ChangeRoleInput) (*ent.Membership, error) {
	target, _, lockErr := lockedTarget(ctx, ts, membership.ID(in.ID))
	if lockErr != nil && !ent.IsNotFound(lockErr) {
		return nil, lockErr
	}
	if err := requireOrganizationOwnerIn(ctx, ts, by); err != nil {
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
func (ms *Module) ChangeRoleForOrganizationIn(ctx context.Context, ts *ent.Scoped, by OrganizationOwner, in ChangeRoleInput) (*ent.Membership, error) {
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
func (ms *Module) ReactivateForOrganizationIn(ctx context.Context, ts *ent.Scoped, by OrganizationOwner, targetID int64) (*ent.Membership, error) {
	target, owners, lockErr := lockedTarget(ctx, ts, membership.ID(targetID))
	if lockErr != nil && !ent.IsNotFound(lockErr) {
		return nil, lockErr
	}
	if err := requireOrganizationOwnerIn(ctx, ts, by); err != nil {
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
func (ms *Module) DeactivateForOrganizationIn(ctx context.Context, ts *ent.Scoped, by OrganizationOwner, targetID int64) (*ent.Membership, error) {
	target, owners, lockErr := lockedTarget(ctx, ts, membership.ID(targetID))
	if lockErr != nil && !ent.IsNotFound(lockErr) {
		return nil, lockErr
	}
	if err := requireOrganizationOwnerIn(ctx, ts, by); err != nil {
		return nil, err
	}
	if lockErr != nil {
		return nil, db.NotFoundAs(lockErr, ErrMemberNotFound)
	}
	return ms.deactivateLocked(ctx, ts, deactivator{actor: by.Actor, userID: by.UserID, role: memberrole.Owner}, target, owners)
}

// UnerasedOrganizationScopes is OrganizationScope of every Workspace of by's Organization that is
// not erased, a deleted one included, in ascending Workspace id order: what is done to a person
// everywhere reaches each of them. What is written through one checks the role again in its own
// transaction.
func (ms *Module) UnerasedOrganizationScopes(ctx context.Context, by OrganizationOwner) ([]*ent.Scoped, error) {
	ids, err := ms.unscoped.Workspace.Query().
		Where(workspace.OrganizationID(by.OrganizationID), workspace.ErasedAtIsNil()).
		Order(ent.Asc(workspace.FieldID)).
		IDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the Workspaces of organization %d: %w", by.OrganizationID, err)
	}
	return lo.Map(ids, func(id int64, _ int) *ent.Scoped { return ms.bus.Act(ms.unscoped.Scoped(id), by.Actor) }), nil
}

// requireOrganizationOwnerIn refuses who may not act as an Owner of the Organization of the
// Workspace ts, holding their role's row against a removal, and the row of the token they act with
// against a revocation, until the transaction ends.
func requireOrganizationOwnerIn(ctx context.Context, ts *ent.Scoped, by OrganizationOwner) error {
	ws, err := ts.Workspace(ctx)
	if err != nil {
		return err
	}
	of := ws.QueryOrganization().Where(organization.ID(by.OrganizationID))
	// The role before the credential, the order in which the loss of the role takes them, so that
	// the two do not deadlock over an agent connection. A token acts on its own, with no User.
	if by.TokenID == 0 || by.UserID != 0 {
		_, err = of.Clone().QueryRoles().
			Where(entorganizationrole.UserID(by.UserID), entorganizationrole.RoleEQ(orgrole.Owner)).
			ForShare().
			Only(ctx)
	}
	if err == nil && by.TokenID != 0 {
		_, err = of.QueryTokens().
			Where(organizationtoken.ID(by.TokenID), organizationtoken.RevokedAtIsNil()).
			ForShare().
			Only(ctx)
	}
	if ent.IsNotFound(err) {
		return Require("", PermMembersManage)
	}
	return err
}
