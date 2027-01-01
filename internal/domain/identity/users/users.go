// Package users owns the User (ADR 0102): its credentials, the proof of its address (the
// verification and the other mailed links), its Linked identities and the Pending sign-up of a
// Sign-in provider, the sign-in decision, its profile (the Two-factor grace is
// internal/domain/identity/secondfactors'), the refusals of its deletion and
// the removal of its row (User deletion itself is the use case internal/usecase/userdeletion), the
// acceptance of an Invitation, which makes or completes the User the Invitation names, and the
// domain-join step of a proven address (ADR 0051). It sits above workspaces, memberships and
// invitations in identity.
//
// The module takes the raw client: a User belongs to no Workspace, and the actors it serves (a
// sign-up, a link, a provider callback, an Invitation's token) have no Workspace known up front
// (ADR 0017). The steps that make a User Verified write more than the User on the same
// transaction, so they are the Sign-up's (internal/domain/identity/signup), which calls the
// ...In methods here for the User's part (ADR 0102).
package users

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/optional"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/samber/lo"
	"golang.org/x/text/language"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/emailchangerecovery"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/userbounds"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

// Issuer names the Instance to authenticator apps and Passkeys.
const Issuer = "sphericon"

// Module reads and writes Users over the raw client.
type Module struct {
	ent       *ent.Client
	bus       *events.Bus
	passwords *credentials.Hasher
	// consents answers a form's answers against the Sign-up items in effect (Check) and writes the
	// records of a User's answers in the transaction that writes the User (Write).
	consents *consentrecords.Module
	Joining  *Joining
	// now is the Instance clock an address is verified and proven by, and a Sign-up ages by.
	now func() time.Time
}

// New builds the User store over the raw client, the bus for its transactions and events,
// the password hasher, the Sign-up consent records and the Workspace joins an address can earn.
func New(client *ent.Client, bus *events.Bus, passwords *credentials.Hasher, consents *consentrecords.Module, joins *Joining, now func() time.Time) *Module {
	return &Module{ent: client, bus: bus, passwords: passwords, consents: consents, Joining: joins, now: now}
}

// ErrMalformedRegionalFormat refuses a Regional format that is not a well-formed BCP 47 tag.
var ErrMalformedRegionalFormat = validation.RefuseField(fieldname.RegionalFormat, "users: malformed regional format", i18n.ErrorsRegionalFormatMalformed)

// canonicalRegionalFormat is the Regional format tag in its canonical spelling (`de-de` is
// `de-DE`), or ErrMalformedRegionalFormat when it is not a well-formed BCP 47 tag. The tag is not
// checked against a list of regions: the app's own list is a convenience, not a rule. A tag
// longer than the contract's RegionalFormat is refused.
func canonicalRegionalFormat(typed string) (string, error) {
	tag := strings.TrimSpace(typed)
	if tag == "" {
		return "", ErrMalformedRegionalFormat
	}
	if err := validation.MaxLength(fieldname.RegionalFormat, tag, userbounds.RegionalFormatMaxLength); err != nil {
		return "", err
	}
	parsed, err := language.Parse(tag)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrMalformedRegionalFormat, err)
	}
	return parsed.String(), nil
}

// ErrEmailNotVerified refuses a User whose email is not proven yet (ADR 0030): creating a
// Workspace, so sign-up verification is not bypassed by creating Workspaces first.
var ErrEmailNotVerified = validation.Denied("users: the email is not verified", i18n.ErrorsEmailVerificationRequired).Coded(validation.CodeEmailVerificationRequired)

// Verified reports whether the address of u is proven, so u may sign in (ADR 0030). It is the
// login's gate.
func Verified(u *ent.User) bool { return u.EmailVerifiedAt != nil }

// VerifiedIn loads the User id in the caller's transaction, refused with ErrEmailNotVerified while
// it is Unverified: a Verified User's later Workspace is created on the transaction that loads it.
func (a *Module) VerifiedIn(ctx context.Context, tx *ent.Client, id int64) (*ent.User, error) {
	// Take the Owner Membership's User key lock before Workspace creation takes the feed lock.
	// User deletion locks the User before it moves the feed.
	u, err := memberships.NewUserHold().KeyShare(ctx, tx.User, id)
	if err != nil {
		return nil, err
	}
	if u.EmailVerifiedAt == nil {
		return nil, ErrEmailNotVerified
	}
	return u, nil
}

