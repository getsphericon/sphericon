package staffmembers

import (
	"context"
	"crypto/rand"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/staffinvitation"
	entstaffmember "github.com/getsphericon/sphericon/ent/staffmember"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/staffinvitationdelivery"
	"github.com/getsphericon/sphericon/internal/vocabulary/staffpermission"
)

const invitationTTL = 24 * time.Hour

const (
	ActionInvitationCreate   = "instance.staff_invitation_create"
	ActionInvitationReissue  = "instance.staff_invitation_reissue"
	ActionInvitationCancel   = "instance.staff_invitation_cancel"
	ActionInvitationActivate = "instance.staff_invitation_activate"
)

var (
	errInvitationNotFound = validation.NotFound("staff: invitation not found", i18n.ErrorsStaffInvitationNotFound)
	ErrInvitationTaken    = validation.ConflictField(fieldname.Email, "staff: an invitation already exists", i18n.ErrorsStaffInvitationTaken)
	errStaffEmailTaken    = validation.ConflictField(fieldname.Email, "staff: an account already exists", i18n.ErrorsStaffEmailTaken)
	errInvitationInvalid  = validation.InvalidReference("staff: invalid or expired invitation", i18n.ErrorsStaffInvitationInvalid)
)

// constraints are the unique Staff access keys. The AccessLockKey serializes normalized
// email changes and token rotation. A repeated secret hash indicates a random-token collision.
var constraints = db.Declare(
	db.Fault("staff_members_email_key", "bootstrap and invitation activation serialize account creation under the Staff access lock"),
	db.Refusal("staff_invitations_email_key", ErrInvitationTaken),
	db.Fault("staff_invitations_token_hash_key", "an invitation has a random, unique link"),
	db.Fault("staff_invitations_challenge_hash_key", "an activation attempt has a random, unique challenge"),
)

// AuditEntry records a Staff access change in the same transaction as the change.
type AuditEntry struct {
	StaffMemberID int64
	Action        string
	Diff          map[string]any
}

type AuditRecorder func(ctx context.Context, tx *ent.Client, entry AuditEntry) error

// InvitationInput is the address and initial permissions fixed when issuing an invitation.
type InvitationInput struct {
	Email       string
	Permissions []staffpermission.Permission
}

// IssuedInvitation returns a link only when delivery is left to Staff.
type IssuedInvitation struct {
	Invitation    *ent.StaffInvitation
	ActivationURL *string
}

// ListInvitations returns pending invitations, newest first, including expired invitations
// Staff may want to reissue.
func (m *Module) ListInvitations(ctx context.Context) ([]*ent.StaffInvitation, error) {
	return m.ent.StaffInvitation.Query().
		Order(ent.Desc(staffinvitation.FieldUpdatedAt), ent.Desc(staffinvitation.FieldID)).
		All(ctx)
}

// IssueInvitation reserves an address and assigns initial permissions that the actor holds.
func (m *Module) IssueInvitation(ctx context.Context, session *AuthenticatedSession, in InvitationInput) (IssuedInvitation, error) {
	email, err := validation.AccountEmail(fieldname.Email, in.Email)
	if err != nil {
		return IssuedInvitation{}, err
	}
	return m.issueInvitation(ctx, session, func(tx *ent.Client, actor *ent.StaffMember, token string) (*ent.StaffInvitation, string, error) {
		if err := m.requireInvitationGrants(session, actor, in.Permissions); err != nil {
			return nil, "", err
		}
		exists, err := tx.StaffMember.Query().Where(entstaffmember.Email(email)).Exist(ctx)
		if err != nil {
			return nil, "", err
		}
		if exists {
			return nil, "", errStaffEmailTaken
		}
		now := m.now()
		if _, err := tx.StaffInvitation.Delete().
			Where(staffinvitation.Email(email), staffinvitation.ExpiresAtLTE(now)).
			Exec(ctx); err != nil {
			return nil, "", err
		}
		permissions := append([]staffpermission.Permission{}, slices.Compact(slices.Sorted(slices.Values(in.Permissions)))...)
		var row *ent.StaffInvitation
		err = constraints.Write(ctx, tx, func() error {
			var err error
			row, err = tx.StaffInvitation.Create().
				SetEmail(email).
				SetPermissions(permissions).
				SetInvitedBy(actor.ID).
				SetTokenHash(credentials.HashSecret(token)).
				SetDeliveryState(staffinvitationdelivery.Copy).
				SetExpiresAt(now.Add(invitationTTL)).
				Save(ctx)
			return err
		})
		return row, ActionInvitationCreate, err
	})
}

// ReissueInvitation replaces the link and invalidates the earlier activation attempt. The
// invitation becomes that of whoever reissues it, who is shown the new link.
func (m *Module) ReissueInvitation(ctx context.Context, session *AuthenticatedSession, id int64) (IssuedInvitation, error) {
	return m.issueInvitation(ctx, session, func(tx *ent.Client, actor *ent.StaffMember, token string) (*ent.StaffInvitation, string, error) {
		// Delivery holds the row while it sends. Recheck recent TOTP after any wait for it.
		row, err := tx.StaffInvitation.Query().Where(staffinvitation.ID(id)).ForUpdate().Only(ctx)
		if err != nil {
			return nil, "", db.NotFoundAs(err, errInvitationNotFound)
		}
		if err := m.requireInvitationGrants(session, actor, row.Permissions); err != nil {
			return nil, "", err
		}
		row, err = moveInvitationDelivery(ctx, tx, row, rotateInvitation, func(update *ent.StaffInvitationUpdateOne) {
			update.SetTokenHash(credentials.HashSecret(token)).
				SetInvitedBy(actor.ID).
				SetExpiresAt(m.now().Add(invitationTTL)).
				ClearActivationURLEncrypted().
				ClearChallengeHash().
				ClearChallengeExpiresAt().
				ClearPasswordHash().
				ClearTotpSecretEncrypted()
		})
		return row, ActionInvitationReissue, err
	})
}

