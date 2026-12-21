package signup

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/botcheck"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/domain/identity/joinlinks"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/consentanswers"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/kernel/addresscheck"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Registration handles password Sign-up with or without email verification.
type Registration struct {
	bus        *events.Bus
	users      *users.Module
	consents   *consentrecords.Module
	passwords  *credentials.Hasher
	enrollment *Enrollment
	signUp     SignUpConfig
	// The race test replaces this lookup to replay a lookup that misses before the winning write.
	lookup func(context.Context, emailaddress.Address) (*ent.User, bool, error)
}

// NewRegistration builds password Sign-up.
func NewRegistration(bus *events.Bus, accounts *users.Module, consents *consentrecords.Module,
	passwords *credentials.Hasher, enrollment *Enrollment, cfg SignUpConfig,
) *Registration {
	m := &Registration{bus: bus, users: accounts, consents: consents, passwords: passwords, enrollment: enrollment, signUp: cfg}
	m.lookup = m.lookupUser
	return m
}

// ErrSignupClosed is a password Sign-up on an Instance whose sign-up is closed (ADR 0237). It is
// decided before the form or the address is read, so every address gets the same answer (ADR
// 0031); the message points to an Invitation or a Sign-in provider.
var ErrSignupClosed = validation.Denied("signup: sign-up is closed on this instance", i18n.ErrorsSignupClosed).Coded(validation.CodeSignupClosed)

// The refusals of the address check of a password Sign-up (ADR 0117, ADR 0237), each reported
// against the email.
var (
	// ErrEmailDisposable is an address at a disposable mailbox provider.
	ErrEmailDisposable = validation.RefuseField(fieldname.Email, "signup: the email is at a disposable mailbox provider", i18n.ErrorsEmailDisposable)
	// ErrEmailDomainNoMail is an address whose domain DNS says cannot receive mail.
	ErrEmailDomainNoMail = validation.RefuseField(fieldname.Email, "signup: the email's domain does not accept mail", i18n.ErrorsEmailDomainNoMail)
)

// SignUpInput is the Sign-up form as typed.
type SignUpInput struct {
	Name     string
	Email    string
	Password string
	// SignupItems is the answers to the Sign-up items the form showed (ADR 0062).
	SignupItems []consentanswers.Answer
	// BotToken is the token of the page's bot-check widget (ADR 0237), checked only while the
	// Instance has the operator's keys.
	BotToken string
	// JoinLink is the raw token of the Join link the form was opened from (ADR 0317), "" for none.
	// It opens a closed sign-up, behind the same bot check, and the person joins its Workspace when
	// the address is verified (at once with verification off).
	JoinLink string
}

// SignUpResult is the answer of a Sign-up that went through. With verification required, Browser
// is the Sign-up browser's value, whatever the address; without, the User is Verified with its
// first Workspace and the welcome mail is queued.
type SignUpResult struct {
	// Browser is the random value of the Sign-up browser's cookie, for a Sign-up that a
	// verification link follows; empty otherwise. Its hash is what the link carries.
	Browser      string
	Verification throttle.VerificationSchedule
}

// Budget schedules verification mail by address (ADR 0223).
type Budget interface {
	TakeVerification(ctx context.Context, address string) (throttle.VerificationSchedule, error)
}

// SignUpConfig is what a Sign-up needs besides the modules and the password hasher.
type SignUpConfig struct {
	// Budget is the mail budget of an address, a seam to the infrastructure's throttle.
	Budget Budget
	// RequireVerification is the email verification gate (ADR 0030): on in the saas Mode.
	RequireVerification bool
	// Mail is the DNS the address check reads an address's domain from (ADR 0117); nil leaves
	// every domain's verdict unknown, so only a disposable address is refused.
	Mail addresscheck.Resolver
	// SystemSender is whether the Instance has a System sender to mail the verification link
	// with. Without one a request of a link still goes out as an event, and the operator is
	// alerted (ADR 0229).
	SystemSender bool
	// BotCheck checks the token of the bot-check widget (ADR 0237); nil, or a Guard that is off,
	// checks nothing.
	BotCheck *botcheck.Guard
	// JoinLinks finds the Join link a sign-up began from (ADR 0317).
	JoinLinks *joinlinks.Module
}

