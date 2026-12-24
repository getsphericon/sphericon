package users

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/consentanswers"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// The acceptance of an Invitation (ADR 0030, ADR 0062) makes or completes the User the
// Invitation names, so it is this module's; the Invitation itself is internal/domain/identity/invitations'.

var (
	// ErrSignInRequired means the invited address belongs to a Verified User and no
	// session was presented: only that User's own session may accept.
	ErrSignInRequired = validation.Unauthorized("users: sign in to accept this invitation", i18n.ErrorsInvitationSignInRequired)
	// ErrWrongAccount means the presented session is another User's than the
	// Verified User the invitation is for.
	ErrWrongAccount = validation.Denied("users: this invitation is for another account", i18n.ErrorsInvitationOtherAccount)
)

// The refusals of accepting an Invitation for an address with no Verified User without a name and
// a password: the invitee sets up the account, so both are required.
var (
	ErrNameRequired     = validation.RefuseField(fieldname.Name, "users: name is required", i18n.ErrorsNameRequired)
	ErrPasswordRequired = validation.RefuseField(fieldname.Password, "users: password is required", i18n.ErrorsPasswordRequired)
)

// credentialsRequired refuses the acceptance on each of the two fields left blank, nil when both are
// given.
func credentialsRequired(name, password string) error {
	var nameErr, passwordErr error
	if name == "" {
		nameErr = ErrNameRequired
	}
	if password == "" {
		passwordErr = ErrPasswordRequired
	}
	return formLabels.Fields(nameErr, passwordErr)
}

// InvitationAcceptance is what the person who follows an Invitation link gives.
type InvitationAcceptance struct {
	// Name and Password set up the account of an address no Verified User holds.
	Name     string
	Password string
	// SignupItems is that account's answers to the Sign-up items (ADR 0062).
	SignupItems []consentanswers.Answer
	// SessionEmail is the login email of the session the request carried ("" for none).
	SessionEmail emailaddress.Address
}

// InvitedAccounts accepts Invitations and completes provider Sign-ups, including those
// begun from an Invitation.
type InvitedAccounts struct {
	users       *Module
	invitations *invitations.Module
	members     *memberships.Module
}

// NewInvitedAccounts builds the transactions that create and admit invited accounts.
func NewInvitedAccounts(users *Module, invites *invitations.Module, members *memberships.Module) *InvitedAccounts {
	return &InvitedAccounts{users: users, invitations: invites, members: members}
}

// AcceptInvitationLink accepts the pending Invitation whose link carries token (AcceptInvitation):
// invitations.ErrInvitationLinkNotFound, before anything else is checked, when it names none. The
// token is the authorization, so no Workspace is known up front.
func (a *InvitedAccounts) AcceptInvitationLink(ctx context.Context, token string, in InvitationAcceptance) error {
	inv, err := a.invitations.PendingInvitation(ctx, token)
	if err != nil {
		return err
	}
	return a.AcceptInvitation(ctx, inv, in)
}

