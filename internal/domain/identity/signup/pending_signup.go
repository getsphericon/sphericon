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
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

// PendingSignup completes a provider Sign-up after the person answers the Sign-up items.
type PendingSignup struct {
	users      *users.Module
	invited    *users.InvitedAccounts
	links      *users.Links
	consents   *consentrecords.Module
	enrollment *Enrollment
}

// NewPendingSignup builds completion of a pending provider Sign-up.
func NewPendingSignup(accounts *users.Module, invited *users.InvitedAccounts, links *users.Links, consents *consentrecords.Module, enrollment *Enrollment) *PendingSignup {
	return &PendingSignup{users: accounts, invited: invited, links: links, consents: consents, enrollment: enrollment}
}

// CompletePendingSignup is the person's answers to the Sign-up items completing the pending
// sign-up a signed reference names (ADR 0062, users.Links.PendingSignup). A reference that names
// nothing open is users.ErrPendingSignupGone. The answers are checked next, as the provider screen's
// (consentrecords.Module.Check), and a refused one is the *validation.FieldsError that names it, with
// nothing written and the pending sign-up still open. Then, in one transaction, it takes the
// pending sign-up (open at now), creates the Verified User with the provider's address and name, or
// takes over the Unverified User that holds the address, as a provider sign-in without items does,
// its Linked identity, the Consent records of the answers, the Membership of the Invitation the
// flow began from (users.InvitedAccounts.CompletePendingSignupIn), and the first Workspace, as a provider
// sign-up without items does. The User owes the Sign-up survey when the Instance asks for it
// (ADR 0055), unless the sign-up accepts an Invitation. The sign-in it ends is
// recorded as `user.login` by the provider, as SignInWithProvider records one; an entry that fails
// is logged and does not undo the sign-up. It returns the User and the pending sign-up it came
// from. users.ErrPendingSignupGone when the pending sign-up is no longer open, its Invitation no
// longer pending, or its address or provider account was taken meanwhile; nothing is written then.
func (m *PendingSignup) CompletePendingSignup(ctx context.Context, reference string, answers []consentanswers.Answer) (*SignupCompleted, error) {
	pending, err := m.links.PendingSignup(ctx, reference)
	if err != nil {
		return nil, err
	}
	id := pending.ID
	consents, err := m.consents.Check(ctx, answers, consentdecision.ProviderScreen)
	if err != nil {
		return nil, err
	}
	in := users.CompletePendingSignupInput{ID: id, Consents: consents, SurveyDue: m.enrollment.surveyDue()}
	var taken *ent.PendingSignup
	completed, _, err := m.enrollment.verified(ctx, func(tx *ent.Client, _ events.Publisher) (*ent.User, *Joined, error) {
		// The decision, the switch included, is taken again in the transaction that creates the
		// User: a sign-up closed while the person answered the items is respected (ADR 0237).
		done, err := m.invited.CompletePendingSignupIn(ctx, tx, in)
		taken = done.Pending
		if err != nil {
			return nil, nil, err
		}
		return m.enrollment.provedByProviderIn(ctx, tx, done.User, done.Pending.MailboxProven, nil)
	})
	if errors.Is(err, users.ErrMailboxProofDue) {
		// The address started to grant something: the person signs in again and follows the link.
		return nil, users.ErrPendingSignupGone
	}
	if refused, ok := errors.AsType[*users.SigninRefusedError](err); ok && refused.Reason == signinreason.SignupClosed {
		return nil, ErrSignupClosed
	}
	if err != nil {
		return nil, err
	}
	m.users.RecordLogin(ctx, completed, taken.Provider)
	return &SignupCompleted{User: completed, PendingSignup: taken, Session: sessions.Provider(taken.CreatedAt)}, nil
}

// SignupCompleted is a completed pending sign-up: the User it made Verified and the pending
// sign-up it came from.
type SignupCompleted struct {
	User          *ent.User
	PendingSignup *ent.PendingSignup
	// Session is the session the completed sign-up starts: a provider login at the time of the
	// sign-in that began it.
	Session sessions.Session
}