// SignUp is a person creating a User for themself with a name, an email and a password (the
// Sign-up, ADR 0030), open while the Instance's switch says so (ADR 0237). It checks the form, and then, on an
// Instance that requires email verification, does the same work for every address so that
// nobody but its owner learns that an address is Taken (ADR 0031). A refused form is a
// *validation.FieldsError naming every field, the Sign-up items' answers included (ADR 0062).
//
// The order is the operation's contract:
//
//  0. a closed sign-up refuses first, ErrSignupClosed, before the form or the address is read, so
//     every address gets the same answer (ADR 0031, ADR 0237);
//     0b. with the bot check on, the token is verified next, before the form, the address, the mail
//     budget or any write (ErrFailed, ErrUnavailable, ADR 0237);
//  1. the form is checked before any work, so a refused one costs no hash, and then, in both
//     Modes and before the mail budget, the address (checkAddress, ADR 0117): a disposable
//     address and a domain without mail are refused as field errors on the email, whatever
//     account the address has;
//  2. with verification required, every address costs the same: a slot of its mail budget, a
//     password hash, a lookup, a write (the create, or the replace that a Verified User's row
//     ignores) and exactly one published event. A refusal stops before changing the User. Only
//     the event differs: the request of a verification link for a new or Unverified User (the
//     link is minted when it is mailed), the claim of the address for a Verified one, whose owner
//     is told without a token;
//  3. two Sign-ups of one new address may race on the unique email: the loser finds the
//     winner's User and goes on as a repeated Sign-up of it, so a race is no answer of its own;
//  4. a repeated Sign-up of an Unverified address replaces its password, which ends every
//     earlier link, and draws a new Sign-up browser;
//  5. with verification off there is no mail to tell the owner, so a Taken address is the
//     answer (the one exception, ADR 0031), and the User is Verified at once with its first
//     Workspace.
func (m *Registration) SignUp(ctx context.Context, in SignUpInput) (SignUpResult, error) {
	cfg := m.signUp
	// A Join link is an Owner's allowance that opens a closed sign-up (ADR 0317): it is read here
	// and again in the transaction that creates the User. A link that admits nobody is refused
	// whatever the switch says, before the form is read.
	var joinLinkID *int64
	if in.JoinLink != "" {
		link, err := cfg.JoinLinks.Standing(ctx, in.JoinLink)
		if err != nil {
			return SignUpResult{}, err
		}
		joinLinkID = &link.ID
	} else if err := m.requireOpenFirst(ctx); err != nil {
		return SignUpResult{}, err
	}
	if err := cfg.BotCheck.Check(ctx, botcheck.ActionSignUp, in.BotToken); err != nil {
		return SignUpResult{}, err
	}
	form, formErr := users.CheckForm(in.Name, in.Email, in.Password)
	consents, err := m.consents.Check(ctx, in.SignupItems, consentdecision.SignUpForm)
	if err := validation.Fields(formErr, err); err != nil {
		return SignUpResult{}, err
	}
	name, email := form.Name, form.Email
	if err := m.checkAddress(ctx, email); err != nil {
		return SignUpResult{}, err
	}
	if !cfg.RequireVerification {
		return m.signUpVerified(ctx, users.NewUser{Name: name, Email: email, SurveyDue: m.enrollment.surveyDue() && joinLinkID == nil, Consents: consents, JoinLinkID: joinLinkID}, in.Password)
	}

	schedule, err := cfg.Budget.TakeVerification(ctx, email.String())
	if err != nil {
		return SignUpResult{}, err
	}
	// Hashed whatever the address is, so the work does not say whether it is Taken; a
	// Verified User's hash is dropped unused.
	hash, err := m.passwords.Hash(in.Password)
	if err != nil {
		return SignUpResult{}, err
	}
	usr, err := m.signUpUser(ctx, users.NewUser{Name: name, Email: email, PasswordHash: hash, SurveyDue: m.enrollment.surveyDue() && joinLinkID == nil, Consents: consents, JoinLinkID: joinLinkID})
	if err != nil {
		return SignUpResult{}, err
	}

	// The link is bound to the stored password hash, so it works until a Sign-up replaces the
	// hash or the address is verified, and it trusts the Sign-up browser drawn here. A Verified
	// User draws the same browser, and the notice to its owner carries no token.
	browser, browserHash := newBrowser()
	var request events.DomainEvent = &identityevents.LinkRequested{
		Action: identityevents.NameUserVerificationRequested, UserID: usr.ID, Email: usr.Email.String(),
		BrowserHash: browserHash, SessionEpoch: usr.SessionEpoch, Deliver: true,
	}
	if usr.EmailVerifiedAt != nil {
		request = &identityevents.AddressClaimed{Email: usr.Email.String(), Deliver: true}
	}
	if !cfg.SystemSender && usr.EmailVerifiedAt == nil {
		// The operator's alert: links requested after a sender is configured go out.
		messaging.RecordVerificationSenderConfigurationFailure(ctx)
	}
	// Best-effort: a lost request is asked for again.
	if err := m.bus.Publish(ctx, request); err != nil {
		slog.WarnContext(ctx, "signup: request not published", "event", request.EventName(), "error", err)
	}
	return SignUpResult{Browser: browser, Verification: schedule}, nil
}