// HoldIn reads the User id on the transaction tx and holds their row against a User deletion until
// the transaction ends: a deletion under way is waited for, and one that comes later waits. A
// caller must hold the User before the Memberships, Owners and feed locks a deletion takes next.
func (a *Module) HoldIn(ctx context.Context, tx events.InTx, id int64) (*ent.User, error) {
	u, err := a.bus.UnscopedIn(tx)
	if err != nil {
		return nil, err
	}
	return memberships.NewUserHold().KeyShare(ctx, u.User, id)
}

// User loads a User by id.
func (a *Module) User(ctx context.Context, id int64) (*ent.User, error) {
	return a.ent.User.Get(ctx, id)
}

// EmailsOf is the login email of each of the Users ids name, by id; an id of no User (a deleted one)
// has none in the answer.
func (a *Module) EmailsOf(ctx context.Context, ids []int64) (map[int64]emailaddress.Address, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	found, err := a.ent.User.Query().Where(user.IDIn(ids...)).Select(user.FieldID, user.FieldEmail).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.SliceToMap(found, func(u *ent.User) (int64, emailaddress.Address) { return u.ID, u.Email }), nil
}

// UserByEmail loads the User that holds the login email (an ent NotFound error when none). What
// was typed is put in Email case by the caller (emailaddress.Parse), the case every stored email is
// in (ADR 0107): text that is no address holds no User, which is the caller's to tell.
func (a *Module) UserByEmail(ctx context.Context, email emailaddress.Address) (*ent.User, error) {
	return a.UserByEmailIn(ctx, a.ent, email)
}

// UserByEmailIn is UserByEmail in the caller's transaction: a Staff member addresses a User by
// email at the command line (the Second factor reset).
func (a *Module) UserByEmailIn(ctx context.Context, tx *ent.Client, email emailaddress.Address) (*ent.User, error) {
	return tx.User.Query().Where(user.Email(email)).Only(ctx)
}

// UserByTypedEmail is the User that holds the address as typed; nil when none does, as for text that
// is no address.
func (a *Module) UserByTypedEmail(ctx context.Context, typed string) (*ent.User, error) {
	address, err := emailaddress.Parse(typed)
	if err != nil {
		return nil, nil //nolint:nilerr // what is no address holds no User
	}
	u, err := a.UserByEmail(ctx, address)
	return u, ent.MaskNotFound(err)
}

// EmailTaken reports whether an account already uses the login email, whatever its case.
func (a *Module) EmailTaken(ctx context.Context, email emailaddress.Address) (bool, error) {
	return a.ent.User.Query().Where(user.Email(email)).Exist(ctx)
}

// Form is a person's name, address and password by the rules of a User's: the name trimmed, the
// address in its Email case, the password as typed.
type Form struct {
	Name, Password string
	Email          emailaddress.Address
}

// formLabels words the fields of a User's forms (sign-up, an Invitation's acceptance, the
// profile, a link that sets a password) for a person: a refusal of several names them so.
var formLabels = validation.Labels{
	fieldname.Name:        i18n.FieldsName,
	fieldname.Email:       i18n.FieldsEmail,
	fieldname.NewEmail:    i18n.FieldsNewEmail,
	fieldname.Password:    i18n.FieldsPassword,
	fieldname.NewPassword: i18n.FieldsNewPassword,
}

// CheckForm checks the name, the address and the password a person gives for a new User by the
// rules of a User's (validation.UserName, validation.AccountEmail, validation.Password), and
// returns them normalised, or a *validation.FieldsError naming every refused field. A Sign-up
// calls it before it hashes the password, so a refused form costs no hash; the writes check the
// name and the address again.
func CheckForm(name, email, password string) (Form, error) {
	name, nameErr := validation.UserName(name)
	address, emailErr := validation.AccountEmail(fieldname.Email, email)
	err := formLabels.Fields(nameErr, emailErr, validation.Password(fieldname.Password, password))
	return Form{Name: name, Email: address, Password: password}, err
}

// checked is n with its name and address checked by the rules of a User's and normalised.
func (n NewUser) checked() (NewUser, error) {
	var err error
	if n.Name, err = validation.UserName(n.Name); err != nil {
		return n, err
	}
	n.Email, err = validation.AccountEmail(fieldname.Email, n.Email.String())
	return n, err
}

