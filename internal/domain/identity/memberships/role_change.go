package memberships

import (
	"context"
	"errors"
	"strconv"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/access"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/membershipsource"
)

// The Owner invariant of a Role (GLOSSARY "Role"): a Workspace always keeps at least one owner,
// refused with ErrDemoteLastOwner or ErrRemoveLastOwner (409: the Workspace's state refuses it).
// Granting the owner Role and changing or removing an owner's Membership need the Permission
// owners:manage (ADR 0061), refused as Require refuses it (403). A Deactivated member counts as
// no Owner (ADR 0318).
var (
	// ErrDemoteLastOwner refuses giving the last owner another Role, on the role field.
	ErrDemoteLastOwner = validation.ConflictField(fieldname.Role, "memberships: cannot demote the last owner", i18n.ErrorsKeepOneOwner)
	// ErrRemoveLastOwner refuses deactivating or deleting the last owner's Membership, on the member it names.
	ErrRemoveLastOwner = validation.ConflictField(FieldMember, "memberships: cannot remove the last owner", i18n.ErrorsKeepOneOwner)
	// ErrMemberNotFound means no Membership of that id is in the Workspace.
	ErrMemberNotFound = validation.NotFound("memberships: member not found", i18n.ErrorsMemberNotFound)
	// ErrMemberDeactivated refuses deactivating a Deactivated member, or changing their Role (ADR 0318).
	ErrMemberDeactivated = validation.ConflictField(FieldMember, "memberships: the member is deactivated", i18n.ErrorsMemberDeactivated)
	// ErrMemberNotDeactivated refuses reactivating or deleting for good a member who has access (ADR 0318).
	ErrMemberNotDeactivated = validation.ConflictField(FieldMember, "memberships: the member is not deactivated", i18n.ErrorsMemberNotDeactivated)
)

// ChangeRoleInput is a Role change: the Membership changed and the Role it gets.
type ChangeRoleInput struct {
	ID   int64
	Role memberrole.Role
}

// ChangeRoleIn sets the Role of the Membership in.ID in the Workspace ts to in.Role on
// behalf of caller, inside the bus transaction ts is bound to, and records `membership.update` with
// the role change as an Audit entry there (ADR 0022): a rolled-back change
// leaves no entry, a committed one cannot lose it. The Owner invariants are checked in
// that transaction while the Workspace's owner rows are locked, so two concurrent
// changes cannot leave the Workspace ownerless. The returned Membership carries its User.
// A target outside the Workspace is ErrMemberNotFound. The caller's right to manage members, and
// their Role, are read again under the locks (RequireMemberIn), as in every change below. The Invitations and the Join link of a member
// whose new Role may not invite are the use case's to end in the same transaction (teammembers).
func (ms *Module) ChangeRoleIn(ctx context.Context, ts *scoped.Scoped, caller Caller, in ChangeRoleInput) (*ent.Membership, error) {
	callerRole, target, owners, err := ms.lockedChange(ctx, ts, caller, membership.ID(in.ID))
	if err != nil {
		return nil, err
	}
	if access.IsDeactivated(target) {
		return nil, ErrMemberDeactivated
	}
	if err := checkOwnerChange(callerRole, target, owners, in.Role); err != nil {
		return nil, err
	}
	return ms.changeRoleLocked(ctx, ts, caller.Actor, target, in.Role)
}

// changeRoleLocked is the Role change of target, read and judged under the locks of lockedTarget.
func (ms *Module) changeRoleLocked(ctx context.Context, ts *scoped.Scoped, actor events.Actor, target *ent.Membership, role memberrole.Role) (*ent.Membership, error) {
	m, err := ts.Membership().UpdateOneID(target.ID).SetRole(role).Save(ctx)
	if err != nil {
		return nil, err
	}
	m.Edges.User = target.Edges.User
	if err := ms.bus.RecordAuditIn(ctx, ts, membershipAudit(ts.WorkspaceID(), actor, auditaction.MembershipUpdate, target, string(role))); err != nil {
		return nil, err
	}
	return m, nil
}

// RaiseToAdminIn makes target, a member loaded with its User, an admin on behalf of actor, inside
// the bus transaction ts is bound to, and records `membership.update`. A Membership of another Role
// is left as it is: nothing is lowered and nothing recorded.
func (ms *Module) RaiseToAdminIn(ctx context.Context, ts *scoped.Scoped, actor events.Actor, target *ent.Membership) error {
	if !IsMember(target.Role) {
		return nil
	}
	if err := ts.Membership().UpdateOneID(target.ID).SetRole(memberrole.Admin).Exec(ctx); err != nil {
		return err
	}
	return ms.bus.RecordAuditIn(ctx, ts, membershipAudit(ts.WorkspaceID(), actor, auditaction.MembershipUpdate, target, string(memberrole.Admin)))
}