// requireOpenOrLink is requireOpen, which a Join link the Sign-up came from overrides (ADR 0317): the
// link was read before, and is read again in tx, so one that ended since is refused here with
// joinlinks.ErrJoinLinkNotFound, as it would be at the start of the Sign-up.
func (m *Registration) requireOpenOrLink(ctx context.Context, tx *ent.Client, n users.NewUser) error {
	if n.JoinLinkID == nil {
		return m.enrollment.requireOpen(ctx, tx)
	}
	unscoped, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	_, err = m.signUp.JoinLinks.StandingByID(ctx, unscoped, *n.JoinLinkID)
	return err
}

// requireOpenFirst is requireOpen as the first step of a Sign-up, in a transaction of its own: a
// read that decides nothing but the refusal, which the creating transaction confirms.
func (m *Registration) requireOpenFirst(ctx context.Context) error {
	return m.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		return m.enrollment.requireOpen(ctx, tx)
	})
}

// checkAddress is the address check of ADR 0117 for a password Sign-up: a disposable domain and a
// domain whose verdict is no mail are refused on the email. An unknown verdict (a DNS timeout) is
// accepted, and so is a role address. It is a step of its own, before the mail budget is taken;
// a Sign-in provider sign-up, whose address the provider proved, never calls it.
func (m *Registration) checkAddress(ctx context.Context, email emailaddress.Address) error {
	if slices.Contains(addresscheck.Flags(email.String()), addresscheck.Disposable) {
		return ErrEmailDisposable
	}
	domain := email.Domain()
	if addresscheck.Domains(ctx, m.signUp.Mail, []string{domain})[domain] == addresscheck.NoMail {
		return ErrEmailDomainNoMail
	}
	return nil
}

// lookupUser finds the User that holds an address, whatever its case; ok is false when none.
func (m *Registration) lookupUser(ctx context.Context, email emailaddress.Address) (*ent.User, bool, error) {
	usr, err := m.users.UserByEmail(ctx, email)
	if ent.IsNotFound(err) {
		return nil, false, nil
	}
	return usr, err == nil, err
}