// CreateUnverified creates the Unverified User of a Sign-up (ADR 0030): its name, email and
// password hash from the Sign-up form, no Membership, and in the same transaction the Consent
// records of its answers to the Sign-up items (ADR 0062). The password goes live only when the
// address is verified from the Sign-up browser, or replaced on the link. A taken address is
// ErrEmailTaken. SurveyDue marks the User as owing the Sign-up survey (the Instance asks it).
func (a *Module) CreateUnverified(ctx context.Context, n NewUser) (*ent.User, error) {
	var created *ent.User
	err := a.bus.WithinTx(ctx, func(tx *ent.Client) error {
		var err error
		created, err = a.CreateUnverifiedIn(ctx, tx, n)
		return err
	})
	return created, err
}

// CreateUnverifiedIn is CreateUnverified on the caller's transaction tx, so
// the Sign-up can read the sign-up switch in the transaction that creates the User (ADR 0237).
func (a *Module) CreateUnverifiedIn(ctx context.Context, tx *ent.Client, n NewUser) (*ent.User, error) {
	n, err := n.checked()
	if err != nil {
		return nil, err
	}
	var created *ent.User
	err = constraints.Write(ctx, tx, func() error {
		var err error
		created, err = tx.User.Create().SetName(n.Name).SetEmail(n.Email).SetPasswordHash(n.PasswordHash).
			SetNillablePendingJoinLinkID(n.JoinLinkID).
			SetNillableSignupSurveyDueAt(surveyDueAt(n.SurveyDue && n.JoinLinkID == nil, a.now())).Save(ctx)
		return err
	})
	if err != nil {
		return nil, err
	}
	if err := a.bus.PublishIn(ctx, tx, &identityevents.UserSignUpStarted{UserID: created.ID, OccurredAt: created.CreatedAt}); err != nil {
		return nil, err
	}
	return created, a.consents.Write(ctx, tx, created.ID, n.Consents)
}

// ReplaceUnverifiedPassword is a repeated Sign-up of an address (ADR 0030): it
// stores the new password hash while the User is Unverified, invalidating previous links,
// and advances the session epoch to invalidate queued verification requests. The pending Join link
// becomes the one of this Sign-up, none when it came from none, so a link an earlier Sign-up
// stored for the address does not outlive it. It writes the
// Consent records of the repeated Sign-up in the same transaction. It returns the User as
// it stands afterwards, leaving a Verified User untouched.
func (a *Module) ReplaceUnverifiedPassword(ctx context.Context, in ReplaceUnverifiedPasswordInput) (*ent.User, error) {
	var saved *ent.User
	err := a.bus.WithinTx(ctx, func(tx *ent.Client) error {
		var err error
		upd := tx.User.UpdateOneID(in.UserID).
			Where(user.EmailVerifiedAtIsNil()).
			SetPasswordHash(in.PasswordHash).
			AddSessionEpoch(1)
		if in.JoinLinkID != nil {
			// A repeated Sign-up from a Join link joins by it when the address is verified.
			upd = upd.SetPendingJoinLinkID(*in.JoinLinkID)
		} else {
			upd = upd.ClearPendingJoinLinkID()
		}
		saved, err = upd.Save(ctx)
		if ent.IsNotFound(err) {
			saved, err = tx.User.Get(ctx, in.UserID)
			return err
		}
		if err != nil {
			return err
		}
		return a.consents.Write(ctx, tx, in.UserID, in.Consents)
	})
	return saved, err
}

// ReplaceUnverifiedPasswordInput is a repeated Sign-up of the Unverified User UserID: the hash of
// the password it sets and the Consent records of its answers.
type ReplaceUnverifiedPasswordInput struct {
	UserID       int64
	PasswordHash string
	Consents     consentrecords.Consents
	// JoinLinkID is the Join link the repeated Sign-up came from, nil for none.
	JoinLinkID *int64
}

// CreateUserInput is a User the platform makes itself: its name, address and password hash.
type CreateUserInput struct {
	Name, Email, PasswordHash string
}

// CreateUser creates a User whose email is already proven, with a password hash: a
// User made by the platform itself rather than by a Sign-up. A taken address is ErrEmailTaken.
func (a *Module) CreateUser(ctx context.Context, in CreateUserInput) (*ent.User, error) {
	name, err := validation.UserName(in.Name)
	if err != nil {
		return nil, err
	}
	email, err := validation.AccountEmail(fieldname.Email, in.Email)
	if err != nil {
		return nil, err
	}
	var u *ent.User
	err = a.bus.WithinTx(ctx, func(tx *ent.Client) error {
		return constraints.Write(ctx, tx, func() error {
			var err error
			u, err = tx.User.Create().SetName(name).SetEmail(email).SetPasswordHash(in.PasswordHash).SetEmailVerifiedAt(a.now()).Save(ctx)
			return err
		})
	})
	return u, err
}