// DeactivateIn deactivates the Membership targetID of the Workspace ts on behalf of caller (ADR
// 0318), inside the bus transaction ts is bound to, under the same Owner rules and locking as
// ChangeRoleIn: owners:manage for an Owner's, and the last Owner stays one. It records
// `membership.deactivate` in that transaction. The Personal tokens and Agent connections the
// Membership held, and the Invitations and the Join link they made (ADR 0354), are the use case's to
// end in the same transaction (teammembers): this module sits below apitokens, invitations and
// joinlinks. A target outside the Workspace is ErrMemberNotFound, one already deactivated ErrMemberDeactivated. The returned Membership carries its User.
func (ms *Module) DeactivateIn(ctx context.Context, ts *scoped.Scoped, caller Caller, targetID int64) (*ent.Membership, error) {
	if err := ms.HoldManagerIn(ctx, ts, caller.Membership.UserID); err != nil {
		return nil, err
	}
	callerRole, target, owners, err := ms.lockedChange(ctx, ts, caller, membership.ID(targetID))
	if err != nil {
		return nil, err
	}
	by := deactivator{actor: caller.Actor, userID: caller.Membership.UserID, role: callerRole}
	return ms.deactivateLocked(ctx, ts, by, target, owners)
}

// deactivator is who deactivates: their User, the actor the Audit entry names and the Role they act
// with.
type deactivator struct {
	actor  events.Actor
	userID int64
	role   memberrole.Role
}

// deactivateLocked is the Deactivation of target, read under the locks of lockedTarget, by by.
func (ms *Module) deactivateLocked(ctx context.Context, ts *scoped.Scoped, by deactivator, target *ent.Membership, owners int) (*ent.Membership, error) {
	// Deactivation takes access from the Owner the way a demotion to no Role would.
	if err := checkOwnerChange(by.role, target, owners, ""); err != nil {
		return nil, err
	}
	// The table refuses a member already deactivated (ErrMemberDeactivated).
	if err := moveAccess(ctx, ts, target, deactivation(ms.now(), by.userID)); err != nil {
		return nil, err
	}
	m, err := ts.Membership().Query().Where(membership.ID(target.ID)).Only(ctx)
	if err != nil {
		return nil, err
	}
	m.Edges.User = target.Edges.User
	if err := ms.bus.RecordAuditIn(ctx, ts, membershipAudit(ts.WorkspaceID(), by.actor, auditaction.MembershipDeactivate, target, nil)); err != nil {
		return nil, err
	}
	return m, nil
}

// ReactivateIn gives the Deactivated Membership targetID of the Workspace ts its access back with the
// Role it had (ADR 0318), inside the bus transaction ts is bound to, under the Owner rules of
// ChangeRoleIn (owners:manage for an Owner's), and records `membership.reactivate`. Nothing revoked
// at the deactivation comes back. A target outside the Workspace is ErrMemberNotFound, one with
// access ErrMemberNotDeactivated. The returned Membership carries its User.
func (ms *Module) ReactivateIn(ctx context.Context, ts *scoped.Scoped, caller Caller, targetID int64) (*ent.Membership, error) {
	callerRole, target, owners, err := ms.lockedChange(ctx, ts, caller, membership.ID(targetID))
	if err != nil {
		return nil, err
	}
	return ms.reactivateLocked(ctx, ts, caller.Actor, callerRole, target, owners)
}

// reactivateLocked is the Reactivation of target, read under the locks of lockedTarget, by actor who
// acts with the Role callerRole.
func (ms *Module) reactivateLocked(ctx context.Context, ts *scoped.Scoped, actor events.Actor, callerRole memberrole.Role, target *ent.Membership, owners int) (*ent.Membership, error) {
	if err := checkOwnerChange(callerRole, target, owners, target.Role); err != nil {
		return nil, err
	}
	// The table refuses a member who has access (ErrMemberNotDeactivated).
	if err := moveAccess(ctx, ts, target, reactivation); err != nil {
		return nil, err
	}
	m, err := ts.Membership().Query().Where(membership.ID(target.ID)).Only(ctx)
	if err != nil {
		return nil, err
	}
	m.Edges.User = target.Edges.User
	if err := ms.bus.RecordAuditIn(ctx, ts, membershipAudit(ts.WorkspaceID(), actor, auditaction.MembershipReactivate, target, string(target.Role))); err != nil {
		return nil, err
	}
	return m, nil
}

