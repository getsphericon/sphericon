// Package invitations owns the Invitation of an address to a Workspace (ADR 0102): issuing and
// reissuing it with its one-time link token, revoking it, the list of a Workspace's pending ones and
// the lookup of a pending one by its token. Accepting an Invitation makes or completes a User, so
// it is internal/domain/identity/users', which marks the Invitation accepted here.
//
// The module takes the raw client for the lookup by token: the token is the only handle, so no
// Workspace is known up front (ADR 0017). Everything else takes the Workspace's scope.
package invitations

import (
	"context"
	"strconv"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/ent/invitationissue"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/access"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/invitationsbounds"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// The unique constraints of the tables this package writes (ADR 0106).
var _ = db.Declare(
	db.Fault("invitations_pending_workspace_email",
		"Invite writes with ON CONFLICT on it: a second invite of the address renews its pending Invitation"),
	db.Fault("invitation_token_hash", "a token is 32 random bytes"),
)

// InviteTokenTTL is how long an invitation link stays valid.
const InviteTokenTTL = 7 * 24 * time.Hour

var (
	// ErrInvitationNotFound means no pending Invitation of that id is in the Workspace.
	ErrInvitationNotFound = validation.NotFound("invitations: invitation not found", i18n.ErrorsInvitationNotFound)
	// ErrInvitationLinkNotFound means an Invitation link's token names no pending, unexpired
	// Invitation.
	ErrInvitationLinkNotFound = validation.NotFound("invitations: invitation not found or expired", i18n.ErrorsInvitationLinkNotFound)
	// ErrAlreadyMember means the invited address already has a Membership in the Workspace.
	ErrAlreadyMember = validation.Conflict("invitations: invited email is already a member", i18n.ErrorsAlreadyMember)
	// ErrInvitationLimit means the request would pass the Workspace's invitations of the last 24
	// hours (SPHERICON_INVITATIONS_PER_WORKSPACE_PER_DAY); its message says how many remain.
	ErrInvitationLimit = validation.Conflict("invitations: the daily number of invitations is reached", i18n.ErrorsInvitationLimit)
	// ErrDeactivatedMember means the invited address belongs to a Deactivated member of the
	// Workspace: only a Reactivation brings them back (ADR 0318).
	ErrDeactivatedMember = validation.Conflict("invitations: invited email is a deactivated member", i18n.ErrorsDeactivatedMember)
	// ErrWorkspaceAdmitsNobody refuses inviting into a Workspace that takes no new member: it is
	// suspended or in its deletion window.
	ErrWorkspaceAdmitsNobody = validation.Conflict("invitations: the workspace takes no new members", i18n.ErrorsInvitationWorkspaceFrozen)
)

// Module reads and writes Invitations.
type Module struct {
	unscoped *ent.Unscoped
	bus      *events.Bus
	members  *memberships.Module
	now      func() time.Time
	// perDay is how many Invitations a Workspace may create or renew in 24 hours.
	perDay int
}

// New builds the module over the ent client; the bus opens the transactions of an issue and a
// revocation, which record their Audit entries, and members reads the inviter's right. now is the Instance clock a link expires by, and
// perDay the number of Invitations a Workspace may create or renew in 24 hours.
func New(unscoped *ent.Unscoped, bus *events.Bus, members *memberships.Module, now func() time.Time, perDay int) *Module {
	return &Module{unscoped: unscoped, bus: bus, members: members, now: now, perDay: perDay}
}

// AcceptableOver refuses with ErrDeactivatedMember an acceptance over the Membership existing, when
// that is a Deactivated one: an Invitation sent before the Deactivation does not undo it (ADR 0318).
// A nil existing is no Membership and is accepted.
func (m *Module) AcceptableOver(existing *ent.Membership) error {
	if access.IsDeactivated(existing) {
		return ErrDeactivatedMember
	}
	return nil
}

// PendingInvitations lists the unaccepted Invitations of the Workspace s with their inviters,
// oldest first.
func (m *Module) PendingInvitations(ctx context.Context, s *ent.Scoped) ([]*ent.Invitation, error) {
	return s.Invitation().Query().
		Where(invitation.AcceptedAtIsNil()).
		WithInviter().
		Order(ent.Asc(invitation.FieldID)).
		All(ctx)
}

// PendingInvitation looks up a pending, unexpired Invitation by its raw token, with
// its Workspace edge. The token is the authorization, so no Workspace is known up
// front. ErrInvitationLinkNotFound when there is none, and for a Workspace that admits nobody
// (suspended, or in its deletion window). The module that accepts the Invitation
// (users.InvitedAccounts.AcceptInvitationLink) looks it up here too.
func (m *Module) PendingInvitation(ctx context.Context, token string) (*ent.Invitation, error) {
	inv, err := m.unscoped.Invitation.Query().
		Where(invitation.TokenHash(credentials.HashSecret(token)), PendingAt(m.now())).
		WithWorkspace().
		Only(ctx)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrInvitationLinkNotFound)
	}
	if suspension.AdmitsNobody(inv.Edges.Workspace) {
		return nil, ErrInvitationLinkNotFound
	}
	return inv, nil
}

