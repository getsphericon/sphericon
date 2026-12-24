package staffmembers

import (
	"context"
	"fmt"
	"slices"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	entstaffmember "github.com/getsphericon/sphericon/ent/staffmember"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/staffpermission"
)

const (
	ActionGrantGrant    = "instance.staff_grant_grant"
	ActionGrantRevoke   = "instance.staff_grant_revoke"
	ActionMemberDisable = "instance.staff_member_disable"
)

var (
	errLastAccessManager = validation.Conflict("staff: last access manager", i18n.ErrorsStaffLastAccessManager)
	errMemberDisabled    = validation.Conflict("staff: account disabled", i18n.ErrorsStaffMemberDisabled)
)

// List returns Staff members, including the identities retained after disabling.
func (m *Module) List(ctx context.Context) ([]*ent.StaffMember, error) {
	return m.ent.StaffMember.Query().Order(ent.Asc(entstaffmember.FieldEmail)).All(ctx)
}

// GrantChange identifies the Staff member and their permission to grant or revoke.
type GrantChange struct {
	MemberID   int64
	Permission staffpermission.Permission
}

// Grant adds a permission held by the actor to an enabled Staff member.
func (m *Module) Grant(ctx context.Context, session *AuthenticatedSession, in GrantChange) error {
	return m.changeMemberAccess(ctx, session, in.MemberID, staffpermission.StaffGrantsGrant, func(tx *ent.Client, actor, target *ent.StaffMember) error {
		if err := RequirePermission(actor, in.Permission); err != nil {
			return err
		}
		if err := session.RequireRecentTOTP(m.now()); err != nil {
			return err
		}
		if target.DisabledAt != nil {
			return errMemberDisabled
		}
		if slices.Contains(target.Permissions, in.Permission) {
			return nil
		}
		permissions := append(slices.Clone(target.Permissions), in.Permission)
		if err := tx.StaffMember.UpdateOneID(target.ID).SetPermissions(permissions).Exec(ctx); err != nil {
			return err
		}
		return m.recordMemberChange(ctx, tx, actor.ID, target, ActionGrantGrant, map[string]any{fieldname.Permission: events.Became(in.Permission)})
	})
}

// Revoke removes a grant from an enabled Staff member without changing their session, and ends the
// pending invitations they can no longer issue without it.
func (m *Module) Revoke(ctx context.Context, session *AuthenticatedSession, in GrantChange) error {
	return m.changeMemberAccess(ctx, session, in.MemberID, staffpermission.StaffGrantsRevoke, func(tx *ent.Client, actor, target *ent.StaffMember) error {
		if target.DisabledAt != nil {
			return errMemberDisabled
		}
		if !slices.Contains(target.Permissions, in.Permission) {
			return nil
		}
		permissions := slices.DeleteFunc(slices.Clone(target.Permissions), func(held staffpermission.Permission) bool {
			return held == in.Permission
		})
		if !hasAccessManagerGrants(permissions) {
			if err := keepAccessManager(ctx, tx, target); err != nil {
				return err
			}
		}
		if err := tx.StaffMember.UpdateOneID(target.ID).SetPermissions(permissions).Exec(ctx); err != nil {
			return err
		}
		if err := m.endInvitationsIn(ctx, tx, actor.ID, target.ID, permissions); err != nil {
			return err
		}
		return m.recordMemberChange(ctx, tx, actor.ID, target, ActionGrantRevoke, map[string]any{fieldname.Permission: map[string]any{events.DiffFrom: in.Permission}})
	})
}

