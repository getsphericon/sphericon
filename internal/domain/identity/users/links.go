package users

import (
	"context"
	"crypto/subtle"
	"errors"
	"strconv"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/emailchangerecovery"
	"github.com/getsphericon/sphericon/ent/useridentity"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/kernel/authtoken"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// How long each mailed link works.
const (
	resetLinkTTL       = time.Hour
	emailChangeLinkTTL = time.Hour
	deletionLinkTTL    = time.Hour
	notMeLinkTTL       = 14 * 24 * time.Hour
)

// VerificationLinkTTL is how long an email verification link works; the Sign-up browser's
// cookie lives as long, so the link opened in that browser keeps the password entered there.
const VerificationLinkTTL = 24 * time.Hour

// The refusals of a mailed link that does not stand (KindInvalidReference). A link whose binding
// lookup fails on storage is not one of them: that is the storage's error.
var (
	// ErrResetLinkInvalid is a password reset link that is forged, expired or spent.
	ErrResetLinkInvalid = validation.InvalidReference("users: reset link invalid or expired", i18n.ErrorsResetLinkInvalid)
	// ErrVerifyLinkInvalid is an email verification link that is forged, expired, or whose
	// password changed since.
	ErrVerifyLinkInvalid = validation.InvalidReference("users: verification link invalid or expired", i18n.ErrorsVerifyLinkInvalid)
	// ErrVerifyLinkUsed is an email verification link of a User that is gone or already
	// Verified.
	ErrVerifyLinkUsed = validation.InvalidReference("users: verification link already used", i18n.ErrorsVerifyLinkBad)
	// ErrVerifyLinkStale is an email verification link sent to an address the User no longer
	// has: an old link never verifies a changed address.
	ErrVerifyLinkStale = validation.InvalidReference("users: verification link of an earlier address", i18n.ErrorsVerifyLinkStale)
	// ErrConfirmLinkInvalid is an email change link that is forged, expired or spent, or whose
	// new address was Taken meanwhile: to the confirmer a Taken address reads as an invalid link
	// (ADR 0031). It is also a User deletion link that is expired, used or another User's.
	ErrConfirmLinkInvalid = validation.InvalidReference("users: confirmation link invalid or expired", i18n.ErrorsConfirmLinkInvalid)
	// ErrConfirmLinkBad is an email change link that names no new address.
	ErrConfirmLinkBad = validation.InvalidReference("users: confirmation link names no address", i18n.ErrorsConfirmLinkBad)
	// ErrNotMeLinkInvalid is a "this was not me" link that is forged or expired, or whose
	// Linked identity is already gone.
	ErrNotMeLinkInvalid = validation.InvalidReference("users: not-me link invalid or used", i18n.ErrorsNotMeLinkInvalid)
)

// ErrVerifyPasswordNeeded is a verification link opened outside the Sign-up browser without a
// password: that browser must set one, which replaces the stored one, and nothing
// changes until it does (the link stays valid, so a mail scanner consumes nothing).
var ErrVerifyPasswordNeeded = validation.Incomplete("users: a password is needed outside the sign-up browser", i18n.ErrorsVerifyPasswordNeeded)

// The claims a link carries beyond its User.
const (
	// claimEmail is the address a verification link was sent to.
	claimEmail = "email"
	// claimNewEmail is the address an email change link asks for.
	claimNewEmail = "new"
	// claimRecovery names the single-use record of a confirmed email change.
	claimRecovery = "recovery"
	// claimIdentity names the Linked identity a "this was not me" link undoes.
	claimIdentity = "identity"
)

// Links mints and reads the links the self-service account flows mail (password reset, email
// verification, email change, User deletion, "this was not me") and the reference of a pending
// sign-up. Each is an authtoken of its
// purpose, keyed to a value that changes once its action lands, so it works once with no
// store. A link that does not stand is refused with its flow's sentinel; deciding that is
// this type's, so no handler parses a token.
type Links struct {
	users  *Module
	tokens *authtoken.Signer
}

// NewLinks builds the links of a over the signer of the self-service tokens.
func NewLinks(a *Module, tokens *authtoken.Signer) *Links {
	return &Links{users: a, tokens: tokens}
}

// LinkUsed is err as the answer to a verification link: a User already Verified
// (ErrAlreadyVerified) is ErrVerifyLinkUsed, the link's own refusal; any other err is itself.
func LinkUsed(err error) error {
	if errors.Is(err, ErrAlreadyVerified) {
		return ErrVerifyLinkUsed
	}
	return err
}

// checkPassword checks a new password a link sets against the password rule.
func checkPassword(password string) error {
	return formLabels.Fields(validation.Password(fieldname.Password, password))
}

// hashPassword checks a new password against the password rule and hashes it.
func (l *Links) hashPassword(password string) (string, error) {
	if err := checkPassword(password); err != nil {
		return "", err
	}
	return l.users.passwords.Hash(password)
}

// lookupFailed reports whether a token parse failed because storage could not be read, as
// opposed to the token being unusable: a User that is gone makes the link stale (refused), a
// failing database is the storage's error.
func lookupFailed(err error) bool {
	lookup, ok := errors.AsType[*authtoken.BindingError](err)
	return ok && !ent.IsNotFound(lookup.Err)
}

// parse reads a link of purpose bound by binding, refused with invalid when it does not stand.
func (l *Links) parse(token string, purpose authtoken.Purpose, binding func(int64) (string, error), invalid error) (userID int64, extra map[string]string, err error) {
	userID, extra, err = l.tokens.Parse(token, purpose, binding)
	if lookupFailed(err) {
		return 0, nil, err
	}
	if err != nil {
		return 0, nil, invalid
	}
	return userID, extra, nil
}

// resetBinding ties a reset to the mailbox and the password it is replacing.
func resetBinding(u *ent.User) string { return u.Email.String() + " " + u.PasswordHash }

// PasswordResetLink mints the token of the password reset link mailed to u, bound to the
// current address and password hash: once either changes the link stops
// working. A nil u (an address that holds no User) gets a throwaway token over the same work.
func (l *Links) PasswordResetLink(u *ent.User) (string, error) {
	var uid int64
	var binding string
	if u != nil {
		uid, binding = u.ID, resetBinding(u)
	}
	return l.tokens.Mint(authtoken.PurposePasswordReset, uid, binding, resetLinkTTL, nil)
}

// ResetLinkRead is a read reset link: the User it names and the hash of the new password it sets.
type ResetLinkRead struct {
	binding      string
	UserID       int64
	PasswordHash string
	// Unverified reports that the User had no Verified email when the link was read: following
	// it completes their Sign-up.
	Unverified bool
	// SignUpBrowser is as on VerificationLinkRead.
	SignUpBrowser bool
}

// PasswordResetInput is a followed reset link: its token, the new password and the Sign-up
// browser cookie the request carries ("" for none).
type PasswordResetInput struct {
	Token    string
	Password string
	Browser  string
}

// PasswordReset reads a reset link and the new password it sets: the password rule first (a
// refused one costs no hash), then the link (ErrResetLinkInvalid). It returns the User the link
// names and the new password's hash, for the reset (internal/domain/identity/signup, which
// completes the Sign-up of an Unverified User).
func (l *Links) PasswordReset(ctx context.Context, in PasswordResetInput) (ResetLinkRead, error) {
	token, password := in.Token, in.Password
	if err := checkPassword(password); err != nil {
		return ResetLinkRead{}, err
	}
	var u *ent.User
	uid, _, err := l.parse(token, authtoken.PurposePasswordReset, func(id int64) (string, error) {
		var err error
		if u, err = l.users.User(ctx, id); err != nil {
			return "", err
		}
		return resetBinding(u), nil
	}, ErrResetLinkInvalid)
	if err != nil {
		return ResetLinkRead{}, err
	}
	own, err := l.signUpBrowser(u, in.Browser)
	if err != nil {
		return ResetLinkRead{}, err
	}
	hash, err := l.users.passwords.Hash(password)
	if err != nil {
		return ResetLinkRead{}, err
	}
	return ResetLinkRead{UserID: uid, PasswordHash: hash, binding: resetBinding(u), Unverified: u.EmailVerifiedAt == nil, SignUpBrowser: own}, nil
}

// VerificationLink mints the token of the email verification link mailed to u (ADR 0030),
// bound to the stored password and carrying the address it is sent to. A nil u (an address that
// holds no User) gets a throwaway token over the same work.
func (l *Links) VerificationLink(u *ent.User) (string, error) {
	var uid int64
	var binding, email string
	if u != nil {
		uid, binding, email = u.ID, u.PasswordHash, u.Email.String()
	}
	return l.tokens.Mint(authtoken.PurposeEmailVerify, uid, binding, VerificationLinkTTL,
		map[string]string{claimEmail: email})
}

// SignUpBrowser is the value a browser keeps once the password behind passwordHash was entered in
// it (the Sign-up browser, ADR 0358): Verification keeps that password when the link is opened
// there. It is derived from the hash, so it stands for this password only and ends when another one
// replaces it.
func (l *Links) SignUpBrowser(passwordHash string) (string, error) {
	return l.tokens.Proof(authtoken.PurposeSignUpBrowser, passwordHash)
}

// signUpBrowser reports whether the cookie value of a request is the one of the password stored for
// u. No cookie, or no stored password, is no Sign-up browser.
func (l *Links) signUpBrowser(u *ent.User, cookie string) (bool, error) {
	if cookie == "" || u.PasswordHash == "" {
		return false, nil
	}
	own, err := l.SignUpBrowser(u.PasswordHash)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare([]byte(own), []byte(cookie)) == 1, nil
}

// ErrVerifyLinkExpired is a signed email verification link past its lifetime (KindGone): its page
// says the link expired and offers a new one (ADR 0229). A forged link is ErrVerifyLinkInvalid.
var ErrVerifyLinkExpired = validation.Gone("users: verification link expired", i18n.ErrorsVerifyLinkExpired)

// VerificationNoticeInput identifies the original verification Notice and its credential.
type VerificationNoticeInput struct {
	Token   string
	UserID  int64
	Address string
}

// CheckVerificationNotice checks the original mailed credential without consuming the link.
func (l *Links) CheckVerificationNotice(ctx context.Context, in VerificationNoticeInput) error {
	u, err := l.users.User(ctx, in.UserID)
	if ent.IsNotFound(err) {
		return ErrVerifyLinkInvalid
	}
	if err != nil {
		return err
	}
	if u.Email.String() != in.Address {
		return ErrVerifyLinkStale
	}
	if u.EmailVerifiedAt != nil {
		return ErrVerifyLinkUsed
	}
	_, err = l.verificationHolder(in.Token, func(int64) (*ent.User, error) {
		return u, nil
	})
	return err
}

// VerificationInput is a followed verification link: its token, the Sign-up browser cookie the
// request carries ("" for none) and the password a request from another browser sends.
type VerificationInput struct {
	Token    string
	Browser  string
	Password string
}

// VerificationLinkRead is a read verification link: the User it names and the password hash that
// goes live, the stored one the browser stands for or the one of the password it sent.
type VerificationLinkRead struct {
	// binding is the stored password hash the link was checked against.
	binding      string
	UserID       int64
	PasswordHash string
	// SignUpBrowser reports that the link was followed in the Sign-up browser of the stored
	// password, so what was entered with that password at Sign-up is the follower's own.
	SignUpBrowser bool
}

// Verification reads a verification link (ADR 0030) for the completion of its Sign-up
// (internal/domain/identity/signup): the User it names and the password hash to set. in.Browser is
// the Sign-up browser cookie the request carries, "" for none: the browser the stored password was
// entered in keeps it (SignUpBrowser), and any other browser must send in.Password, which replaces
// it. The completion (Module.VerifyByLinkIn) lands only while the stored hash is still the one the
// link was checked against, so a Sign-up that replaces it meanwhile does not go live. The
// link is single use and scoped to the address it was sent to. Refusals: ErrVerifyLinkInvalid, ErrVerifyLinkExpired, ErrVerifyLinkUsed, ErrVerifyLinkStale,
// ErrVerifyPasswordNeeded, and a *validation.FieldsError for a password the rule refuses (the
// link stays valid for a better one).
func (l *Links) Verification(ctx context.Context, in VerificationInput) (VerificationLinkRead, error) {
	u, err := l.verificationHolder(in.Token, func(id int64) (*ent.User, error) {
		return l.users.User(ctx, id)
	})
	if err != nil {
		return VerificationLinkRead{}, err
	}
	own, err := l.signUpBrowser(u, in.Browser)
	if err != nil {
		return VerificationLinkRead{}, err
	}
	if own {
		return VerificationLinkRead{binding: u.PasswordHash, UserID: u.ID, PasswordHash: u.PasswordHash, SignUpBrowser: true}, nil
	}
	if in.Password == "" {
		return VerificationLinkRead{}, ErrVerifyPasswordNeeded
	}
	replacement, err := l.hashPassword(in.Password)
	if err != nil {
		return VerificationLinkRead{}, err
	}
	return VerificationLinkRead{binding: u.PasswordHash, UserID: u.ID, PasswordHash: replacement}, nil
}

// VerifyByLinkIn completes, on the transaction tx, the Sign-up a followed verification link names
// (MarkVerifiedIn). The User's row is locked and the link checked against it again: a password a
// Sign-up replaced since the link was read is ErrVerifyLinkInvalid. The pending Join link stays,
// as it is the one of the Sign-up whose password the link stands for.
func (a *Module) VerifyByLinkIn(ctx context.Context, tx *ent.Client, link VerificationLinkRead) (*ent.User, error) {
	held, err := a.LockIn(ctx, tx, link.UserID)
	if ent.IsNotFound(err) {
		return nil, ErrAlreadyVerified
	}
	if err != nil {
		return nil, err
	}
	if held.EmailVerifiedAt == nil && held.PasswordHash != link.binding {
		return nil, ErrVerifyLinkInvalid
	}
	return a.MarkVerifiedIn(ctx, tx, MarkVerifiedInput{
		UserID: link.UserID, PasswordHash: &link.PasswordHash, JoinLinkID: held.PendingJoinLinkID, Proven: true,
	})
}

// ResetByLinkIn completes, on the transaction tx, the Sign-up of an Unverified User a followed
// reset link names (MarkVerifiedIn). The User's row is locked and the link checked against it
// again, as VerifyByLinkIn does: a password a Sign-up replaced since the link was read is
// ErrResetLinkInvalid. The reset states no Join link, so the one an earlier Sign-up stored is
// dropped.
func (a *Module) ResetByLinkIn(ctx context.Context, tx *ent.Client, link ResetLinkRead) (*ent.User, error) {
	held, err := a.LockIn(ctx, tx, link.UserID)
	if ent.IsNotFound(err) {
		return nil, ErrAlreadyVerified
	}
	if err != nil {
		return nil, err
	}
	if held.EmailVerifiedAt == nil && resetBinding(held) != link.binding {
		return nil, ErrResetLinkInvalid
	}
	return a.MarkVerifiedIn(ctx, tx, MarkVerifiedInput{UserID: link.UserID, PasswordHash: &link.PasswordHash, Proven: true})
}

// verificationHolder validates the signed credential against the User and email it names, and
// returns that User.
func (l *Links) verificationHolder(token string, holder func(int64) (*ent.User, error)) (*ent.User, error) {
	var u *ent.User
	id, claims, err := l.tokens.Parse(token, authtoken.PurposeEmailVerify, func(id int64) (string, error) {
		var err error
		u, err = holder(id)
		if err != nil {
			return "", err
		}
		return u.PasswordHash, nil
	})
	switch {
	case lookupFailed(err):
		return nil, err
	case authtoken.Expired(err):
		return nil, ErrVerifyLinkExpired
	case err != nil, id != u.ID:
		return nil, ErrVerifyLinkInvalid
	case u.EmailVerifiedAt != nil:
		return nil, ErrVerifyLinkUsed
	case claims[claimEmail] != u.Email.String():
		return nil, ErrVerifyLinkStale
	}
	return u, nil
}

// emailChange is what an email change link asks: the User and the address to change to.
type emailChange struct {
	Before   *ent.User
	NewEmail string
}

// EmailChangeLink mints the token of the link mailed to newEmail to confirm u's change to it,
// bound to the current email so it works once (invalid once the email changed) and to the session
// epoch, so a password change or signing out everywhere kills a change asked for before it.
func (l *Links) EmailChangeLink(u *ent.User, newEmail string) (string, error) {
	return l.tokens.Mint(authtoken.PurposeEmailChange, u.ID, emailChangeBinding(u), emailChangeLinkTTL, map[string]string{claimNewEmail: newEmail})
}

// emailChangeBinding keys an email change link to the User's current email and session epoch.
func emailChangeBinding(u *ent.User) string {
	return u.Email.String() + " " + strconv.FormatInt(u.SessionEpoch, 10)
}

// emailChange reads an email change link: ErrConfirmLinkInvalid when it does not stand,
// ErrConfirmLinkBad when it names no address.
func (l *Links) emailChange(ctx context.Context, token string) (emailChange, error) {
	var before *ent.User
	_, extra, err := l.parse(token, authtoken.PurposeEmailChange, func(id int64) (string, error) {
		u, err := l.users.User(ctx, id)
		if err != nil {
			return "", err
		}
		before = u
		return emailChangeBinding(u), nil
	}, ErrConfirmLinkInvalid)
	if err != nil {
		return emailChange{}, err
	}
	// The claim is the module's own, minted with the address in Email case (NewEmailFor).
	newEmail := extra[claimNewEmail]
	if newEmail == "" {
		return emailChange{}, ErrConfirmLinkBad
	}
	return emailChange{Before: before, NewEmail: newEmail}, nil
}

// SessionHolder is the session the confirming request carried, as its signature reads it: the
// User it belongs to and the session epoch it was issued under. The zero SessionHolder is none.
type SessionHolder struct {
	UserID int64
	Epoch  int64
}

// EmailChangeConfirmed is what confirming an email change left: the User with the new address,
// and whether the confirming request's session was a current one of that User, which continues
// under a fresh session though the change ended every session (ADR 0020).
type EmailChangeConfirmed struct {
	User      *ent.User
	Continues bool
}

// ConfirmEmailChange applies the change the email change link token asks (Module.ChangeEmail):
// ErrConfirmLinkInvalid or ErrConfirmLinkBad when the link does not stand. The new address was
// proven by following the link, so it is Verified. An address Taken meanwhile (the unique index
// guards the race) is ErrConfirmLinkInvalid, never "in use" (ADR 0031). The link alone never
// signs anyone in: the change continues only holder, when it is a session of the link's User at
// the epoch it had before the change.
func (l *Links) ConfirmEmailChange(ctx context.Context, token string, holder SessionHolder) (EmailChangeConfirmed, error) {
	c, err := l.emailChange(ctx, token)
	if err != nil {
		return EmailChangeConfirmed{}, err
	}
	before := c.Before
	saved, err := l.users.ChangeEmail(ctx, before, c.NewEmail)
	if errors.Is(err, ErrEmailTaken) {
		return EmailChangeConfirmed{}, ErrConfirmLinkInvalid
	}
	if err != nil {
		return EmailChangeConfirmed{}, err
	}
	continues := holder.UserID == before.ID && sessions.Current(before, holder.Epoch)
	return EmailChangeConfirmed{User: saved, Continues: continues}, nil
}

// deletionBinding keys a deletion link to the User's session epoch, so signing out everywhere
// (or any other epoch bump) kills a link already mailed.
func deletionBinding(u *ent.User) string { return strconv.FormatInt(u.SessionEpoch, 10) }

// DeletionLink mints the token of the one-time link that confirms the deletion of u, a User
// with no password (ADR 0050); a User with a password confirms with it instead
// (ErrDeletionUsePassword). It is bound to the User and their session epoch, never to the
// address, and works once: the deletion removes the User it names.
func (l *Links) DeletionLink(u *ent.User) (string, error) {
	if err := ConfirmsDeletionByLink(u); err != nil {
		return "", err
	}
	return l.tokens.Mint(authtoken.PurposeUserDeletion, u.ID, deletionBinding(u), deletionLinkTTL, nil)
}

// ConfirmsDeletionByLink refuses with ErrDeletionUsePassword a User who has a password: only a
// User with none confirms their deletion with a mailed link (ADR 0050).
func ConfirmsDeletionByLink(u *ent.User) error {
	if u.PasswordHash != "" {
		return refuseDeletion(ErrDeletionUsePassword)
	}
	return nil
}

// CheckDeletionLink refuses with ErrConfirmLinkInvalid a token that is not a live deletion link
// issued to u: expired, used, or another User's (a new User on the same address).
func (l *Links) CheckDeletionLink(token string, u *ent.User) error {
	uid, _, err := l.tokens.Parse(token, authtoken.PurposeUserDeletion, func(id int64) (string, error) {
		if id != u.ID {
			return "", errors.New("deletion link of another user")
		}
		return deletionBinding(u), nil
	})
	if err != nil || uid != u.ID {
		return ErrConfirmLinkInvalid
	}
	return nil
}

// NotMeLink mints the token of the "this was not me" link of the notice mailed when a Sign-in
// provider was linked to u (ADR 0048, ADR 0176): it names the Linked identity to undo and has
// no binding, since once the identity is gone the link has nothing left to do.
func (l *Links) NotMeLink(u *ent.User, identityID int64) (string, error) {
	return l.tokens.Mint(authtoken.PurposeIdentityNotMe, u.ID, "", notMeLinkTTL,
		map[string]string{claimIdentity: strconv.FormatInt(identityID, 10)})
}

// UndoNotMe follows a "this was not me" link: it unlinks the identity the link names and ends
// every session of its User (Module.UndoLink). ErrNotMeLinkInvalid when the link does not
// stand or the identity is already gone.
func (l *Links) UndoNotMe(ctx context.Context, token string) error {
	uid, extra, err := l.tokens.Parse(token, authtoken.PurposeIdentityNotMe, func(int64) (string, error) { return "", nil })
	if err != nil {
		return ErrNotMeLinkInvalid
	}
	identityID, err := strconv.ParseInt(extra[claimIdentity], 10, 64)
	if err != nil {
		return ErrNotMeLinkInvalid
	}
	removed, err := l.users.UndoLink(ctx, uid, identityID)
	if err != nil {
		return err
	}
	if !removed {
		return ErrNotMeLinkInvalid
	}
	return nil
}

// PendingSignupReference mints the signed reference of a pending sign-up (ADR 0062), which the
// screen that asks the Sign-up items carries: valid as long as the pending sign-up is open, and
// keyed to its provider subject, so it names nothing once the row is gone.
func (l *Links) PendingSignupReference(p *ent.PendingSignup) (string, error) {
	return l.tokens.Mint(authtoken.PurposePendingSignup, p.ID, p.Subject, PendingSignupTTL, nil)
}

// PendingSignup is the pending sign-up a signed reference names while it is open, or
// ErrPendingSignupGone for a reference that is forged, expired or names nothing open; other
// errors are the store's.
func (l *Links) PendingSignup(ctx context.Context, reference string) (*ent.PendingSignup, error) {
	return l.pendingOf(ctx, reference, authtoken.PurposePendingSignup, func(p *ent.PendingSignup) string { return p.Subject })
}

// pendingOf is the open pending sign-up a signed token of purpose names, bound by binding.
func (l *Links) pendingOf(ctx context.Context, token string, purpose authtoken.Purpose, binding func(*ent.PendingSignup) string) (*ent.PendingSignup, error) {
	var pending *ent.PendingSignup
	_, _, err := l.tokens.Parse(token, purpose, func(id int64) (string, error) {
		p, err := l.users.pendingSignup(ctx, id, l.users.now())
		if err != nil {
			return "", err
		}
		pending = p
		return binding(p), nil
	})
	if bindingErr, ok := errors.AsType[*authtoken.BindingError](err); ok && !errors.Is(bindingErr, ErrPendingSignupGone) {
		return nil, bindingErr.Err
	}
	if err != nil {
		return nil, ErrPendingSignupGone
	}
	return pending, nil
}

// SigninConfirmationMail is the link to mail for the pending sign-up id and the address it goes
// to.
type SigninConfirmationMail struct {
	Token    string
	Email    emailaddress.Address
	Provider string
}

// signinConfirmationBinding ties a confirmation link to the sign-in it was mailed for.
func signinConfirmationBinding(p *ent.PendingSignup) string {
	return p.Subject + " " + p.Email.String()
}

// SigninConfirmationMail mints the link of the pending sign-up id, nil when it is gone. The link
// and the address both come from the row, so a link only ever reaches the mailbox it confirms.
func (l *Links) SigninConfirmationMail(ctx context.Context, id int64) (*SigninConfirmationMail, error) {
	p, err := l.users.pendingSignup(ctx, id, l.users.now())
	if errors.Is(err, ErrPendingSignupGone) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	token, err := l.tokens.Mint(authtoken.PurposeSigninConfirmation, p.ID, signinConfirmationBinding(p), SigninConfirmationTTL, nil)
	if err != nil {
		return nil, err
	}
	return &SigninConfirmationMail{Token: token, Email: p.Email, Provider: p.Provider}, nil
}

// SigninConfirmation is the pending sign-up a mailed confirmation link names while it is open, or
// ErrPendingSignupGone for a link that is forged, expired or spent. Reading it consumes nothing.
func (l *Links) SigninConfirmation(ctx context.Context, token string) (*ent.PendingSignup, error) {
	return l.pendingOf(ctx, token, authtoken.PurposeSigninConfirmation, signinConfirmationBinding)
}

// DeclinePendingSignup deletes the pending sign-up a signed reference names: the person declined
// the Sign-up items and nothing is created. A reference that names nothing open any more is
// declined already.
func (l *Links) DeclinePendingSignup(ctx context.Context, reference string) error {
	pending, err := l.PendingSignup(ctx, reference)
	if errors.Is(err, ErrPendingSignupGone) {
		return nil
	}
	if err != nil {
		return err
	}
	return l.users.declinePendingSignup(ctx, pending.ID)
}

// EmailRecoveryLink mints the former mailbox's link for a confirmed change.
func (l *Links) EmailRecoveryLink(ctx context.Context, change *identityevents.EmailChanged) (string, error) {
	// A later recovery may already have invalidated this queued Notice's link.
	n, err := l.users.ent.EmailChangeRecovery.Update().Where(emailchangerecovery.ID(change.RecoveryID), emailchangerecovery.UserID(change.UserID)).SetExpiresAt(l.users.now().Add(notMeLinkTTL)).Save(ctx)
	if err != nil || n == 0 {
		return "", err
	}
	return l.tokens.Mint(authtoken.PurposeUndoEmailChange, change.UserID, "", notMeLinkTTL, map[string]string{claimEmail: change.Email, claimRecovery: strconv.FormatInt(change.RecoveryID, 10)})
}

// EmailRecoveryRead is a read recovery link: the User whose change it undoes and the address the
// change moved them from.
type EmailRecoveryRead struct {
	UserID     int64
	recoveryID int64
	previous   emailaddress.Address
}

// EmailRecovery reads the former mailbox's recovery link, ErrConfirmLinkInvalid when it does not
// stand.
func (l *Links) EmailRecovery(token string) (EmailRecoveryRead, error) {
	uid, extra, err := l.tokens.Parse(token, authtoken.PurposeUndoEmailChange, func(int64) (string, error) { return "", nil })
	if err != nil {
		return EmailRecoveryRead{}, ErrConfirmLinkInvalid
	}
	recoveryID, err := strconv.ParseInt(extra[claimRecovery], 10, 64)
	if err != nil {
		return EmailRecoveryRead{}, ErrConfirmLinkInvalid
	}
	previous, err := emailaddress.Parse(extra[claimEmail])
	if err != nil {
		return EmailRecoveryRead{}, ErrConfirmLinkInvalid
	}
	return EmailRecoveryRead{UserID: uid, recoveryID: recoveryID, previous: previous}, nil
}

// UndoEmailChangeIn undoes, on the transaction tx, the change a recovery link names: it restores
// the former address, removes the password, ends every session and unlinks the Linked identities
// added since the change was confirmed. It spends the change's recovery and those issued after it;
// earlier mailboxes retain their own recovery even when a later mailbox has already used its link.
// It returns when the change was confirmed, so the caller drops the other ways in added since
// (internal/domain/identity/signup). A link already spent is ErrConfirmLinkInvalid, as is an
// address taken since.
func (l *Links) UndoEmailChangeIn(ctx context.Context, tx *ent.Client, read EmailRecoveryRead) (time.Time, error) {
	uid, recoveryID := read.UserID, read.recoveryID
	var none time.Time
	if _, err := l.users.LockIn(ctx, tx, uid); err != nil {
		return none, db.NotFoundAs(err, ErrConfirmLinkInvalid)
	}
	change, err := tx.EmailChangeRecovery.Query().
		Where(emailchangerecovery.UserID(uid), emailchangerecovery.ID(recoveryID)).Only(ctx)
	if err != nil {
		return none, db.NotFoundAs(err, ErrConfirmLinkInvalid)
	}
	if _, err := tx.EmailChangeRecovery.Delete().Where(emailchangerecovery.UserID(uid), emailchangerecovery.IDGTE(recoveryID)).Exec(ctx); err != nil {
		return none, err
	}
	err = constraints.Write(ctx, tx, func() error {
		return tx.User.UpdateOneID(uid).SetEmail(read.previous).ClearPasswordHash().AddSessionEpoch(1).Exec(ctx)
	})
	if errors.Is(err, ErrEmailTaken) {
		return none, ErrConfirmLinkInvalid
	}
	if err != nil {
		return none, err
	}
	if _, err = tx.UserIdentity.Delete().Where(useridentity.UserID(uid), useridentity.CreatedAtGTE(change.CreatedAt)).Exec(ctx); err != nil {
		return none, err
	}
	// The link was mailed to the address that comes back, so following it proves it.
	return change.CreatedAt, l.users.bus.PublishIn(ctx, tx, &identityevents.UserAddressProven{UserID: uid})
}