// LockPendingIn reads the Invitation inv of the scoped Workspace again, on the transaction of the
// acceptance, and locks its row. ErrInvitationLinkNotFound when the link inv was read by has ended
// since: revoked, expired, accepted, or reissued with a new token.
func (m *Module) LockPendingIn(ctx context.Context, ts *ent.Scoped, inv *ent.Invitation) (*ent.Invitation, error) {
	locked, err := ts.Invitation().Query().
		Where(invitation.ID(inv.ID), invitation.TokenHash(inv.TokenHash), PendingAt(m.now())).
		ForUpdate().
		Only(ctx)
	return locked, db.NotFoundAs(err, ErrInvitationLinkNotFound)
}

// PendingAt is the one definition of an Invitation still pending at now: not accepted and not
// expired.
func PendingAt(now time.Time) predicate.Invitation {
	return invitation.And(invitation.AcceptedAtIsNil(), invitation.ExpiresAtGT(now))
}

// MarkAcceptedIn marks the Invitation id of the scoped Workspace accepted, on the transaction of
// the acceptance that made its Membership, at the module's now, and clears its address: an accepted
// Invitation is only the latch, and the address would outlive a User who deletes themself
// (ADR 0050). The Workspace is read again here: one suspended or deleted since the link was looked up
// admits nobody (ErrInvitationLinkNotFound), so the acceptance rolls back.
func (m *Module) MarkAcceptedIn(ctx context.Context, ts *ent.Scoped, id int64) error {
	ws, err := ts.Workspace(ctx)
	if err != nil {
		return err
	}
	if suspension.AdmitsNobody(ws) {
		return ErrInvitationLinkNotFound
	}
	at := m.now()
	return lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := ts.Invitation().Update().
			Where(invitation.ID(id), invitation.AcceptedAtIsNil(), PendingAt(at)).
			SetAcceptedAt(at).
			ClearEmail().
			Save(ctx)
		return n == 1, err
	})
}

// InviteInput is a batch of new (or reissued) Invitations: the addresses as typed and the one Role
// they all get. The token, its hash and the expiry are the Invite operation's to decide, not the
// caller's.
type InviteInput struct {
	Emails    []string
	Role      memberrole.Invited
	InvitedBy int64
}

// Issued is an Invitation Invite created or reissued, and the raw one-time token of its link.
type Issued struct {
	Invitation *ent.Invitation
	Token      string
}

// SkipReason is why an address of a batch was not invited. It is a value that grows with the
// reasons an Owner or Admin needs to be told.
type SkipReason string

const (
	// SkipAlreadyMember is an address that already has a Membership in the Workspace.
	SkipAlreadyMember SkipReason = "already_member"
	// SkipDeactivatedMember is an address of a Deactivated member: reactivate them instead.
	SkipDeactivatedMember SkipReason = "deactivated_member"
)

// Skipped is an address of a batch that was not invited, in its normalized form, and why.
type Skipped struct {
	Email  emailaddress.Address
	Reason SkipReason
}

// Invited is what a batch came to: the Invitations created or renewed, in the order the addresses
// were typed, and the addresses skipped.
type Invited struct {
	Issued  []Issued
	Skipped []Skipped
}