// Disable ends the target's sessions, login challenges and pending invitations while retaining their
// identity.
func (m *Module) Disable(ctx context.Context, session *AuthenticatedSession, id int64) error {
	return m.changeMemberAccess(ctx, session, id, staffpermission.StaffMembersDisable, func(tx *ent.Client, actor, target *ent.StaffMember) error {
		now := m.now()
		if err := session.RequireRecentTOTP(now); err != nil {
			return err
		}
		if target.DisabledAt != nil {
			return nil
		}
		if err := keepAccessManager(ctx, tx, target); err != nil {
			return err
		}
		err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
			n, err := tx.StaffMember.Update().
				Where(entstaffmember.ID(id), entstaffmember.DisabledAtIsNil()).
				SetDisabledAt(now).
				AddSessionEpoch(1).
				Save(ctx)
			return n == 1, err
		})
		if err != nil {
			return err
		}
		if err := m.endInvitationsIn(ctx, tx, actor.ID, target.ID, nil); err != nil {
			return err
		}
		return m.recordMemberChange(ctx, tx, actor.ID, target, ActionMemberDisable, map[string]any{
			entstaffmember.FieldDisabledAt:  events.Became(now),
			entstaffmember.FieldPermissions: events.Change(target.Permissions, []staffpermission.Permission{}),
		})
	})
}

func (m *Module) changeMemberAccess(ctx context.Context, session *AuthenticatedSession, id int64, permission staffpermission.Permission, change func(*ent.Client, *ent.StaffMember, *ent.StaffMember) error) error {
	return m.withAccessTx(ctx, func(tx *ent.Client) error {
		actor, err := m.accessActor(ctx, tx, session, permission)
		if err != nil {
			return err
		}
		target, err := tx.StaffMember.Query().Where(entstaffmember.ID(id)).ForUpdate().Only(ctx)
		if err != nil {
			return db.NotFoundAs(err, ErrNotFound)
		}
		if !m.now().Before(session.claims.ExpiresAt.Time) {
			return ErrUnauthorized
		}
		return change(tx, actor, target)
	})
}

func (m *Module) recordMemberChange(ctx context.Context, tx *ent.Client, actorID int64, target *ent.StaffMember, action string, diff map[string]any) error {
	diff[entstaffmember.FieldID] = events.Became(target.ID)
	diff[entstaffmember.FieldEmail] = events.Became(target.Email)
	return m.recordAudit(ctx, tx, AuditEntry{StaffMemberID: actorID, Action: action, Diff: diff})
}

func hasAccessManagerGrants(permissions []staffpermission.Permission) bool {
	// Reading Staff members is required to manage grants in the console. Issuing invitations
	// can be done from the invitation page even without permission to list invitations.
	return lo.Every(permissions, []staffpermission.Permission{
		staffpermission.StaffMembersRead, staffpermission.StaffInvitationsCreate,
		staffpermission.StaffGrantsGrant, staffpermission.StaffGrantsRevoke,
	})
}

// keepAccessManager runs under AccessLockKey before a change that could remove a manager.
func keepAccessManager(ctx context.Context, tx *ent.Client, target *ent.StaffMember) error {
	if !Enrolled(target) || !hasAccessManagerGrants(target.Permissions) {
		return nil
	}
	others, err := tx.StaffMember.Query().
		Where(entstaffmember.IDNEQ(target.ID), entstaffmember.DisabledAtIsNil(),
			entstaffmember.TotpConfirmedAtNotNil(), entstaffmember.TotpSecretEncryptedNEQ("")).
		Select(entstaffmember.FieldPermissions).
		All(ctx)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(others, func(other *ent.StaffMember) bool {
		return hasAccessManagerGrants(other.Permissions)
	}) {
		return nil
	}
	return errLastAccessManager
}

func (m *Module) withAccessTx(ctx context.Context, fn func(*ent.Client) error) error {
	return m.accessBus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		if err := postgres.LockTx(ctx, tx, AccessLockKey); err != nil {
			return fmt.Errorf("staff access lock: %w", err)
		}
		return fn(tx)
	})
}

func (m *Module) accessActor(ctx context.Context, tx *ent.Client, session *AuthenticatedSession, permission staffpermission.Permission) (*ent.StaffMember, error) {
	if session == nil || !m.now().Before(session.claims.ExpiresAt.Time) {
		return nil, ErrUnauthorized
	}
	actor, err := tx.StaffMember.Query().Where(entstaffmember.ID(session.Member.ID)).ForUpdate().Only(ctx)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrUnauthorized)
	}
	if actor.DisabledAt != nil || actor.SessionEpoch != *session.claims.Epoch || !m.now().Before(session.claims.ExpiresAt.Time) {
		return nil, ErrUnauthorized
	}
	return actor, RequirePermission(actor, permission)
}
