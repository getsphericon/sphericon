package users

import (
	"context"
	"errors"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// ProfileChange is what a User asks to change on their own profile, as patch fields: an absent
// Name keeps the name; an absent Timezone keeps the User time zone (ADR 0068) and a null one
// clears it, likewise the RegionalFormat; an absent NewPassword keeps the password, and then
// CurrentPassword is not read. The email is the login identity and changes through its own
// confirmed link, not here.
type ProfileChange struct {
	Name            patch.Field[string]
	Timezone        patch.Field[string]
	RegionalFormat  patch.Field[string]
	NewPassword     patch.Field[string]
	CurrentPassword string
}

// Profile edits the User's profile and proves their identity for sensitive changes.
type Profile struct {
	users  *Module
	prover *login.Module[*ent.User]
}

// NewProfile builds the profile and identity proof operations over the Users' Login throttle.
func NewProfile(users *Module, prover *login.Module[*ent.User]) *Profile {
	return &Profile{users: users, prover: prover}
}

// provePassword proves that password is u's current one the way a login does (ADR 0025): the
// login module's one prove path (login.Module.ProvePassword), its throttle first, the decoy hash, a
// failure counted on the Login budget. It returns nil when the password is the account's and its
// refusal otherwise (a wrong password, or, while the throttle's delay runs, the delay even for a
// right password). The login module is built over the Login throttle, which this module does not
// hold, so the composition root hands it to New. Every step that asks for the current password
// takes it (ProveIdentity, ChangeProfile, Requests.EmailChange).
func (a *Profile) provePassword(ctx context.Context, u *ent.User, password string) error {
	return a.prover.ProvePassword(ctx, login.ProvePasswordInput{Address: u.Email.String(), PasswordHash: u.PasswordHash, Password: password})
}

// ErrIdentityProofRequired is a step that asks for the password, of a User who has none and
// whose session holds no fresh proof instead (ADR 0048): a Passkey check or a provider login.
var ErrIdentityProofRequired = validation.Denied("users: a fresh identity proof is required", i18n.ErrorsIdentityProofRequired)

// identityProofTTL is how long a Sign-in provider login (ADR 0048) or a Passkey check (ADR 0052)
// stands in for the password of a User who has none: the proof is the time carried by the
// session, so it needs no store and ends by itself.
const identityProofTTL = 5 * time.Minute

// IdentityProof is what a signed-in User offers for a step that asks for the password (ADR 0020,
// ADR 0048): the password typed, and when their session last held a Sign-in provider login and a
// Passkey check (zero for none), either of which stands in for it while recent enough.
type IdentityProof struct {
	Password        string
	ProviderLoginAt time.Time
	PasskeyCheckAt  time.Time
	// ProofAt is when the session last held a fresh proof by the password with a code or by a
	// mailed deletion link (ADR 0176): it counts for User deletion only (freshForDeletionAt).
	ProofAt time.Time
}

// recentAt is whether at is no later than now and at most identityProofTTL before it.
func recentAt(at, now time.Time) bool {
	if at.IsZero() {
		return false
	}
	age := now.Sub(at)
	return age >= 0 && age <= identityProofTTL
}

// FreshAt is whether the session holds, at now, a Sign-in provider login or a Passkey check of
// the last identityProofTTL. A time ahead of now is no proof.
func (p IdentityProof) FreshAt(now time.Time) bool {
	return recentAt(p.ProviderLoginAt, now) || recentAt(p.PasskeyCheckAt, now)
}

// freshForDeletionAt is whether the session holds, at now, the fresh proof User deletion asks
// (ADR 0176, ADR 0330): a Sign-in provider login, a Passkey check, or a proof by the password
// with a code or by the mailed deletion link, any of the last identityProofTTL.
func (p IdentityProof) freshForDeletionAt(now time.Time) bool {
	return p.FreshAt(now) || recentAt(p.ProofAt, now)
}

// RequireFreshForDeletion refuses with ErrIdentityProofRequired unless the session holds, at now,
// the fresh proof User deletion asks (freshForDeletionAt).
func (p IdentityProof) RequireFreshForDeletion(now time.Time) error {
	if !p.freshForDeletionAt(now) {
		return ErrIdentityProofRequired
	}
	return nil
}

// StandsInFor is whether the proof, at now, stands in for the password of u: u has none and the
// session's proof is fresh (FreshAt). A User with a password proves it by typing it.
func (p IdentityProof) StandsInFor(u *ent.User, now time.Time) bool {
	return u.PasswordHash == "" && p.FreshAt(now)
}

// StandingOf is whether u has a password and whether the proof, at now, stands in for one
// (StandsInFor): what a security screen reads to ask for the password or not.
func (p IdentityProof) StandingOf(u *ent.User, now time.Time) (passwordSet, proofFresh bool) {
	return u.PasswordHash != "", p.StandsInFor(u, now)
}

// ProveIdentity is the proof the steps that ask for the password need (ADR 0020, ADR 0048). A
// User with a password proves it the way a login does (provePassword, ADR 0025): while the account's
// Login throttle delay runs it fails even for the right password, a wrong password counts as a
// failure of the account, and a right one does not reset the counter (only a completed login
// does, else a session holder could clear a run of second-step guesses). A User with no password
// proves instead a Sign-in provider login or a Passkey check recent enough (IdentityProof.FreshAt
// on the module's clock), carried by the session; there is nothing to guess, so nothing is counted, and without
// one the step is refused with ErrIdentityProofRequired. A step proves before its transaction,
// so a refused proof is counted whatever the step would have decided.
func (a *Profile) ProveIdentity(ctx context.Context, u *ent.User, proof IdentityProof) error {
	if u.PasswordHash != "" {
		return a.provePassword(ctx, u, proof.Password)
	}
	if proof.FreshAt(a.users.now()) {
		return nil
	}
	return ErrIdentityProofRequired
}

// RequireStillProven refuses with ErrIdentityProofRequired a step the User u proved their identity for
// once held, the row as the step's transaction locked it, has moved off the session epoch or the
// password of u: a password change, a reset or a sign-out everywhere since ended the session the
// proof was given on.
func RequireStillProven(held, u *ent.User) error {
	if held.SessionEpoch != u.SessionEpoch || held.PasswordHash != u.PasswordHash {
		return ErrIdentityProofRequired
	}
	return nil
}

// CodeStep is a step that takes a Second factor code after the proof of identity: Check verifies the
// code and applies the step, and returns Wrong for a wrong code.
type CodeStep struct {
	Proof IdentityProof
	Wrong error
	Check func() error
}

// ProveWithCode is ProveIdentity for a step that then takes a Second factor code: a wrong one counts
// on the account's Login throttle as a wrong password does (ADR 0025). The throttle is consulted
// first, also for a User with no password, so a code cannot be guessed past its budget.
func (a *Profile) ProveWithCode(ctx context.Context, u *ent.User, in CodeStep) error {
	if err := a.prover.CheckThrottle(ctx, u.Email.String()); err != nil {
		return err
	}
	if err := a.ProveIdentity(ctx, u, in.Proof); err != nil {
		return err
	}
	err := in.Check()
	if errors.Is(err, in.Wrong) {
		if cerr := a.prover.CountFailure(ctx, u.Email.String()); cerr != nil {
			return cerr
		}
	}
	return err
}

// UnlinkInput is the Linked identity to remove and the proof of identity the removal takes.
type UnlinkInput struct {
	ID    int64
	Proof IdentityProof
}

// UnlinkIdentity removes one of the Linked identities of the User u once they prove their identity
// with in.Proof (ProveIdentity), and bumps the session epoch (Module.unlinkIdentity). The proof must
// still hold where the identity is removed (RequireStillProven).
func (a *Profile) UnlinkIdentity(ctx context.Context, u *ent.User, in UnlinkInput) (*ent.User, error) {
	if err := a.ProveIdentity(ctx, u, in.Proof); err != nil {
		return nil, err
	}
	return a.users.unlinkIdentity(ctx, u, in.ID)
}

// ErrNewEmailSame refuses an email change to the address the User already has.
var ErrNewEmailSame = validation.RefuseField(fieldname.NewEmail, "users: the new email is the current one", i18n.ErrorsNewEmailMustDiffer)

// NewEmailFor is the address the User u asks to change their login email to, typed as it was: in
// its Email case, refused as a *validation.FieldsError when it is no address
// (validation.AccountEmail), and ErrNewEmailSame when it is the User's own.
func NewEmailFor(u *ent.User, typed string) (emailaddress.Address, error) {
	email, err := validation.AccountEmail(fieldname.NewEmail, typed)
	if err != nil {
		return "", formLabels.Fields(err)
	}
	if email == u.Email {
		return "", ErrNewEmailSame
	}
	return email, nil
}

// ProfileChanged is what a profile change left.
type ProfileChanged struct {
	User *ent.User
	// PasswordChanged reports that the change ended every session of the User (ADR 0020): the
	// acting session continues only under a fresh one, stamped with the new epoch.
	PasswordChanged bool
}

// ChangeProfile changes the name, the time zone, the Regional format and/or the password of the User
// u. A blank name is refused, and so is a time zone the zone database does not know
// (ErrUnknownZone) and a Regional format that is no well-formed tag (ErrMalformedRegionalFormat); a new
// password is checked against the password rule before the current one is proven, so a
// refused one costs no hash, and it needs the current password, proven the way a login does. A
// refused field is a *validation.FieldsError, and the proof's refusal (a wrong current password,
// a running throttle delay) comes back as it is. Nothing is written unless every rule holds; a
// change that asks for nothing writes nothing and returns u.
func (a *Profile) ChangeProfile(ctx context.Context, u *ent.User, c ProfileChange) (ProfileChanged, error) {
	timezone, hasTimezone := c.Timezone.Get()
	regionalFormat, hasRegionalFormat := c.RegionalFormat.Get()
	newPassword, hasNewPassword := c.NewPassword.Get()
	w := profileWrite{
		ClearTimezone:       c.Timezone.IsClear(),
		ClearRegionalFormat: c.RegionalFormat.IsClear(),
	}
	if name, ok := c.Name.Get(); ok {
		name, err := validation.UserName(name)
		if err != nil {
			return ProfileChanged{}, formLabels.Fields(err)
		}
		w.Name = &name
	}
	if hasTimezone {
		if err := workspaces.CheckZone(timezone); err != nil {
			return ProfileChanged{}, err
		}
		w.Timezone = &timezone
	}
	if hasRegionalFormat {
		tag, err := canonicalRegionalFormat(regionalFormat)
		if err != nil {
			return ProfileChanged{}, err
		}
		w.RegionalFormat = &tag
	}
	if hasNewPassword {
		if err := formLabels.Fields(validation.Password(fieldname.NewPassword, newPassword)); err != nil {
			return ProfileChanged{}, err
		}
		if err := a.provePassword(ctx, u, c.CurrentPassword); err != nil {
			return ProfileChanged{}, err
		}
		h, err := a.users.passwords.Hash(newPassword)
		if err != nil {
			return ProfileChanged{}, err
		}
		w.PasswordHash = &h
	}
	if w == (profileWrite{}) {
		return ProfileChanged{User: u}, nil
	}
	saved, err := a.users.updateProfile(ctx, u, w)
	if err != nil {
		return ProfileChanged{}, err
	}
	return ProfileChanged{User: saved, PasswordChanged: w.PasswordHash != nil}, nil
}
