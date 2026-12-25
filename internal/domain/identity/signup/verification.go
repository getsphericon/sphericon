package signup

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/consentanswers"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

// Verification finishes a Sign-up from email and resets passwords from a recovery link.
type Verification struct {
	bus        *events.Bus
	users      *users.Module
	links      *users.Links
	enrollment *Enrollment
	proof      *FirstProof
	consents   *consentrecords.Module
}

// NewVerification builds verification and recovery from email links.
func NewVerification(bus *events.Bus, accounts *users.Module, links *users.Links, enrollment *Enrollment, proof *FirstProof, consents *consentrecords.Module) *Verification {
	return &Verification{bus: bus, users: accounts, links: links, enrollment: enrollment, proof: proof, consents: consents}
}

// Verified is a User a step made Verified, and the Workspace they land in next: the one joined by
// domain, else their first.
type Verified struct {
	User    *ent.User
	Landing *ent.Workspace
	// Session is the session the verification starts: it proves the mailbox only.
	Session sessions.Session
}

// VerifyEmailLinkInput is a followed verification link: its token, the Sign-up browser cookie the
// request carries, and the password and the answers to the Sign-up items a request from another
// browser must send (ADR 0062).
type VerifyEmailLinkInput struct {
	Token       string
	Browser     string
	Password    string
	SignupItems []consentanswers.Answer
}

// ResetPasswordLinkInput is a followed reset link: its token, the new password, the Sign-up
// browser cookie the request carries and, for a reset that completes a Sign-up from another
// browser, the answers to the Sign-up items.
type ResetPasswordLinkInput struct {
	Token       string
	Browser     string
	Password    string
	SignupItems []consentanswers.Answer
}

// ErrResetItemsNeeded is a reset that would complete a Sign-up outside the Sign-up browser with
// no answers while Sign-up items are in effect: the page shows them and sends the reset again.
// Only a standing link gets it; nothing changes and the link stays valid.
var ErrResetItemsNeeded = validation.Incomplete("signup: the sign-up items are needed to complete the sign-up", i18n.ErrorsResetSignupItemsNeeded)

// PasswordReset is a password set from a reset link: the User, and whether it completed their
// Sign-up.
type PasswordReset struct {
	User            *ent.User
	CompletedSignUp bool
}

// VerifyEmail completes the Sign-up a read verification link names (ADR 0030), in one
// transaction: it stamps the Verified email, sets the password hash the link was read with, bumps
// the session epoch (ending every session issued before, as a password change does) and creates the
// User's first Workspace, named users.FirstWorkspaceName, with the User as owner. It records
// `workspace.create` and `user.email_verify` in that Workspace's Audit log and returns the User.
// The address was just proven, so it is a domain-join step (ADR 0051): a verified Join domain equal
// to its domain, with the switch on, makes the User a `member` of that Workspace before the first
// Workspace is created. The Sign-up is complete, so it publishes identityevents.UserSignedUp, which
// welcomes the User. Landing is where the User goes next: the joined Workspace, else the first one.
// users.ErrAlreadyVerified when the User is no longer Unverified (a used link),
// users.ErrVerifyLinkInvalid when the stored password was replaced since the link was read.
// consents, the answers the follower of the link gave to the Sign-up items (none in the Sign-up
// browser), are written in the same transaction.
func (m *Verification) VerifyEmail(ctx context.Context, read users.VerificationLinkRead, consents consentrecords.Consents) (*Verified, error) {
	return m.complete(ctx, consents, func(tx *ent.Client) (*ent.User, error) {
		return m.users.VerifyByLinkIn(ctx, tx, read)
	})
}

// complete is the completion of a Sign-up whose User mark makes Verified on its transaction, with
// the Consent records of consents, which become the User's current answers.
func (m *Verification) complete(ctx context.Context, consents consentrecords.Consents, mark func(tx *ent.Client) (*ent.User, error)) (*Verified, error) {
	verified, landing, err := m.enrollment.verified(ctx, func(tx *ent.Client, pub events.Publisher) (*ent.User, *Joined, error) {
		usr, err := mark(tx)
		if err != nil {
			return nil, nil, err
		}
		if err := m.consents.Write(ctx, tx, usr.ID, consents); err != nil {
			return nil, nil, err
		}
		return m.enrollment.provedIn(ctx, tx, usr, pub.Publish(ctx, signUpCompleted(usr)))
	})
	if err != nil {
		return nil, err
	}
	return &Verified{User: verified, Landing: landing, Session: sessions.Email()}, nil
}

