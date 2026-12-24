// Package secondfactors owns a User's TOTP Second factor and its Recovery codes (GLOSSARY, ADR
// 0020, ADR 0110): the factor's row (its secret, its confirmation, the last accepted step) and
// the codes, and the Second factor check that comes before every change of them: enrolling,
// confirming, verifying a code, regenerating the codes and disabling, and the Second factor reset
// (Reset, ResetByStaff). It reads the factor for everyone who needs it (the login, the sign-in,
// the notices, the re-encryption), and owns the Second factor deadline of a Workspace that
// requires one: the grace, its reminders and its part of the admission of a request
// (CheckRequirement).
//
// A User enrolls in two phases: a pending secret is created, then confirmed with a valid code
// before it counts. The secret is sealed with the instance cipher; a TOTP code is single-use (the
// last accepted time step is stored) and checked against an injected clock. Recovery codes are
// stored hashed, each single-use, and shown once. Confirming, regenerating, disabling and
// resetting bump the User's session epoch inside the change's transaction, so the module sits
// above internal/domain/identity/users: it reads the User's session epoch and password hash and
// bumps the epoch through it. A Second factor reset also removes the User's Passkeys
// (passkeys.Module.RemoveAllIn): internal/domain/identity/passkeys sits beside this module in identity,
// so the reset is this module's operation (ADR 0112), checked here and written by its lifecycle
// like every other change of the factor.
//
// The Second factor belongs to the User, not a Workspace, so there is no *ent.Scoped to take:
// the module holds the raw *ent.Client (the User is reached by id), one of the closed list of
// docs/architecture/workspace-scoping.md (Workspace scoping).
package secondfactors

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/secondfactor"
	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/domain/identity/passkeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/totp"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

var (
	// ErrInvalidCode: the code is not a current, unused TOTP code nor an unused
	// Recovery code of the User. It refuses the `code` field of the User's own steps
	// (confirming an enrollment, disabling, a blank code of User deletion); the login adapter answers it as the login
	// module's ErrInvalidCode.
	ErrInvalidCode = validation.RefuseField(fieldname.Code, "secondfactor: invalid code", i18n.ErrorsSecondFactorCodeInvalid)
	// ErrNotActive: the User has no confirmed Second factor, so their own step that needs one
	// (regenerating the Recovery codes, disabling) has nothing to act on.
	ErrNotActive = validation.Conflict("secondfactor: no active second factor", i18n.ErrorsSecondFactorNotActive)
	// ErrDeletionCodeInvalid: the code that proves the User for their own deletion is wrong. Like a
	// wrong password it fails the proof of who asks (403), and the caller counts it on the
	// Login throttle (ADR 0025).
	ErrDeletionCodeInvalid = validation.Denied("secondfactor: invalid deletion code", i18n.ErrorsSecondFactorCodeInvalid)
	// ErrAlreadyActive: enrollment is refused while a Second factor is active.
	ErrAlreadyActive = validation.Conflict("secondfactor: second factor already active", i18n.ErrorsSecondFactorAlreadyActive)
	// ErrNoPending: there is no pending enrollment to confirm.
	ErrNoPending = validation.Conflict("secondfactor: no pending enrollment", i18n.ErrorsSecondFactorNoPending)
	// ErrEnrollmentChanged: the enrollment a confirmation names is no longer the pending one (it
	// was started again meanwhile), so its code is for a secret the User no longer enrolls.
	ErrEnrollmentChanged = validation.Conflict("secondfactor: the enrollment changed", i18n.ErrorsSecondFactorEnrollmentChanged)
	// ErrBindingMoved: the challenge binding a second step was started under has
	// moved (another second step, an epoch bump or a password change got there
	// first), so the challenge is spent.
	ErrBindingMoved = validation.Unauthorized("secondfactor: challenge binding moved", i18n.ErrorsLoginChallengeInvalid)
)

// Method is how a code was verified.
type Method string

const (
	MethodTOTP         Method = "totp"
	MethodRecoveryCode Method = "recovery_code"
)