// AcceptInvitation turns a pending Invitation into a Membership. A Verified User is
// attached only with their own session (ErrSignInRequired without one, ErrWrongAccount
// for another User's), decided on the row read inside the transaction, and is asked nothing
// more: consent follows the User, not the Workspace (ADR 0062). For an address with no User
// or an Unverified User (ADR 0030) the name and password are required (a *validation.FieldsError naming both
// otherwise) and the Sign-up items are answered as on the sign-up form (a
// *validation.FieldsError refuses the answers): the link stands for the address, so the User is
// created, or the Unverified User's row completed (name and password set, Verified email stamped,
// session epoch bumped, `user.email_verify` audited). The link proves nothing (ADR 0158): its token
// is the inviter's too, so accepting stamps no proof of the address and joins no Workspace by its
// domain (ADR 0051). Nothing
// the person who signed up set survives but their Consent records, which are only added to:
// the answers are recorded after them with the source Invitation, and the latest per item is
// the current one. If the address was verified meanwhile that is ErrSignInRequired too
// (wrapping ErrAlreadyVerified): the address now has a Verified User, who signs in to accept. The
// Membership is created (a duplicate is not an error), the Invitation marked accepted and
// the acceptance audited, all in one transaction. A password sent is checked against the password
// rule first, whether or not it is asked.
func (a *InvitedAccounts) AcceptInvitation(ctx context.Context, inv *ent.Invitation, in InvitationAcceptance) error {
	// A password that is sent must pass its rule, whether or not the transaction asks for one.
	if in.Password != "" {
		if err := checkPassword(in.Password); err != nil {
			return err
		}
	}
	// The answers are checked before the transaction, which says on the row it reads whether
	// they are asked at all.
	consents, err := a.users.consents.Check(ctx, in.SignupItems, consentdecision.Invitation)
	refused, itemsRefused := errors.AsType[*validation.FieldsError](err)
	if err != nil && !itemsRefused {
		return err
	}
	account := newAccount{name: in.Name, password: in.Password, consents: consents, refused: refused}
	err = a.users.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		return a.acceptInvitationIn(ctx, tx, inv, account, in.SessionEmail)
	})
	if errors.Is(err, ErrAlreadyVerified) {
		return fmt.Errorf("%w: %w", ErrSignInRequired, err)
	}
	return err
}

// acceptInvitationIn is AcceptInvitation in the caller's bus transaction tx, publishing there. account
// sets up the account of an address no Verified User holds; a caller that accepts for a Verified
// User by its proof of the address (sessionEmail) passes none. The Invitation is read again in tx
// and locked: one revoked, expired or reissued since inv was read, which ends its link and may
// change its Role, is invitations.ErrInvitationLinkNotFound.
func (a *InvitedAccounts) acceptInvitationIn(ctx context.Context, tx *ent.Client, inv *ent.Invitation, account newAccount, sessionEmail emailaddress.Address) error {
	at := a.users.now()
	inv, err := a.invitations.LockPendingIn(ctx, tx.Scoped(inv.WorkspaceID), inv)
	if err != nil {
		return err
	}
	role := memberships.InvitedRole(inv.Role)
	u, byInvitation, err := a.invitee(ctx, tx, inv, account, sessionEmail, at)
	if err != nil {
		return err
	}

	ts := tx.Scoped(inv.WorkspaceID)
	actor := events.SessionActor(u.ID, u.Name)
	existing, err := a.ensureMembership(ctx, ts, u, role)
	if err != nil {
		return err
	}
	if err := a.invitations.AcceptableOver(existing); err != nil {
		return err
	}
	if existing != nil && memberships.IsAdmin(role) {
		// An explicit Invitation raises a member to admin; it never lowers a Role.
		existing.Edges.User = u
		if err := a.members.RaiseToAdminIn(ctx, ts, actor, existing); err != nil {
			return err
		}
	}

	if err := a.invitations.MarkAcceptedIn(ctx, ts, inv.ID); err != nil {
		return err
	}
	if byInvitation {
		if err := recordActionOnUserIn(ctx, a.users.bus, tx, ActionOnUser{Actor: actor, User: u, Action: events.ActionUserEmailVerify}, inv.WorkspaceID); err != nil {
			return err
		}
	}
	return a.users.bus.RecordAuditIn(ctx, ts, &events.AuditEntry{
		WorkspaceID: inv.WorkspaceID,
		Actor:       actor,
		Action:      events.ActionInvitationAccept,
		TargetType:  invitation.Label,
		TargetID:    strconv.FormatInt(inv.ID, 10),
		TargetName:  u.Name,
		Diff:        map[string]any{invitation.FieldRole: events.Became(string(inv.Role))},
	})
}

// newAccount is what sets up the account of an invited address no Verified User holds: the name,
// the password, and the Consent records of the answers to the Sign-up items or their refusal.
type newAccount struct {
	name     string
	password string
	consents consentrecords.Consents
	refused  *validation.FieldsError
}