// Invite creates an Invitation for each address, or reissues its pending one (token, expiry,
// role), and records `invitation.create` for each in the same transaction. It generates each
// one-time token, stores only its hash, sets the expiry InviteTokenTTL ahead and returns it with the
// raw token for the caller's link; the token itself is never logged. It publishes
// identityevents.InvitationCreated for each in the same transaction, which mails the invitee their
// link (ADR 0105).
//
// Every address is checked first: one that is not a single plain address (validation.AccountEmail)
// refuses the whole batch on `emails[i]`, the index it was typed at. Addresses equal after
// normalization count once. An address that already has a Membership is skipped, not refused. A
// batch that would pass the Workspace's daily number of invitations (ErrInvitationLimit) is
// refused whole: nothing is invited. An address of a Deactivated member is skipped too, for only a
// Reactivation brings them back (ADR 0318).
// An accepted Invitation stays accepted: inviting its address again creates a new row.
// The inviter's right to invite is read again under the Workspace's lock (requireInviterIn), and a
// Workspace that admits nobody is ErrWorkspaceAdmitsNobody.
func (m *Module) Invite(ctx context.Context, s *ent.Scoped, actor events.Actor, in InviteInput) (Invited, error) {
	emails, err := normalizeEmails(in.Emails)
	if err != nil {
		return Invited{}, err
	}
	var out Invited
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, pub events.Publisher) error {
		ts := l.Scope()
		if err := m.requireInviterIn(ctx, ts, in.InvitedBy); err != nil {
			return err
		}
		members, err := ts.Membership().Query().
			Where(membership.HasUserWith(user.EmailIn(emails...))).
			WithUser().
			All(ctx)
		if err != nil {
			return err
		}
		skipReasons := make(map[emailaddress.Address]SkipReason, len(members))
		for _, mem := range members {
			skipReasons[mem.Edges.User.Email] = SkipAlreadyMember
			if access.IsDeactivated(mem) {
				skipReasons[mem.Edges.User.Email] = SkipDeactivatedMember
			}
		}
		var invitable []emailaddress.Address
		for _, email := range emails {
			if reason, skip := skipReasons[email]; skip {
				out.Skipped = append(out.Skipped, Skipped{Email: email, Reason: reason})
				continue
			}
			invitable = append(invitable, email)
		}
		if err := m.requireRoom(ctx, ts, len(invitable)); err != nil {
			return err
		}
		issuance := issuance{module: m, actor: actor, role: in.Role, invitedBy: in.InvitedBy}
		for _, email := range invitable {
			issued, err := issuance.issue(ctx, ts, pub, email)
			if err != nil {
				return err
			}
			out.Issued = append(out.Issued, issued)
		}
		return nil
	})
	if err != nil {
		return Invited{}, err
	}
	return out, nil
}

// ResendInput is the pending Invitation to renew and the User who renews it.
type ResendInput struct {
	ID        int64
	InvitedBy int64
}

// Resend renews the pending Invitation id of the scoped Workspace as an invite of its address
// does: a fresh link that ends the old one, a fresh expiry and the same Role, recorded as
// `invitation.create` and mailed. It becomes the Invitation of whoever resends it, who holds the new
// link (ADR 0354). It counts against the Workspace's daily number of invitations
// (ErrInvitationLimit). ErrInvitationNotFound when the Invitation is not pending in the Workspace.
// It asks of whoever resends what Invite asks.
func (m *Module) Resend(ctx context.Context, s *ent.Scoped, actor events.Actor, in ResendInput) (Issued, error) {
	var out Issued
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, pub events.Publisher) error {
		ts := l.Scope()
		if err := m.requireInviterIn(ctx, ts, in.InvitedBy); err != nil {
			return err
		}
		inv, err := ts.Invitation().Query().Where(invitation.ID(in.ID), invitation.AcceptedAtIsNil()).Only(ctx)
		if err != nil {
			return db.NotFoundAs(err, ErrInvitationNotFound)
		}
		if err := m.requireRoom(ctx, ts, 1); err != nil {
			return err
		}
		issuance := issuance{module: m, actor: actor, role: inv.Role, invitedBy: in.InvitedBy}
		out, err = issuance.issue(ctx, ts, pub, lo.FromPtr(inv.Email))
		return err
	})
	if err != nil {
		return Issued{}, err
	}
	return out, nil
}

