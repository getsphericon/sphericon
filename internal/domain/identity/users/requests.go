package users

import (
	"context"
	"log/slog"
	"strings"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/botcheck"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Requests are the account's requests for a mailed link (ADR 0030, ADR 0031, ADR 0050): a password
// reset, the verification link sent again, an email change and the deletion link of a User with no
// password. A request changes no state of its own: it takes a slot of the address's mail budget
// where the request has one, and publishes its event in a transaction of its own
// (identityevents.LinkRequested, identityevents.AddressClaimed), which the Notices mail with a link minted then
// (ADR 0105).
//
// A request that must not tell whether an address holds a User does the same work for every
// address (a slot of the budget, a lookup, a published event) and publishes its event with Deliver
// false where no mail is due. Publishing is best-effort for the same reason: a failure is logged,
// never answered (it would differ from the answer the other addresses get), and a lost request is
// asked for again.
type Requests struct {
	profile             *Profile
	users               *Module
	attempts            *throttle.Attempts
	requireVerification bool
	systemSender        bool
	botCheck            *botcheck.Guard
}

// NewRequests builds the requests over the Users and the mail budgets of the addresses.
// systemSender is whether the Instance has a System sender to mail the links with. botCheck checks
// the token of the password reset and the verification resend (ADR 0237); nil, or off, checks nothing.
func NewRequests(a *Module, profile *Profile, attempts *throttle.Attempts, requireVerification, systemSender bool, botCheck *botcheck.Guard) *Requests {
	return &Requests{profile: profile, users: a, attempts: attempts, requireVerification: requireVerification, systemSender: systemSender, botCheck: botCheck}
}

// PasswordReset asks for a reset link to the address typed. What no account can be mailed at
// (validation.AccountEmail) is refused on its field, which tells nothing of who has an account.
// Every other address takes a slot of its budget and is looked up; only one that holds a User and
// was granted the slot is mailed, and its link, bound to the password as it is then, works once.
// With the bot check on, botToken is verified before anything else (ADR 0237); once it has passed,
// a well-formed address is answered silently as before (ADR 0031).
func (r *Requests) PasswordReset(ctx context.Context, typed, botToken string) error {
	if err := r.botCheck.Check(ctx, botcheck.ActionPasswordRecovery, botToken); err != nil {
		return err
	}
	address, err := validation.AccountEmail(fieldname.Email, typed)
	if err != nil {
		return err
	}
	email := address.String()
	// Unknown addresses spend their budget exactly like known ones.
	granted, err := r.attempts.Take(ctx, throttle.KindPasswordReset, email)
	if err != nil {
		return err
	}
	u, err := r.users.UserByTypedEmail(ctx, email)
	if err != nil {
		return err
	}
	request := &identityevents.LinkRequested{Action: identityevents.NameUserPasswordResetRequested, Email: email}
	if u != nil {
		request.UserID, request.Email, request.Deliver = u.ID, u.Email.String(), granted
	}
	r.publish(ctx, request)
	return nil
}

// ResendInput is a request for the verification link again: the address as typed and the token of
// the bot-check widget (ADR 0237).
type ResendInput struct {
	Email    string
	BotToken string
}

// Verification asks for the verification link of the address typed again, the same link as at
// Sign-up: it works until the password is replaced or the address verified, whichever browser asks.
// Every address takes a slot of the Sign-up's budget (ADR 0223). With the verification gate off,
// the budget stays silent. Of accepted requests, only those for an Unverified User deliver mail.
// With the bot check on, in.BotToken is verified before anything else (ADR 0237).
func (r *Requests) Verification(ctx context.Context, in ResendInput) (throttle.VerificationSchedule, error) {
	if err := r.botCheck.Check(ctx, botcheck.ActionVerificationResend, in.BotToken); err != nil {
		return throttle.VerificationSchedule{}, err
	}
	email := strings.TrimSpace(in.Email)
	if email == "" {
		return throttle.VerificationSchedule{}, nil
	}
	var schedule throttle.VerificationSchedule
	var err error
	granted := true
	if r.requireVerification {
		schedule, err = r.attempts.TakeVerification(ctx, email)
	} else {
		granted, err = r.attempts.Take(ctx, throttle.KindSignUp, email)
	}
	if err != nil {
		return throttle.VerificationSchedule{}, err
	}
	u, err := r.users.UserByTypedEmail(ctx, email)
	if err != nil {
		return throttle.VerificationSchedule{}, err
	}
	request := &identityevents.LinkRequested{Action: identityevents.NameUserVerificationRequested, Email: email}
	if u != nil {
		request.UserID, request.Email, request.Deliver = u.ID, u.Email.String(), granted && u.EmailVerifiedAt == nil
		if request.Deliver {
			request.SessionEpoch = u.SessionEpoch
		}
	}
	if request.Deliver && !r.systemSender {
		// The operator's alert: links requested after a sender is configured go out.
		messaging.RecordVerificationSenderConfigurationFailure(ctx)
	}
	r.publish(ctx, request)
	return schedule, nil
}

// EmailChangeInput is a User's ask to change their login address: the new address as typed and
// the current password that proves them.
type EmailChangeInput struct {
	NewEmail        string
	CurrentPassword string
}

// EmailChange asks for the change of u's login address to in.NewEmail, once u proves their
// current password. The address is checked first (NewEmailFor), so a refused one costs no proof;
// the password is proven the way a login does (provePassword), its refusal coming back as it is.
// Whether the new address is Taken is never told to the requester (ADR 0031): every request
// takes a slot of the address's budget and publishes exactly one event for it, the request of the
// confirm link when it is free, the claim of the address, whose owner is told without a token,
// when it is Taken; a spent budget publishes it undelivered.
func (r *Requests) EmailChange(ctx context.Context, u *ent.User, in EmailChangeInput) error {
	newEmail, err := NewEmailFor(u, in.NewEmail)
	if err != nil {
		return err
	}
	if err := r.profile.provePassword(ctx, u, in.CurrentPassword); err != nil {
		return err
	}
	granted, err := r.attempts.Take(ctx, throttle.KindEmailChange, newEmail.String())
	if err != nil {
		return err
	}
	taken, err := r.users.EmailTaken(ctx, newEmail)
	if err != nil {
		return err
	}
	if taken {
		r.publish(ctx, &identityevents.AddressClaimed{Email: newEmail.String(), Deliver: granted})
	} else {
		r.publish(ctx, &identityevents.LinkRequested{Action: identityevents.NameUserEmailChangeRequested, UserID: u.ID, Email: newEmail.String(), SessionEpoch: u.SessionEpoch, Deliver: granted})
	}
	return nil
}

// DeletionLink asks for the one-time deletion link of the User userID, who has no password
// (ConfirmsDeletionByLink), to their Verified address. Like
// the email change, every request takes a slot of the address's budget; a spent budget publishes
// the request undelivered.
func (r *Requests) DeletionLink(ctx context.Context, userID int64) error {
	u, err := r.users.User(ctx, userID)
	if err != nil {
		return err
	}
	if err := ConfirmsDeletionByLink(u); err != nil {
		return err
	}
	granted, err := r.attempts.Take(ctx, throttle.KindEmailChange, u.Email.String())
	if err != nil {
		return err
	}
	r.publish(ctx, &identityevents.LinkRequested{Action: identityevents.NameUserDeletionRequested, UserID: u.ID, Email: u.Email.String(), Deliver: granted})
	return nil
}

// SigninConfirmation holds the provider sign-in in until the link mailed to its address is followed
// (ADR 0048): the pending sign-up and the request of its mail are written in one transaction. It
// takes a slot of the address's Sign-up mail budget (ADR 0025); with none left it writes and mails
// nothing and returns nil, so the link mailed before stays the one that works.
func (r *Requests) SigninConfirmation(ctx context.Context, in ProviderLogin) (*ent.PendingSignup, error) {
	granted, err := r.attempts.Take(ctx, throttle.KindSignUp, in.Email.String())
	if err != nil || !granted {
		return nil, err
	}
	if !r.systemSender {
		// The operator's alert, as for a verification link nothing can mail.
		messaging.RecordVerificationSenderConfigurationFailure(ctx)
	}
	var held *ent.PendingSignup
	err = r.users.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		var err error
		held, err = r.users.holdPendingIn(ctx, tx, in, SigninConfirmationTTL)
		if err != nil {
			return err
		}
		return r.users.bus.PublishIn(ctx, tx, &identityevents.SigninConfirmationRequested{PendingSignupID: held.ID})
	})
	return held, err
}

// publish publishes request in a transaction of its own, best-effort.
func (r *Requests) publish(ctx context.Context, request events.DomainEvent) {
	if err := r.users.bus.Publish(ctx, request); err != nil {
		slog.WarnContext(ctx, "request not published", "event", request.EventName(), "error", err)
	}
}