// invitee resolves the User an Invitation is accepted by: a Verified User by their own session,
// any other address by the account the link's holder sets up (ADR 0030), with the Consent
// records of its answers (ADR 0062). byInvitation is true when the User was created or completed
// from the link, which Verifies the address but proves it not (ADR 0158).
func (a *InvitedAccounts) invitee(ctx context.Context, tx *ent.Client, inv *ent.Invitation, account newAccount, sessionEmail emailaddress.Address, at time.Time) (u *ent.User, byInvitation bool, err error) {
	// Only a pending Invitation has an address: an accepted one is past accepting.
	if inv.Email == nil {
		return nil, false, lifecycle.ErrInvalidTransition
	}
	email := *inv.Email
	u, err = tx.User.Query().Where(user.Email(email)).Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return nil, false, err
	}
	if err == nil && u.EmailVerifiedAt != nil {
		return u, false, ownSession(email, sessionEmail)
	}
	name := strings.TrimSpace(account.name)
	if err := credentialsRequired(name, account.password); err != nil {
		return nil, false, err
	}
	if account.refused != nil {
		return nil, false, account.refused
	}
	name, nerr := validation.UserName(name)
	if nerr != nil {
		return nil, false, nerr
	}
	hash, herr := a.users.passwords.Hash(account.password)
	if herr != nil {
		return nil, false, herr
	}
	if ent.IsNotFound(err) {
		err = constraints.Write(ctx, tx, func() error {
			var cerr error
			u, cerr = tx.User.Create().
				SetName(name).
				SetEmail(email).
				SetPasswordHash(hash).
				SetEmailVerifiedAt(at).
				Save(ctx)
			return cerr
		})
	} else {
		u, err = a.users.markVerifiedIn(ctx, tx, MarkVerifiedInput{UserID: u.ID, Name: name, PasswordHash: &hash}, at)
		if err == nil {
			// The person who signed up is an invitee now, not a public Sign-up.
			err = clearSurveyDue(ctx, tx, u.ID)
		}
	}
	if err != nil {
		return nil, false, err
	}
	if err := a.users.consents.Write(ctx, tx, u.ID, account.consents); err != nil {
		return nil, false, err
	}
	return u, true, nil
}

// AcceptInvitationByProofIn accepts inv for the Verified User who holds its address, which the
// caller has proof of (email, a Sign-in provider's), on the transaction tx that made that User, so
// an Invitation that ended meanwhile creates nobody.
func (a *InvitedAccounts) AcceptInvitationByProofIn(ctx context.Context, tx *ent.Client, inv *ent.Invitation, email emailaddress.Address) error {
	return a.acceptInvitationIn(ctx, tx, inv, newAccount{}, email)
}

// ownSession accepts for a Verified User by their own session (ADR 0030): ErrSignInRequired without
// one, ErrWrongAccount for another User's. It proves nothing about the address (ADR 0158).
func ownSession(invitedEmail, sessionEmail emailaddress.Address) error {
	if sessionEmail == "" {
		return ErrSignInRequired
	}
	// Both are stored addresses, in Email case.
	if sessionEmail != invitedEmail {
		return ErrWrongAccount
	}
	return nil
}

// ensureMembership returns the User's Membership in the scoped Workspace, creating it with role
// when there is none.
func (a *InvitedAccounts) ensureMembership(ctx context.Context, ts *ent.Scoped, u *ent.User, role memberrole.Role) (*ent.Membership, error) {
	existing, err := ts.Membership().Query().Where(membership.UserID(u.ID)).Only(ctx)
	if !ent.IsNotFound(err) {
		return existing, err
	}
	// DO NOTHING rather than catching a unique violation, which would abort the
	// transaction. A concurrent accept that inserted first leaves nothing to write
	// (db.Inserted); its Membership is read back, so the rules below still apply.
	err = a.members.AddInvitedIn(ctx, ts, u.ID, role)
	inserted, err := db.Inserted(err)
	switch {
	case err != nil:
		return nil, err
	case !inserted:
		return ts.Membership().Query().Where(membership.UserID(u.ID)).Only(ctx)
	}
	// Created: nothing was there before, so no earlier Membership to compare with.
	return nil, nil
}