// MarkVerifiedInput is the completion of an Unverified User's row: the User, the password hash to
// set (nil keeps the stored one) or ClearPassword to leave none, the name (empty keeps it), the
// Join link the completing step states, and whether the step proved the address.
type MarkVerifiedInput struct {
	UserID       int64
	Name         string
	PasswordHash *string
	// ClearPassword removes the stored password hash.
	ClearPassword bool
	// JoinLinkID is the Join link the User joins by once verified, nil for none. It replaces the
	// stored one, which a Sign-up nobody had proven set.
	JoinLinkID *int64
	Proven     bool
	// Invited: an Invitation admits the User, whatever the sign-up switch says.
	Invited bool
}

// MarkVerifiedIn completes an Unverified User's row on the transaction tx, at the module's clock:
// it stamps the Verified email, bumps the session epoch (ending every earlier session), sets the
// password hash when in.PasswordHash is not nil (nil keeps the stored one) and the name when not
// empty. The write lands only on a still-Unverified User, so of two racing completions exactly one
// wins; the other gets ErrAlreadyVerified and changes nothing. in.Proven also stamps the address
// as proven: a verify link was followed, which only the address received; an Invitation link is no
// proof (ADR 0158).
//
// A proving step that states no Join link drops the stored one. When there was one, the Sign-up may
// have been let in by it alone, so the step is admitted as a new User without a link is (the switch
// or a Join domain, ADR 0317), else refused with a *SigninRefusedError of signinreason.SignupClosed.
func (a *Module) MarkVerifiedIn(ctx context.Context, tx *ent.Client, in MarkVerifiedInput) (*ent.User, error) {
	return a.markVerifiedIn(ctx, tx, in, a.now())
}

// admitsWithoutLinkIn refuses the completion of the Unverified User id that drops their pending
// Join link on an Instance that admits them no other way.
func (a *Module) admitsWithoutLinkIn(ctx context.Context, tx *ent.Client, id int64) error {
	held, err := a.LockIn(ctx, tx, id)
	if ent.IsNotFound(err) {
		return nil // the completion itself finds nobody Unverified
	}
	if err != nil || held.EmailVerifiedAt != nil || held.PendingJoinLinkID == nil {
		return err
	}
	open, joins, err := a.Joining.admitsNewUser(ctx, tx, ProviderLogin{Email: held.Email})
	if err != nil {
		return err
	}
	if !open && !joins {
		return &SigninRefusedError{Reason: signinreason.SignupClosed}
	}
	return nil
}

// markVerifiedIn is MarkVerifiedIn at `at`.
func (a *Module) markVerifiedIn(ctx context.Context, tx *ent.Client, in MarkVerifiedInput, at time.Time) (*ent.User, error) {
	id, name, passwordHash, proven := in.UserID, in.Name, in.PasswordHash, in.Proven
	if proven && in.JoinLinkID == nil && !in.Invited {
		if err := a.admitsWithoutLinkIn(ctx, tx, id); err != nil {
			return nil, err
		}
	}
	err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		upd := tx.User.Update().
			Where(user.ID(id), user.EmailVerifiedAtIsNil()).
			SetEmailVerifiedAt(at).
			AddSessionEpoch(1)
		if passwordHash != nil {
			upd = upd.SetPasswordHash(*passwordHash)
		}
		if in.ClearPassword {
			upd = upd.ClearPasswordHash()
		}
		if name != "" {
			upd = upd.SetName(name)
		}
		if in.JoinLinkID != nil {
			upd = upd.SetPendingJoinLinkID(*in.JoinLinkID)
		} else {
			upd = upd.ClearPendingJoinLinkID()
		}
		n, err := upd.Save(ctx)
		return n > 0, err
	})
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil, ErrAlreadyVerified
	}
	if err != nil {
		return nil, err
	}
	if proven {
		if _, err := proveEmailIn(ctx, tx, id, at); err != nil {
			return nil, err
		}
	}
	return tx.User.Get(ctx, id)
}