// requireInviterIn refuses an invite, on the transaction ts is bound to, by a member who may no
// longer invite (ADR 0354), and one into a Workspace that admits nobody.
func (m *Module) requireInviterIn(ctx context.Context, ts *ent.Scoped, userID int64) error {
	if _, err := m.members.RequireMemberIn(ctx, ts, userID, memberships.PermMembersManage); err != nil {
		return err
	}
	ws, err := ts.Workspace(ctx)
	if err != nil {
		return err
	}
	if suspension.AdmitsNobody(ws) {
		return ErrWorkspaceAdmitsNobody
	}
	return nil
}

// normalizeEmails puts each address in its account email case, refusing the first that is none on
// `emails[i]`, and drops the repeats of an address already seen.
func normalizeEmails(raw []string) ([]emailaddress.Address, error) {
	if err := validation.Items(fieldname.Emails, len(raw), invitationsbounds.InvitationEmailsMinItems, invitationsbounds.InvitationEmailsMaxItems); err != nil {
		return nil, err
	}
	emails := make([]emailaddress.Address, 0, len(raw))
	for i, r := range raw {
		email, err := validation.AccountEmail(fieldpath.Index(fieldname.Emails, i), r)
		if err != nil {
			return nil, err
		}
		emails = append(emails, email)
	}
	return lo.Uniq(emails), nil
}

// requireRoom refuses a request for n more invitations when the Workspace has fewer left today.
// Every issue counts for the 24 hours after it was made, a renewal and a Resend included, and
// whatever became of its Invitation: the count is the Workspace's InvitationIssue rows, which
// outlive a revocation. A row is a fact, so none is deleted by age (rule 9.3, ADR 0215): the count
// reads the last 24 hours by the (workspace, created_at) index, and a check deletes nothing. The
// caller holds the Workspace's lock, so the count and the issues it admits are one step.
func (m *Module) requireRoom(ctx context.Context, ts *ent.Scoped, n int) error {
	since := m.now().Add(-24 * time.Hour)
	used, err := ts.InvitationIssue().Query().Where(invitationissue.CreatedAtGT(since)).Count(ctx)
	if err != nil {
		return err
	}
	remaining := max(m.perDay-used, 0)
	if n > remaining {
		return ErrInvitationLimit.Args(map[string]any{"Limit": m.perDay, "Remaining": remaining})
	}
	return nil
}

// issuance carries the terms shared by the invitations issued in one request.
type issuance struct {
	module    *Module
	actor     events.Actor
	role      memberrole.Invited
	invitedBy int64
}

// issue writes the Invitation of one address: the pending one renewed (a fresh link, the new
// role), or a new one, with its Audit entry and the event that mails it.
func (i issuance) issue(ctx context.Context, ts *ent.Scoped, pub events.Publisher, email emailaddress.Address) (Issued, error) {
	// The raw token travels in the invite link and is never stored.
	token := credentials.GenerateTokenSecret()
	// One pending Invitation per address: a second invite renews it (a fresh link, the new role).
	// An accepted Invitation is outside the pending key, so inviting its address again inserts a
	// new one and the acceptance stays as it was (ADR 0109).
	id, err := ts.Invitation().Create().
		SetEmail(email).SetRole(i.role).SetTokenHash(credentials.HashSecret(token)).
		SetExpiresAt(i.module.now().Add(InviteTokenTTL)).SetInvitedBy(i.invitedBy).
		OnConflictColumnsWhere(entsql.IsNull(invitation.FieldAcceptedAt), invitation.FieldWorkspaceID, invitation.FieldEmail).
		Update(func(u *ent.InvitationScopedUpsert) {
			u.UpdateRole().UpdateTokenHash().UpdateExpiresAt().UpdateInvitedBy().UpdateUpdatedAt()
		}).
		ID(ctx)
	if err != nil {
		return Issued{}, err
	}
	inv, err := ts.Invitation().Get(ctx, id)
	if err != nil {
		return Issued{}, err
	}
	// The issue is what the daily limit counts (requireRoom).
	if err := ts.InvitationIssue().Create().SetCreatedAt(i.module.now()).Exec(ctx); err != nil {
		return Issued{}, err
	}
	if err := events.RecordAudit(ctx, pub, &events.AuditEntry{
		WorkspaceID: ts.WorkspaceID(),
		Actor:       i.actor,
		Action:      events.ActionInvitationCreate,
		TargetType:  invitation.Label,
		TargetID:    strconv.FormatInt(inv.ID, 10),
		Diff:        map[string]any{invitation.FieldRole: events.Became(string(inv.Role))},
	}); err != nil {
		return Issued{}, err
	}
	if err := pub.Publish(ctx, &identityevents.InvitationCreated{
		WorkspaceID: ts.WorkspaceID(), InvitationID: inv.ID, Email: email.String(), Token: token, InvitedBy: i.invitedBy,
	}); err != nil {
		return Issued{}, err
	}
	return Issued{Invitation: inv, Token: token}, nil
}