// signUpUser is the User a Sign-up with verification required ends on: a new Unverified User, or
// the one that holds the address with the password replaced while it is Unverified. Every path
// writes once, so the work does not say which one it took.
func (m *Registration) signUpUser(ctx context.Context, n users.NewUser) (*ent.User, error) {
	email := n.Email
	usr, found, err := m.lookup(ctx, email)
	if err != nil {
		return nil, err
	}
	if !found {
		usr, err = m.createUnverified(ctx, n)
		if !errors.Is(err, users.ErrEmailTaken) {
			return usr, err
		}
		// Two Sign-ups of one new address raced: the loser finds the winner's User and goes on
		// as a repeated Sign-up, replacing the winner's password too (ADR 0030).
		usr, found, err = m.lookup(ctx, email)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, fmt.Errorf("signup: %q is taken but holds no User", email)
		}
	}
	return m.users.ReplaceUnverifiedPassword(ctx, users.ReplaceUnverifiedPasswordInput{UserID: usr.ID, PasswordHash: n.PasswordHash, Consents: n.Consents, JoinLinkID: n.JoinLinkID})
}

// createUnverified creates the Unverified User of a new address, asking the switch once more in
// the transaction that creates it (ADR 0237): a sign-up closed since the first question refuses it.
func (m *Registration) createUnverified(ctx context.Context, n users.NewUser) (*ent.User, error) {
	var created *ent.User
	err := m.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		if err := m.requireOpenOrLink(ctx, tx, n); err != nil {
			return err
		}
		var err error
		created, err = m.users.CreateUnverifiedIn(ctx, tx, n)
		return err
	})
	return created, err
}

// signUpVerified is a Sign-up on an Instance that does not require email verification: the
// User is Verified with its first Workspace at once, and the Sign-up completes as it does after
// a verification link (identityevents.UserSignedUp, which welcomes the User). No session starts; the
// User signs in next. An address that belongs to a User is users.ErrEmailTaken, and nothing is
// created: with no mail to tell the owner, the Taken address is the answer (ADR 0031's one
// exception).
func (m *Registration) signUpVerified(ctx context.Context, n users.NewUser, password string) (SignUpResult, error) {
	hash, err := m.passwords.Hash(password)
	if err != nil {
		return SignUpResult{}, err
	}
	n.PasswordHash = hash
	if _, err := m.SignUpVerified(ctx, n); err != nil {
		return SignUpResult{}, err
	}
	return SignUpResult{}, nil
}

// newBrowser draws the random value that marks one Sign-up browser and returns it with the
// hash that goes into the verification token.
func newBrowser() (value, hash string) {
	value = rand.Text()
	return value, users.BrowserHash(value)
}

// SignUpVerified is a Sign-up on an install that does not require email verification (ADR
// 0030): in one transaction it creates a User that is Verified at once with its password and the
// Consent records of its answers (ADR 0062), and the first Workspace (users.FirstWorkspaceName),
// exactly as VerifyEmail does. A taken address is users.ErrEmailTaken. SurveyDue marks the User as
// owing the Sign-up survey. A closed sign-up is ErrSignupClosed, nothing created. The Sign-up is complete, so it publishes identityevents.UserSignedUp, which
// welcomes the User (ADR 0105).
func (m *Registration) SignUpVerified(ctx context.Context, n users.NewUser) (*ent.User, error) {
	// Verification is off: the address is recorded as verified, never proven, so nothing joins.
	created, _, err := m.enrollment.verified(ctx, func(tx *ent.Client, pub events.Publisher) (*ent.User, *Joined, error) {
		// A Sign-up asks the switch in the transaction that creates the User (ADR 0237).
		if err := m.requireOpenOrLink(ctx, tx, n); err != nil {
			return nil, nil, err
		}
		usr, err := m.users.CreateVerifiedIn(ctx, tx, n)
		if err != nil {
			return nil, nil, err
		}
		// A Sign-up from a Join link joins its Workspace at once with verification off (ADR 0317).
		byLink, err := m.enrollment.applyPendingLink(ctx, tx, usr)
		if err != nil {
			return nil, nil, err
		}
		var joined *Joined
		if byLink != nil {
			joined = &Joined{Workspace: byLink, ByLink: true}
		}
		return usr, joined, pub.Publish(ctx, signUpCompleted(usr))
	})
	return created, err
}