// proveEmailIn records, on the transaction tx, that the User's address is proven theirs (ADR 0048)
// at `at`, once: email_proven_at is a latch (ADR 0109), so an address proven before keeps its first
// moment. It reports whether this call stamped it, which is what makes the proof a domain-join step
// (ADR 0051).
func proveEmailIn(ctx context.Context, tx *ent.Client, id int64, at time.Time) (bool, error) {
	err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := tx.User.Update().Where(user.ID(id), user.EmailProvenAtIsNil()).SetEmailProvenAt(at).Save(ctx)
		return n > 0, err
	})
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return false, nil
	}
	return err == nil, err
}

// firstProofIn proves the address of a User whose account stands on tx at the module's clock
// (proveEmailIn) and reports whether this was its first proof, stamped from empty: the one
// domain-join step (ADR 0051), published as identityevents.UserAddressProven. The identities linked
// before a first proof are not the owner's for sure, so they go with it; the caller drops the
// rest of what was set up before it and joins the domain once its own write is saved (ADR 0170).
func (a *Module) firstProofIn(ctx context.Context, tx *ent.Client, id int64) (bool, error) {
	stamped, err := proveEmailIn(ctx, tx, id, a.now())
	if err != nil || !stamped {
		return false, err
	}
	if err := a.bus.PublishIn(ctx, tx, &identityevents.UserAddressProven{UserID: id}); err != nil {
		return false, err
	}
	return true, dropIdentitiesIn(ctx, tx, id)
}

// ErrAlreadyVerified means the User's email was already verified: a link that
// completes an Unverified User lost the race to another one.
var ErrAlreadyVerified = errors.New("users: the email is already verified")

// ErrEmailTaken is an address that belongs to a User already: users_email_key refuses a second.
var ErrEmailTaken = validation.ConflictField(fieldname.Email, "users: the address belongs to a user", i18n.ErrorsEmailExists)

// constraints are the unique constraints of the Users, their Linked identities and the pending
// sign-ups (ADR 0106).
var constraints = db.Declare(
	db.Refusal("users_email_key", ErrEmailTaken),
	db.Refusal("useridentity_provider_subject", ErrIdentityInUse),
	db.Fault("pendingsignup_provider_subject", "HoldPending writes with ON CONFLICT DO NOTHING on it, after it deletes the account's pending sign-up"),
)

// CreateVerifiedIn writes, in tx, the User of a Sign-up on an install that does not require
// email verification (ADR 0030): Verified at once, at the module's clock, with its password, and
// the Consent records of its answers (ADR 0062). SurveyDue marks the User as owing the Sign-up
// survey. The name and the address are checked by the rules of a User's; the caller is
// the Sign-up (internal/domain/identity/signup). A taken address is
// ErrEmailTaken.
func (a *Module) CreateVerifiedIn(ctx context.Context, tx *ent.Client, n NewUser) (*ent.User, error) {
	at := a.now()
	n, err := n.checked()
	if err != nil {
		return nil, err
	}
	var u *ent.User
	err = constraints.Write(ctx, tx, func() error {
		var err error
		u, err = tx.User.Create().
			SetName(n.Name).
			SetEmail(n.Email).
			SetPasswordHash(n.PasswordHash).
			SetEmailVerifiedAt(at).
			SetNillablePendingJoinLinkID(n.JoinLinkID).
			SetNillableSignupSurveyDueAt(surveyDueAt(n.SurveyDue && n.JoinLinkID == nil, at)).
			Save(ctx)
		return err
	})
	if err != nil {
		return nil, err
	}
	return u, a.consents.Write(ctx, tx, u.ID, n.Consents)
}

// profileWrite is what saveProfile writes: a nil Name, PasswordHash, Timezone or RegionalFormat
// leaves that field unchanged, ClearTimezone clears the User time zone and ClearRegionalFormat
// the Regional format.
type profileWrite struct {
	Name, PasswordHash, Timezone, RegionalFormat *string
	ClearTimezone, ClearRegionalFormat           bool
}