// RevokeInvitation deletes a pending Invitation and records `invitation.revoke`.
// ErrInvitationNotFound when the Invitation is not in the scoped Workspace.
func (m *Module) RevokeInvitation(ctx context.Context, s *ent.Scoped, actor events.Actor, id int64) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		_, err := ts.Invitation().Query().Where(invitation.ID(id), invitation.AcceptedAtIsNil()).Only(ctx)
		if err != nil {
			return db.NotFoundAs(err, ErrInvitationNotFound)
		}
		return db.NotFoundAs(m.endIn(ctx, ts, actor, id), lifecycle.ErrInvalidTransition)
	})
}

// EndOfInviterIn ends the Workspace's pending Invitations userID sent, on the transaction ts is bound
// to (ADR 0354): a member who may no longer invite admits no one by a link they still hold. It records
// `invitation.revoke` for each with the system as the actor. The change that takes the right away
// (the teammembers and userdeletion use cases) calls it in the same transaction.
func (m *Module) EndOfInviterIn(ctx context.Context, ts *ent.Scoped, userID int64) error {
	return m.endAllIn(ctx, ts, invitation.InvitedBy(userID))
}

// EndToIn ends the Workspace's pending Invitation to email, on the transaction ts is bound to (ADR
// 0354): the Role it gives was decided before the change that lowers or takes away the Membership of
// the User who holds the address. It records `invitation.revoke` with the system as the actor. The
// teammembers use case calls it in the transaction of that change.
func (m *Module) EndToIn(ctx context.Context, ts *ent.Scoped, email emailaddress.Address) error {
	return m.endAllIn(ctx, ts, invitation.Email(email))
}

// endAllIn ends the pending Invitations which matches, with the system as the actor.
func (m *Module) endAllIn(ctx context.Context, ts *ent.Scoped, which predicate.Invitation) error {
	ids, err := ts.Invitation().Query().
		Where(which, invitation.AcceptedAtIsNil()).
		Order(ent.Asc(invitation.FieldID)).
		IDs(ctx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		// One accepted or revoked meanwhile has ended already.
		if err := m.endIn(ctx, ts, events.Actor{Kind: events.ActorSystem}, id); err != nil && !ent.IsNotFound(err) {
			return err
		}
	}
	return nil
}

// endIn deletes the Invitation id while it is not accepted and records `invitation.revoke` by actor,
// on the transaction ts is bound to; an ent NotFound error, with nothing recorded, when it is no
// longer pending.
func (m *Module) endIn(ctx context.Context, ts *ent.Scoped, actor events.Actor, id int64) error {
	if err := ts.Invitation().DeleteOneID(id).Where(invitation.AcceptedAtIsNil()).Exec(ctx); err != nil {
		return err
	}
	return m.bus.RecordAuditIn(ctx, ts, &events.AuditEntry{
		WorkspaceID: ts.WorkspaceID(),
		Actor:       actor,
		Action:      events.ActionInvitationRevoke,
		TargetType:  invitation.Label,
		TargetID:    strconv.FormatInt(id, 10),
	})
}