// DeleteForGoodIn deletes the Deactivated Membership targetID from the Workspace ts on behalf of
// caller (ADR 0318), inside the bus transaction ts is bound to, under the same Owner rules and
// locking as ChangeRoleIn, and records `membership.delete`. The person may join again like anyone. A
// target outside the Workspace is ErrMemberNotFound, one with access ErrMemberNotDeactivated: only
// a Deactivation takes a member out. The Invitations and the Join link they made are the use case's to
// end in the same transaction (teammembers); it returns the Membership deleted, with its User.
func (ms *Module) DeleteForGoodIn(ctx context.Context, ts *scoped.Scoped, caller Caller, targetID int64) (*ent.Membership, error) {
	callerRole, target, owners, err := ms.lockedChange(ctx, ts, caller, membership.ID(targetID))
	if err != nil {
		return nil, err
	}
	if err := moveAccess(ctx, ts, target, removal); err != nil {
		return nil, err
	}
	if err := ms.removeLocked(ctx, ts, caller.Actor, callerRole, target, owners); err != nil {
		return nil, err
	}
	return target, nil
}

// ErrOnlyOwnerLeaves refuses the only Owner leaving the Workspace (Leaving, ADR 0050): they make
// another member an Owner or delete the Workspace first.
var ErrOnlyOwnerLeaves = validation.ConflictField(FieldWorkspace, "memberships: the only owner cannot leave", i18n.ErrorsLeaveOnlyOwner)

// RefuseOnlyOwnerLeaving is ErrOnlyOwnerLeaves for the refusal of the last Owner's removal that
// LeaveIn returns, and err for any other error: a caller that runs LeaveIn in a transaction of its
// own answers a leaving member with it.
func RefuseOnlyOwnerLeaving(err error) error {
	if errors.Is(err, ErrRemoveLastOwner) {
		return ErrOnlyOwnerLeaves
	}
	return err
}

// LeaveIn removes User userID's own Membership through the scope ts, inside the bus transaction
// ts is bound to (ts comes from Bus.WithinScopedTx, or from scoped.New in a caller's own bus
// transaction), and publishes there. The User is the actor of the
// `membership.delete` Audit entry, named by the User row. It locks the Workspace's Owner
// rows first, like every Owner change, and refuses the only Owner with ErrRemoveLastOwner.
// A User with no Membership in the Workspace is an ent NotFound error. User deletion
// (ADR 0050) calls it once per Workspace in its own transaction. It returns the Membership deleted,
// with its User.
func (ms *Module) LeaveIn(ctx context.Context, ts *scoped.Scoped, userID int64) (*ent.Membership, error) {
	self, err := ms.LockSelfIn(ctx, ts, userID)
	if err != nil {
		return nil, err
	}
	// The caller is the member themself: their own Role is the caller's Role.
	if err := ms.removeLocked(ctx, ts, self.Actor, self.Membership.Role, self.Membership, self.Owners); err != nil {
		return nil, err
	}
	return self.Membership, nil
}

// Self is a User's own Membership read under the lock of its Workspace's Owner rows: the
// Membership with its User, the count of Owners, and the User as the actor of an Audit entry.
type Self struct {
	Membership *ent.Membership
	Owners     int
	Actor      events.Actor
}

// LockSelfIn locks the Workspace's Owner rows, then loads User userID's own Membership with its
// User, the count of Owners, and the User as the actor of the Audit entry, inside the transaction
// ts is bound to. It writes nothing: the leaves of a Membership read their target through it.
func (ms *Module) LockSelfIn(ctx context.Context, ts *scoped.Scoped, userID int64) (Self, error) {
	target, owners, err := lockedTarget(ctx, ts, membership.UserID(userID))
	if err != nil {
		return Self{}, err
	}
	actor := events.SessionActor(userID, target.Edges.User.Name)
	return Self{Membership: target, Owners: owners, Actor: actor}, nil
}

// removeLocked applies the Owner invariants to removing target (whose Workspace's owner
// rows the caller holds locked), deletes it and records the Audit entry in the bus transaction ts
// is bound to.
func (ms *Module) removeLocked(ctx context.Context, ts *scoped.Scoped, actor events.Actor, callerRole memberrole.Role, target *ent.Membership, owners int) error {
	// Removal is a demotion to no Role at all: it is never the owner Role.
	if err := checkOwnerChange(callerRole, target, owners, ""); err != nil {
		return err
	}
	if err := ts.Membership().DeleteOneID(target.ID).Exec(ctx); err != nil {
		return err
	}
	return ms.bus.RecordAuditIn(ctx, ts, RemovalAudit(ts.WorkspaceID(), actor, target))
}

// RemovalAudit is the `membership.delete` Audit entry of removing target, a Membership of the
// Workspace workspaceID loaded with its User, by actor. It writes nothing: each removal records it
// in its own transaction.
func RemovalAudit(workspaceID int64, actor events.Actor, target *ent.Membership) *events.AuditEntry {
	return membershipAudit(workspaceID, actor, auditaction.MembershipDelete, target, nil)
}