// Module enrolls, verifies and removes Second factors, and reads them.
type Module struct {
	ent      *ent.Client
	bus      *events.Bus
	cipher   *secrets.Cipher
	users    *users.Module
	passkeys *passkeys.Module
	now      func() time.Time
}

// New builds the module. u is the Users module: it locks the User's row and moves its session epoch in a change, and records the change's Audit
// entries in its transaction; keys are the Passkeys a Second factor reset removes; now is the Instance clock TOTP codes and the Two-factor grace are checked against.
func New(client *ent.Client, bus *events.Bus, cipher *secrets.Cipher, u *users.Module, keys *passkeys.Module, now func() time.Time) *Module {
	return &Module{ent: client, bus: bus, cipher: cipher, users: u, passkeys: keys, now: now}
}

// factorOf reads the User's factor row on client, nil when the User never enrolled.
func factorOf(ctx context.Context, client *ent.Client, userID int64) (*ent.SecondFactor, error) {
	f, err := client.SecondFactor.Query().Where(secondfactor.UserID(userID)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return f, err
}

// snapshotIn reads what a change checks on the transaction tx: the User and its factor row.
func snapshotIn(ctx context.Context, tx *ent.Client, userID int64) (snapshot, error) {
	u, err := tx.User.Get(ctx, userID)
	if err != nil {
		return snapshot{}, err
	}
	f, err := factorOf(ctx, tx, userID)
	return snapshot{User: u, Factor: f}, err
}

// provenBy refuses a change the User u asked for whose stored row, as before read it, has moved off
// the session epoch or password of u, the ones the session and the proof of identity were checked
// against (ADR 0020): users.ErrIdentityProofRequired. A change that writes the User row (move) then
// takes it only as before read it.
func provenBy(before snapshot, u *ent.User) error {
	if before.User.SessionEpoch != u.SessionEpoch || before.User.PasswordHash != u.PasswordHash {
		return users.ErrIdentityProofRequired
	}
	return nil
}

// lockedIn locks the User row, then reads its factor (the lock order every change keeps).
func (m *Module) lockedIn(ctx context.Context, tx *ent.Client, userID int64) (snapshot, error) {
	u, err := m.users.LockIn(ctx, tx, userID)
	if err != nil {
		return snapshot{}, err
	}
	f, err := factorOf(ctx, tx, userID)
	return snapshot{User: u, Factor: f}, err
}

// Active reports whether the User has a confirmed Second factor. A pending enrollment is not one.
func (m *Module) Active(ctx context.Context, userID int64) (bool, error) {
	f, err := factorOf(ctx, m.ent, userID)
	return active(f), err
}

// CodesIssued is a change that issued a fresh set of Recovery codes: the stored User, whose
// session the caller reissues (the epoch moved), and the codes, shown once.
type CodesIssued struct {
	User          *ent.User
	RecoveryCodes []string
}

// Status is what the User may know about their Second factor.
type Status struct {
	Enabled                bool
	Pending                bool
	RecoveryCodesRemaining int
}

// Status reads the User's Second factor state.
func (m *Module) Status(ctx context.Context, userID int64) (Status, error) {
	f, err := factorOf(ctx, m.ent, userID)
	if err != nil {
		return Status{}, err
	}
	if !active(f) {
		return Status{Pending: stateOf(f) == factorPending}, nil
	}
	n, err := unusedCodes(ctx, m.ent, userID)
	if err != nil {
		return Status{}, err
	}
	return Status{Enabled: true, RecoveryCodesRemaining: n}, nil
}

// Enrollment is a pending secret, shown so the User can add it to an app.
type Enrollment struct {
	ID     int64  // identity of the pending enrollment
	Secret string // base32 key
	URI    string // otpauth:// URI
}

// SelfService enrolls, updates, and disables the Second factor of a User who proves their identity.
type SelfService struct {
	factors *Module
	profile *users.Profile
}

// NewSelfService builds the User's enrollment and recovery code operations.
func NewSelfService(factors *Module, profile *users.Profile) *SelfService {
	return &SelfService{factors: factors, profile: profile}
}

// StartEnrollment creates a pending secret for the User u once they prove their identity
// (users.Profile.ProveIdentity: a hijacked session alone cannot enroll a factor of its own),
// replacing an earlier pending one. ErrAlreadyActive when a Second factor is active: replacing it
// takes disabling it first (password and a current code).
func (m *SelfService) StartEnrollment(ctx context.Context, u *ent.User, proof users.IdentityProof) (*Enrollment, error) {
	if err := m.profile.ProveIdentity(ctx, u, proof); err != nil {
		return nil, err
	}
	var enrollment *Enrollment
	err := m.factors.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		before, err := snapshotIn(ctx, tx, u.ID)
		if err != nil {
			return err
		}
		if err := provenBy(before, u); err != nil {
			return err
		}
		key, err := totp.New(users.Issuer, before.User.Email.String())
		if err != nil {
			return err
		}
		sealed, err := m.factors.cipher.Encrypt([]byte(key.Secret))
		if err != nil {
			return err
		}
		moved, err := m.factors.move(ctx, tx, before, change{trigger: factorStart, sealedSecret: sealed})
		if err != nil {
			return err
		}
		enrollment = &Enrollment{ID: moved.Factor.Generation, Secret: key.Secret, URI: key.URI}
		return nil
	})
	return enrollment, err
}