// CancelInvitation also removes the credentials of an activation in progress.
func (m *Module) CancelInvitation(ctx context.Context, session *AuthenticatedSession, id int64) error {
	return m.withAccessTx(ctx, func(tx *ent.Client) error {
		actor, err := m.accessActor(ctx, tx, session, staffpermission.StaffInvitationsCancel)
		if err != nil {
			return err
		}
		row, err := tx.StaffInvitation.Get(ctx, id)
		if err != nil {
			return db.NotFoundAs(err, errInvitationNotFound)
		}
		if err := tx.StaffInvitation.DeleteOneID(id).Exec(ctx); err != nil {
			return err
		}
		return m.recordInvitation(ctx, tx, actor.ID, row, ActionInvitationCancel)
	})
}

func (m *Module) issueInvitation(ctx context.Context, session *AuthenticatedSession, write func(*ent.Client, *ent.StaffMember, string) (*ent.StaffInvitation, string, error)) (IssuedInvitation, error) {
	token := rand.Text()
	var result IssuedInvitation
	err := m.withAccessTx(ctx, func(tx *ent.Client) error {
		actor, err := m.accessActor(ctx, tx, session, staffpermission.StaffInvitationsCreate)
		if err != nil {
			return err
		}
		row, action, err := write(tx, actor, token)
		if err != nil {
			return err
		}
		if err := m.recordInvitation(ctx, tx, actor.ID, row, action); err != nil {
			return err
		}
		result.Invitation = row
		link := m.invitationURL(token)
		if m.invitationSender == nil {
			result.ActivationURL = &link
			return nil
		}
		sealed, err := m.cipher.Encrypt([]byte(link))
		if err != nil {
			return err
		}
		row, err = moveInvitationDelivery(ctx, tx, row, queueInvitation, func(update *ent.StaffInvitationUpdateOne) {
			update.SetActivationURLEncrypted(sealed)
		})
		if err != nil {
			return err
		}
		result.Invitation = row
		// The job commits with the issuance; it carries no link, which only the row holds sealed.
		return m.accessBus.EnqueueIn(ctx, tx, DeliverInvitationArgs{InvitationID: row.ID, Generation: row.TokenHash}, nil)
	})
	if err != nil {
		return IssuedInvitation{}, err
	}
	return result, nil
}

// endInvitationsIn ends the pending invitations of the Staff member inviterID that permissions,
// what they hold from now on (none once disabled), no longer let them issue: the link stays with
// them (ADR 0226). Each is recorded as canceled by actorID, on the transaction tx, which holds the
// Staff access lock, so no activation is under way.
func (m *Module) endInvitationsIn(ctx context.Context, tx *ent.Client, actorID, inviterID int64, permissions []staffpermission.Permission) error {
	rows, err := tx.StaffInvitation.Query().
		Where(staffinvitation.InvitedBy(inviterID)).
		Order(ent.Asc(staffinvitation.FieldID)).
		All(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if mayIssue(permissions, row.Permissions) {
			continue
		}
		if err := tx.StaffInvitation.DeleteOneID(row.ID).Exec(ctx); err != nil {
			return err
		}
		if err := m.recordInvitation(ctx, tx, actorID, row, ActionInvitationCancel); err != nil {
			return err
		}
	}
	return nil
}

// mayIssue is whether a Staff member holding held may issue an invitation that confers conferred
// (IssueInvitation, requireInvitationGrants).
func mayIssue(held, conferred []staffpermission.Permission) bool {
	needed := []staffpermission.Permission{staffpermission.StaffInvitationsCreate}
	if len(conferred) > 0 {
		needed = append(append(needed, staffpermission.StaffGrantsGrant), conferred...)
	}
	return lo.Every(held, needed)
}

func (m *Module) requireInvitationGrants(session *AuthenticatedSession, actor *ent.StaffMember, permissions []staffpermission.Permission) error {
	if len(permissions) == 0 {
		return nil
	}
	if err := RequirePermission(actor, staffpermission.StaffGrantsGrant); err != nil {
		return err
	}
	if err := session.RequireRecentTOTP(m.now()); err != nil {
		return err
	}
	for _, permission := range permissions {
		if err := RequirePermission(actor, permission); err != nil {
			return err
		}
	}
	return nil
}

func (m *Module) recordInvitation(ctx context.Context, tx *ent.Client, actorID int64, row *ent.StaffInvitation, action string) error {
	access := events.Became(row.Permissions)
	switch action {
	case ActionInvitationCancel:
		access = events.Change(row.Permissions, nil)
	case ActionInvitationReissue:
		access = events.Change(row.Permissions, row.Permissions)
	}
	return m.recordAudit(ctx, tx, AuditEntry{StaffMemberID: actorID, Action: action, Diff: map[string]any{
		staffinvitation.FieldID:          events.Became(row.ID),
		staffinvitation.FieldEmail:       events.Became(row.Email),
		staffinvitation.FieldPermissions: access,
	}})
}