// saveProfile writes w, its name checked by the caller, to the User u and returns the stored User. A
// new password, whose current one the caller has just proven, is written only while that proof holds
// (withinStillProvenTx). It bumps the session epoch, ending every session issued before it (ADR
// 0020), and is recorded as an Audit entry in every Workspace the User belongs to, in the same
// transaction.
func (a *Profile) saveProfile(ctx context.Context, u *ent.User, w profileWrite) (*ent.User, error) {
	var saved *ent.User
	if w.PasswordHash == nil {
		err := a.users.bus.WithinTx(ctx, func(tx *ent.Client) error {
			var err error
			saved, err = a.users.updateProfileIn(ctx, tx, u.ID, w)
			return err
		})
		return saved, err
	}
	err := a.withinStillProvenTx(ctx, u, func(tx *ent.Client, held *ent.User) error {
		var err error
		saved, err = a.users.updateProfileIn(ctx, tx, held.ID, w)
		if err != nil {
			return err
		}
		return a.users.bus.PublishIn(ctx, tx, &identityevents.PasswordChanged{UserID: saved.ID, Email: saved.Email.String()})
	})
	return saved, err
}

// updateProfileIn is saveProfile's write on the transaction tx, the name already checked. A name
// other than the one held publishes identityevents.UserNameChanged.
func (a *Module) updateProfileIn(ctx context.Context, tx *ent.Client, id int64, w profileWrite) (*ent.User, error) {
	if err := a.publishRenameIn(ctx, tx, id, w.Name); err != nil {
		return nil, err
	}
	upd := tx.User.UpdateOneID(id)
	optional.Set(w.Name, upd.SetName)
	optional.Set(w.Timezone, upd.SetTimezone)
	optional.Set(w.RegionalFormat, upd.SetRegionalFormat)
	if w.ClearTimezone {
		upd = upd.ClearTimezone()
	}
	if w.ClearRegionalFormat {
		upd = upd.ClearRegionalFormat()
	}
	if w.PasswordHash != nil {
		// A new password ends every session issued before it (ADR 0020).
		upd = upd.SetPasswordHash(*w.PasswordHash).AddSessionEpoch(1)
	}
	saved, err := upd.Save(ctx)
	if err != nil || w.PasswordHash == nil {
		return saved, err
	}
	return saved, a.RecordUserAction(ctx, tx, UserAction{User: saved, Action: auditaction.UserPasswordChange, Diff: map[string]any{"password": "changed"}})
}

// publishRenameIn publishes identityevents.UserNameChanged on tx when name is not nil and not the
// one the User id holds, under the lock their update takes.
func (a *Module) publishRenameIn(ctx context.Context, tx *ent.Client, id int64, name *string) error {
	if name == nil {
		return nil
	}
	held, err := a.LockForChangeIn(ctx, tx, id)
	if err != nil || held.Name == *name {
		return err
	}
	return a.bus.PublishIn(ctx, tx, &identityevents.UserNameChanged{UserID: id})
}

// Reset is a Verified User's password set from a reset link: the User as it stands afterwards, and
// whether the link was the address's first proof (ADR 0170).
type Reset struct {
	User       *ent.User
	FirstProof bool
}

// ResetVerifiedPasswordIn sets a Verified User's password from a reset link (ADR 0030): a password
// change recorded like ChangeProfile, which ends every earlier session. The link was mailed to the
// login address, so following it proves the address. An Unverified User's reset completes the
// Sign-up instead (internal/domain/identity/signup).
// It runs on the transaction tx and publishes in it; FirstProof reports that the link was the
// address's first proof, so the caller drops what was set up before it (ADR 0170).
func (a *Module) ResetVerifiedPasswordIn(ctx context.Context, tx *ent.Client, link ResetLinkRead) (Reset, error) {
	held, err := a.LockIn(ctx, tx, link.UserID)
	if err != nil {
		return Reset{}, err
	}
	if resetBinding(held) != link.binding {
		return Reset{}, ErrResetLinkInvalid
	}
	// The mailed link proves the address.
	firstProof, err := a.firstProofIn(ctx, tx, held.ID)
	if err != nil {
		return Reset{}, err
	}
	saved, err := a.updateProfileIn(ctx, tx, held.ID, profileWrite{PasswordHash: &link.PasswordHash})
	if err != nil {
		return Reset{}, err
	}
	if firstProof {
		if _, err := a.Joining.ApplyDomainJoinIn(ctx, tx, saved); err != nil {
			return Reset{}, err
		}
	}
	return Reset{User: saved, FirstProof: firstProof}, nil
}

// EndSessions bumps the User's session epoch, ending every session issued before
// it on every device (ADR 0020, "sign out everywhere"), and records
// `user.sign_out_everywhere` in the same transaction.
func (a *Module) EndSessions(ctx context.Context, id int64) error {
	return a.bus.WithinTx(ctx, func(tx *ent.Client) error {
		u, err := tx.User.UpdateOneID(id).AddSessionEpoch(1).Save(ctx)
		if err != nil {
			return err
		}
		return a.RecordUserAction(ctx, tx, UserAction{User: u, Action: auditaction.UserSignOutEverywhere})
	})
}