// ConfirmInput binds the code to the enrollment whose secret the caller received, with the proof
// of identity the confirmation takes.
type ConfirmInput struct {
	EnrollmentID int64
	Code         string
	Proof        users.IdentityProof
}

// ConfirmEnrollment activates the pending secret of the User u, once they prove their identity
// with in.Proof (users.Profile.ProveIdentity), when in.Code is a current code for it. It issues the Recovery codes (returned once), bumps the session epoch and
// records `user.second_factor_enroll`, all in one transaction, and returns the
// stored User for reissuing the acting session with the codes. ErrNoPending without a pending
// enrollment, ErrAlreadyActive with an active factor, ErrEnrollmentChanged when in.EnrollmentID is
// not the pending one, ErrInvalidCode on a wrong code.
func (m *SelfService) ConfirmEnrollment(ctx context.Context, u *ent.User, in ConfirmInput) (*CodesIssued, error) {
	if err := m.profile.ProveIdentity(ctx, u, in.Proof); err != nil {
		return nil, err
	}
	var issued *CodesIssued
	err := m.factors.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		before, err := snapshotIn(ctx, tx, u.ID)
		if err != nil {
			return err
		}
		if err := provenBy(before, u); err != nil {
			return err
		}
		c := change{trigger: factorConfirm, stale: before.Factor != nil && before.Factor.Generation != in.EnrollmentID, at: m.factors.now()}
		if err := decide(ctx, before.Factor, c); err != nil {
			return err
		}
		c.step, err = m.factors.totpStep(before.Factor, in.Code)
		if err != nil {
			return err
		}
		issued, err = m.factors.issueCodes(ctx, tx, before, c, events.ActionUserSecondFactorEnroll)
		return err
	})
	return issued, err
}

// CodeInput is a code of the active Second factor (a current TOTP code or an unused Recovery code)
// that confirms a change of it, with the proof of identity the change takes.
type CodeInput struct {
	Code  string
	Proof users.IdentityProof
}

// RegenerateRecoveryCodes replaces the Recovery codes of the User u, once they prove their identity
// and the code (confirmed), with a fresh set (returned once; the previous set stops working), bumps the session epoch and
// records `user.recovery_codes_regenerate`. ErrNotActive without a Second factor,
// ErrInvalidCode on a wrong code.
func (m *SelfService) RegenerateRecoveryCodes(ctx context.Context, u *ent.User, in CodeInput) (*CodesIssued, error) {
	var issued *CodesIssued
	err := m.confirmed(ctx, u, in, factorRegenerate, func(tx *ent.Client, verified snapshot) error {
		var err error
		issued, err = m.factors.issueCodes(ctx, tx, verified, change{trigger: factorRegenerate}, events.ActionUserRecoveryCodesRegenerate)
		return err
	})
	return issued, err
}