// TakeOwnershipIn makes the User userID an owner of the Workspace ts, inside the bus transaction
// ts is bound to, for an Organization Owner of the Workspace's Organization (ADR 0411), whom the
// caller has checked, and records `membership.take_ownership` by actor. Who has no Membership gets
// one, source organization; a member or admin is raised; a Deactivated member gets their access
// back. An owner with access is left as they are: nothing is written or recorded. It never lowers a
// Role, so no Owner rule refuses it.
func (ms *Module) TakeOwnershipIn(ctx context.Context, ts *scoped.Scoped, userID int64, actor events.Actor) error {
	if _, err := lockOwners(ctx, ts); err != nil {
		return err
	}
	// ON CONFLICT: a join of the same person beside this one made the Membership, which is then
	// raised as any other.
	inserted, err := db.Inserted(ts.Membership().Create().
		SetUserID(userID).
		SetRole(memberrole.Owner).
		SetSource(membershipsource.Organization).
		OnConflictColumns(membership.FieldUserID, membership.FieldWorkspaceID).
		DoNothing().
		Exec(ctx))
	if err != nil {
		return err
	}
	target, err := ts.Membership().Query().Where(membership.UserID(userID)).WithUser().Only(ctx)
	if err != nil {
		return err
	}
	switch {
	case inserted:
		// The entry says what the Role was: there was none.
		target.Role = ""
	case countsAsOwner(target):
		return nil
	default:
		if access.IsDeactivated(target) {
			if err := moveAccess(ctx, ts, target, reactivation); err != nil {
				return err
			}
		}
		if err := ts.Membership().UpdateOneID(target.ID).SetRole(memberrole.Owner).Exec(ctx); err != nil {
			return err
		}
	}
	return ms.bus.RecordAuditIn(ctx, ts, membershipAudit(ts.WorkspaceID(), actor, auditaction.MembershipTakeOwnership, target, string(memberrole.Owner)))
}

// membershipAudit is the Audit entry of action by actor on target, a Membership loaded with its
// User, whose Role became role (nil when it was removed).
func membershipAudit(workspaceID int64, actor events.Actor, action auditaction.Action, target *ent.Membership, role any) *events.AuditEntry {
	return &events.AuditEntry{
		WorkspaceID: workspaceID,
		Actor:       actor,
		Action:      action,
		TargetType:  membership.Label,
		TargetID:    strconv.FormatInt(target.ID, 10),
		TargetName:  target.Edges.User.Name,
		Diff:        map[string]any{membership.FieldRole: events.Change(string(target.Role), role)},
	}
}

// lockedTarget locks the Workspace's owner rows, then loads the one Membership matching
// target with its User and returns the count of owners. Locking first serializes
// concurrent Owner changes: the second waits, then reads the committed outcome of the first.
func lockedTarget(ctx context.Context, ts *scoped.Scoped, target predicate.Membership) (*ent.Membership, int, error) {
	ownerIDs, err := lockOwners(ctx, ts)
	if err != nil {
		return nil, 0, err
	}
	m, err := ts.Membership().Query().
		Where(target).
		WithUser().
		Only(ctx)
	if err != nil {
		return nil, 0, err
	}
	return m, len(ownerIDs), nil
}

// lockedChange is lockedTarget for a change the member caller makes: after the Owner rows are
// locked it reads the caller's own Membership again, refusing one who may no longer manage members,
// and returns the Role they hold now. A target outside the Workspace is ErrMemberNotFound.
func (ms *Module) lockedChange(ctx context.Context, ts *scoped.Scoped, caller Caller, target predicate.Membership) (memberrole.Role, *ent.Membership, int, error) {
	m, owners, err := lockedTarget(ctx, ts, target)
	if err != nil && !ent.IsNotFound(err) {
		return "", nil, 0, err
	}
	role, rerr := ms.RequireMemberIn(ctx, ts, caller.Membership.UserID, PermMembersManage)
	if rerr != nil {
		return "", nil, 0, rerr
	}
	if err != nil {
		return "", nil, 0, db.NotFoundAs(err, ErrMemberNotFound)
	}
	return role, m, owners, nil
}

// checkOwnerChange applies the owner rules to turning target into desired ("" when the
// Membership is removed): a change that grants or touches the owner Role needs owners:manage,
// and the last owner stays one.
func checkOwnerChange(callerRole memberrole.Role, target *ent.Membership, owners int, desired memberrole.Role) error {
	if IsOwner(desired) || IsOwner(target.Role) {
		if err := Require(callerRole, PermOwnersManage); err != nil {
			return err
		}
	}
	if countsAsOwner(target) && !IsOwner(desired) && owners <= 1 {
		if desired == "" {
			return ErrRemoveLastOwner
		}
		return ErrDemoteLastOwner
	}
	return nil
}