// LockIn reads the User userID on the transaction tx and locks its row until the transaction
// ends, so a change of its session epoch or password waits for it. The lock is FOR UPDATE, the one a
// deletion of the User and a change of their email (a unique column) need: it also waits for a
// transaction that stored a row referring to the User or holds them (HoldIn). LockForChangeIn is
// enough for a change that is neither.
func (a *Module) LockIn(ctx context.Context, tx *ent.Client, userID int64) (*ent.User, error) {
	return tx.User.Query().Where(user.ID(userID)).ForUpdate().Only(ctx)
}

// LockForChangeIn is LockIn for a change that keeps the User: the lock is FOR NO KEY UPDATE, the one an
// update of the row takes. Every change of the session epoch or the password waits for it, and a
// transaction that only refers to the User or holds them against a deletion (HoldIn) does not.
func (a *Module) LockForChangeIn(ctx context.Context, tx *ent.Client, userID int64) (*ent.User, error) {
	return tx.User.Query().Where(user.ID(userID)).
		ForUpdate(func(o *entsql.LockOptions) { o.Strength = entsql.LockNoKeyUpdate }).Only(ctx)
}

// BumpSessionEpochIn ends the User's sessions on the transaction tx (a Passkey change).
func (a *Module) BumpSessionEpochIn(ctx context.Context, tx *ent.Client, userID int64) (*ent.User, error) {
	return tx.User.UpdateOneID(userID).AddSessionEpoch(1).Save(ctx)
}