// confirmed runs the change t of the User's active Second factor in one transaction, once they
// prove their identity with in.Proof and in.Code verifies, a wrong one counted on the Login throttle
// (users.Profile.ProveWithCode). apply gets the User and the factor as the spent code left them.
func (m *SelfService) confirmed(ctx context.Context, u *ent.User, in CodeInput, t trigger, apply func(tx *ent.Client, verified snapshot) error) error {
	return m.profile.ProveWithCode(ctx, u, users.CodeStep{Proof: in.Proof, Wrong: ErrInvalidCode, Check: func() error {
		return m.factors.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
			before, err := m.factors.lockedIn(ctx, tx, u.ID)
			if err != nil {
				return err
			}
			if err := provenBy(before, u); err != nil {
				return err
			}
			if err := decide(ctx, before.Factor, change{trigger: t}); err != nil {
				return err
			}
			_, verified, err := m.factors.verify(ctx, tx, before, in.Code)
			if err != nil {
				return err
			}
			return apply(tx, verified)
		})
	}})
}

// issueCodes applies the change c, replaces the User's Recovery codes with a fresh set and records
// action, all on tx.
func (m *Module) issueCodes(ctx context.Context, tx *ent.Client, before snapshot, c change, action string) (*CodesIssued, error) {
	moved, err := m.move(ctx, tx, before, c)
	if err != nil {
		return nil, err
	}
	codes, err := replaceCodesIn(ctx, tx, before.User.ID)
	if err != nil {
		return nil, err
	}
	issued := &CodesIssued{User: moved.User, RecoveryCodes: codes}
	return issued, m.users.RecordUserAction(ctx, tx, users.UserAction{User: moved.User, Action: action})
}

// Disable removes the Second factor of the User u, once they prove their identity and the code
// (confirmed). It clears the factor
// and its Recovery codes, bumps the session epoch and records
// `user.second_factor_disable`. ErrNotActive without a Second factor,
// ErrInvalidCode on a wrong code.
func (m *SelfService) Disable(ctx context.Context, u *ent.User, in CodeInput) (*ent.User, error) {
	var saved *ent.User
	err := m.confirmed(ctx, u, in, factorDisable, func(tx *ent.Client, verified snapshot) error {
		removed, err := m.factors.remove(ctx, tx, verified, change{trigger: factorDisable})
		if err != nil {
			return err
		}
		saved = removed.User
		return m.factors.users.RecordUserAction(ctx, tx, users.UserAction{User: saved, Action: events.ActionUserSecondFactorDisable})
	})
	return saved, err
}

// Verify checks a second-step code for the User at the module's clock: a current
// TOTP code (each time step works once) or an unused Recovery code (spent here,
// and recorded as `user.recovery_code_use`). It returns which one matched.
//
// pending is the sign-in waiting for its second step: its User and the ChallengeBinding the
// step's challenge was minted under. The binding is
// re-checked inside the transaction with the User row locked, so of two second
// steps racing on one challenge (say one with a TOTP code, one with a Recovery
// code) the later sees the binding the earlier moved and fails: a challenge starts
// at most one session. ErrNotActive without a Second factor, ErrBindingMoved when
// the binding moved, ErrInvalidCode otherwise.
func (m *Module) Verify(ctx context.Context, pending login.Pending[*ent.User], code string) (Method, error) {
	binding := pending.Binding
	var method Method
	err := m.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		before, err := m.lockedIn(ctx, tx, pending.Principal.ID)
		if err != nil {
			return err
		}
		if err := decide(ctx, before.Factor, change{trigger: factorVerify}); err != nil {
			return err
		}
		current, err := challengeBinding(ctx, tx, before.User, before.Factor)
		if err != nil {
			return err
		}
		if subtle.ConstantTimeCompare([]byte(current), []byte(binding)) != 1 {
			return ErrBindingMoved
		}
		method, _, err = m.verify(ctx, tx, before, code)
		return err
	})
	return method, err
}