// VerifyEmailLink completes a Sign-up from its verification link: the link is read first
// (users.Links.Verification, with its refusals), then VerifyEmail, whose User and landing it
// returns. Outside the Sign-up browser the answers stored at Sign-up are not the follower's, so
// in.SignupItems are checked and replace them (consentrecords.Module.CheckReplacing): a refused
// one is the *validation.FieldsError that names it, with nothing changed. A link that loses the race
// to another one is users.ErrVerifyLinkUsed.
func (m *Verification) VerifyEmailLink(ctx context.Context, in VerifyEmailLinkInput) (*Verified, error) {
	read, err := m.links.Verification(ctx, users.VerificationInput{Token: in.Token, Browser: in.Browser, Password: in.Password})
	if err != nil {
		return nil, err
	}
	var consents consentrecords.Consents
	if !read.SignUpBrowser {
		if consents, err = m.consents.CheckReplacing(ctx, in.SignupItems, consentdecision.VerificationLink); err != nil {
			return nil, err
		}
	}
	verified, err := m.VerifyEmail(ctx, read, consents)
	return verified, users.LinkUsed(err)
}

// UndoEmailChange follows the former mailbox's recovery link (ADR 0198), in one transaction: the
// former address comes back without a password, every session ends, and the ways into the account
// added since the change was confirmed go. users.ErrConfirmLinkInvalid when the link does not stand.
func (m *Verification) UndoEmailChange(ctx context.Context, token string) error {
	read, err := m.links.EmailRecovery(token)
	if err != nil {
		return err
	}
	return m.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		since, err := m.links.UndoEmailChangeIn(ctx, tx, read)
		if err != nil {
			return err
		}
		return m.proof.dropAddedSinceIn(ctx, tx, read.UserID, since)
	})
}

// ResetPasswordLink sets the User's password from a reset link (ADR 0030): the password rule and
// the link first (users.Links.PasswordReset), then the reset. The link was mailed to the login
// address, so following it proves the address as much as the verification link does: for an
// Unverified User it completes the Sign-up exactly as VerifyEmail (Verified email, first
// Workspace, `user.email_verify`, the welcome) and reports CompletedSignUp with the User. For a
// Verified User it is only a password change, recorded like
// users.Module.ChangeProfile, and mailed to the owner the same way. Either way every earlier session ends.
//
// Completing a Sign-up outside the Sign-up browser asks the Sign-up items as VerifyEmailLink does
// (ErrResetItemsNeeded without answers). They are asked only after the link stood, so a request
// without a standing link learns nothing of the User.
func (m *Verification) ResetPasswordLink(ctx context.Context, in ResetPasswordLinkInput) (*PasswordReset, error) {
	link, err := m.links.PasswordReset(ctx, users.PasswordResetInput{Token: in.Token, Password: in.Password, Browser: in.Browser})
	if err != nil {
		return nil, err
	}
	if link.Unverified {
		consents, err := m.resetConsents(ctx, link, in.SignupItems)
		if err != nil {
			return nil, err
		}
		verified, err := m.complete(ctx, consents, func(tx *ent.Client) (*ent.User, error) {
			return m.users.ResetByLinkIn(ctx, tx, link)
		})
		if err == nil {
			return &PasswordReset{User: verified.User, CompletedSignUp: true}, nil
		}
		if refused, ok := errors.AsType[*users.SigninRefusedError](err); ok && refused.Reason == signinreason.SignupClosed {
			return nil, ErrSignupClosed
		}
		if !errors.Is(err, users.ErrAlreadyVerified) {
			return nil, err
		}
		// A concurrent link verified the User first: this is now a plain password change.
	}
	var reset *ent.User
	err = m.bus.WithinTx(ctx, func(tx *ent.Client, pub events.Publisher) error {
		done, err := m.users.ResetVerifiedPasswordIn(ctx, tx, link)
		if err != nil {
			return err
		}
		reset, err = m.proof.afterProofIn(ctx, tx, done.User, done.FirstProof)
		if err != nil {
			return err
		}
		return pub.Publish(ctx, &identityevents.PasswordChanged{UserID: reset.ID, Email: reset.Email.String()})
	})
	if err != nil {
		return nil, err
	}
	return &PasswordReset{User: reset}, nil
}

// resetConsents is the answers a reset that completes a Sign-up records: none in the Sign-up
// browser, else the ones sent with it.
func (m *Verification) resetConsents(ctx context.Context, link users.ResetLinkRead, answers []consentanswers.Answer) (consentrecords.Consents, error) {
	var none consentrecords.Consents
	if link.SignUpBrowser {
		return none, nil
	}
	if len(answers) == 0 {
		asks, err := m.consents.Asks(ctx)
		if err != nil {
			return none, err
		}
		if asks {
			return none, ErrResetItemsNeeded
		}
	}
	return m.consents.CheckReplacing(ctx, answers, consentdecision.PasswordReset)
}