// BumpSessionEpochFromIn ends the User's sessions on the transaction tx only while the User still
// has the session epoch and password of before, the snapshot a change of the User's Second factor
// checked (internal/domain/identity/secondfactors), and returns the User as it stands afterwards.
// It returns nil, and writes nothing, when either moved since.
func (a *Module) BumpSessionEpochFromIn(ctx context.Context, tx *ent.Client, before *ent.User) (*ent.User, error) {
	update := tx.User.UpdateOneID(before.ID).Where(user.SessionEpochEQ(before.SessionEpoch))
	// A passwordless User stores no password as NULL or an empty optional string.
	if before.PasswordHash == "" {
		update.Where(user.Or(user.PasswordHashIsNil(), user.PasswordHashEQ("")))
	} else {
		update.Where(user.PasswordHashEQ(before.PasswordHash))
	}
	saved, err := update.AddSessionEpoch(1).Save(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return saved, err
}

// LoginPassword is the method of a login by email and password in the `user.login` entry.
const LoginPassword = "password"

// LoginPasskey is the method of a login with a Passkey in the `user.login` entry (ADR 0052).
const LoginPasskey = "passkey"

// RecordLogin records a successful sign-in of the User as `user.login` in the log of
// every Workspace they belong to (ADR 0022: a login belongs to a User, not a
// Workspace, so there is no account-level log). The entry names the method: LoginPassword
// or the registry name of the Sign-in provider (ADR 0048). The person is proven when it is
// written, so an entry that fails is logged and never refuses the sign-in.
func (a *Module) RecordLogin(ctx context.Context, u *ent.User, method string) {
	err := a.bus.WithinTx(ctx, func(tx *ent.Client) error {
		return a.RecordUserAction(ctx, tx, UserAction{User: u, Action: auditaction.UserLogin, Diff: map[string]any{"method": method}})
	})
	if err != nil {
		slog.ErrorContext(ctx, "audit: login not recorded", "error", err)
	}
}

// UserAction is an Audit action a User takes on themself: the User, who is the actor and the
// target, the action and its diff.
type UserAction struct {
	User   *ent.User
	Action auditaction.Action
	Diff   map[string]any
}

// ActionOnUser is an Audit action an actor takes on a User: the actor (a staff member, an Owner
// or Admin, the system), the User who is the target, the action and its diff.
type ActionOnUser struct {
	Actor  events.Actor
	User   *ent.User
	Action auditaction.Action
	Diff   map[string]any
}

// RecordUserAction publishes, in the bus transaction tx is bound to, one Audit entry per Workspace
// the User holds a Membership in, and none anywhere else. The User is the actor and the target.
func (a *Module) RecordUserAction(ctx context.Context, tx *ent.Client, in UserAction) error {
	actor := events.SessionActor(in.User.ID, in.User.Name)
	return a.RecordActionOnUser(ctx, tx, ActionOnUser{Actor: actor, User: in.User, Action: in.Action, Diff: in.Diff})
}

// RecordActionOnUser publishes, in the bus transaction tx is bound to, in.Action by in.Actor on
// in.User into the log of every Workspace that User holds a Membership in, and none anywhere else:
// a change of the User reaches every Workspace of theirs, whoever made it (a staff member, an Owner
// or Admin resetting their Second factor, ADR 0177).
func (a *Module) RecordActionOnUser(ctx context.Context, tx *ent.Client, in ActionOnUser) error {
	u, err := a.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	var ids []int64
	if err := u.Membership.Query().Where(membership.UserID(in.User.ID)).Select(membership.FieldWorkspaceID).Scan(ctx, &ids); err != nil {
		return err
	}
	return recordActionOnUserIn(ctx, a.bus, tx, in, ids...)
}

// recordActionOnUserIn publishes in into the logs of the given Workspaces only, in the bus
// transaction tx is bound to.
func recordActionOnUserIn(ctx context.Context, bus *events.Bus, tx events.InTx, in ActionOnUser, workspaceIDs ...int64) error {
	id := strconv.FormatInt(in.User.ID, 10)
	for _, ws := range workspaceIDs {
		if err := bus.RecordAuditIn(ctx, tx, &events.AuditEntry{
			WorkspaceID: ws,
			Actor:       in.Actor,
			Action:      in.Action,
			TargetType:  user.Label,
			TargetID:    id,
			TargetName:  in.User.Name,
			Diff:        in.Diff,
		}); err != nil {
			return err
		}
	}
	return nil
}

// ChangeEmail swaps the login email for one proven by a confirmation link, so it is
// stored verified, and bumps the session epoch: every session issued before the
// change ends (ADR 0020). The new address is proven now, so it is a domain-join step
// (ADR 0051) in the same transaction. It returns the saved User; an address taken meanwhile is
// ErrEmailTaken.
func (a *Module) ChangeEmail(ctx context.Context, before *ent.User, typed string) (*ent.User, error) {
	newEmail, err := NewEmailFor(before, typed)
	if err != nil {
		return nil, err
	}
	id := before.ID
	var u *ent.User
	err = a.bus.WithinTx(ctx, func(tx *ent.Client) error {
		held, err := a.LockIn(ctx, tx, id)
		if err != nil {
			return err
		}
		if emailChangeBinding(held) != emailChangeBinding(before) {
			return ErrConfirmLinkInvalid
		}
		now := a.now()
		err = constraints.Write(ctx, tx, func() error {
			return tx.User.UpdateOneID(id).SetEmail(newEmail).AddSessionEpoch(1).Exec(ctx)
		})
		if err != nil {
			return err
		}
		// The confirmed change proves the new address. Both moments are latches (ADR 0109): a User
		// verified and proven before keeps the first moments, and the address stays verified and proven.
		if held.EmailVerifiedAt == nil {
			err = lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
				n, err := tx.User.Update().Where(user.ID(id), user.EmailVerifiedAtIsNil()).SetEmailVerifiedAt(now).Save(ctx)
				return n > 0, err
			})
			if err != nil && !errors.Is(err, lifecycle.ErrInvalidTransition) {
				return err
			}
		}
		if _, err := proveEmailIn(ctx, tx, id, now); err != nil {
			return err
		}
		if u, err = tx.User.Get(ctx, id); err != nil {
			return err
		}
		if _, err = a.Joining.ApplyDomainJoinIn(ctx, tx, u); err != nil {
			return err
		}
		change := &identityevents.EmailChanged{UserID: id, Email: held.Email.String(), NewEmail: u.Email.String()}
		if held.EmailProvenAt != nil {
			if _, err := tx.EmailChangeRecovery.Delete().Where(emailchangerecovery.UserID(id), emailchangerecovery.ExpiresAtLTE(now)).Exec(ctx); err != nil {
				return err
			}
			recovery, err := tx.EmailChangeRecovery.Create().SetUserID(id).Save(ctx)
			if err != nil {
				return err
			}
			change.RecoveryID = recovery.ID
		}
		return a.bus.PublishIn(ctx, tx, change)
	})
	if err != nil {
		return nil, err
	}
	return u, nil
}