// ProveCode proves the User's possession for a fresh proof (ADR 0176, ADR 0050): with a Second
// factor the code must be a current TOTP code or an unused Recovery code (ErrDeletionCodeInvalid
// otherwise), and it is spent, its use recorded, in a transaction of its own; without one it
// proves nothing and asks nothing. A blank code is never the User's, so it is refused under its
// field (ErrInvalidCode), which the caller does not count: the contract cannot refuse it, since a
// User without a Second factor sends none. It keeps the lock order of every change of the factor:
// the User row, the factor row, then the codes.
func (m *Module) ProveCode(ctx context.Context, userID int64, code string) error {
	return m.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		before, err := m.lockedIn(ctx, tx, userID)
		if err != nil || !active(before.Factor) {
			return err
		}
		if code == "" {
			return ErrInvalidCode
		}
		_, _, err = m.verify(ctx, tx, before, code)
		if errors.Is(err, ErrInvalidCode) {
			return ErrDeletionCodeInvalid
		}
		return err
	})
}

// ChallengeBinding is the value a login challenge (ADR 0020) is keyed to: it
// changes on every successful Verify (a TOTP success moves the last accepted time
// step, a Recovery code success lowers the count of unused codes), on a password
// change and on every session epoch bump (enroll, regenerate, disable, reset).
// Keying the challenge's signature to it makes the challenge single-use without a
// store of spent challenges, so it holds across instances; Verify re-checks it
// under a lock, so two racing second steps cannot both use it. ErrNotActive
// without a Second factor.
func (m *Module) ChallengeBinding(ctx context.Context, u *ent.User) (string, error) {
	f, err := factorOf(ctx, m.ent, u.ID)
	if err != nil {
		return "", err
	}
	if !active(f) {
		return "", ErrNotActive
	}
	return challengeBinding(ctx, m.ent, u, f)
}

func challengeBinding(ctx context.Context, client *ent.Client, u *ent.User, f *ent.SecondFactor) (string, error) {
	unused, err := unusedCodes(ctx, client, u.ID)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d|%d|%d|%s", u.SessionEpoch, f.LastStep, unused, u.PasswordHash), nil
}

// verify fences the factor before touching Recovery codes, keeping the same lock order as
// enrollment, regeneration, removal and the login challenge check: the User row, the factor row,
// then the codes. The caller has the table decide the move first (decide), since the code is
// matched against the secret of an active factor.
func (m *Module) verify(ctx context.Context, tx *ent.Client, before snapshot, code string) (Method, snapshot, error) {
	step := int64(0)
	if totp.IsCode(code) {
		var err error
		step, err = m.totpStep(before.Factor, code)
		if err != nil {
			return "", snapshot{}, err
		}
	}
	verified, err := m.move(ctx, tx, before, change{trigger: factorVerify, step: step})
	if err != nil {
		return "", snapshot{}, err
	}
	if step > 0 {
		return MethodTOTP, verified, nil
	}
	spent, err := spendCodeIn(ctx, tx, before.User.ID, code, m.now())
	if err != nil {
		return "", snapshot{}, err
	}
	if !spent {
		return "", snapshot{}, ErrInvalidCode
	}
	err = m.users.RecordUserAction(ctx, tx, users.UserAction{User: verified.User, Action: events.ActionUserRecoveryCodeUse})
	return MethodRecoveryCode, verified, err
}

// totpStep checks the code against this exact secret and replay step. The move consumes
// both in its single conditional write; no separate acceptance can outlive a reset.
func (m *Module) totpStep(f *ent.SecondFactor, code string) (int64, error) {
	raw, err := m.cipher.Decrypt(f.SecretEncrypted)
	if err != nil {
		return 0, err
	}
	step, ok, err := totp.Match(string(raw), code, m.now(), f.LastStep)
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, ErrInvalidCode
	}
	return step, nil
}

// remove clears the factor by c (disabling it, or a Second factor reset) before its Recovery codes
// go, and bumps the epoch in the same transaction.
func (m *Module) remove(ctx context.Context, tx *ent.Client, before snapshot, c change) (snapshot, error) {
	moved, err := m.move(ctx, tx, before, c)
	if err != nil {
		return snapshot{}, err
	}
	if err := deleteCodesIn(ctx, tx, before.User.ID); err != nil {
		return snapshot{}, err
	}
	return moved, nil
}
