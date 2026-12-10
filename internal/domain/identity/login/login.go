// Package login is the Login, the first step of signing in (GLOSSARY "Login", ADR 0020), shared
// by every surface that signs a person in with an address and a password: it consults the
// throttle (ADR 0025), looks the account up and checks the password
// against a decoy hash when there is none, counts an invalid password, and applies the
// verification gate (ADR 0030) before minting the second-factor challenge. It returns one Result, or the
// refusal as its error (a validation sentinel every surface answers alike, review rule 15, and
// a running delay as a *ratelimit.WaitError, which every surface answers 429),
// and holds no database client: an adapter supplies the Store, the throttle's counter, the
// challenge and, after an Authenticated result, the session.
//
// The order is the module's contract, and is asserted without HTTP:
//
//  1. the throttle is consulted first, so a correct password is refused while the
//     address's delay runs (else guessing until one attempt succeeds would skip it);
//  2. the password is always hashed, against a decoy for an unknown address, so the
//     answer's time does not say which addresses exist;
//  3. invalid credentials are refused and count as a failure. An error from counting the
//     failure refuses the attempt (a broken counter never lets guessing through);
//  4. a correct password reaches the verification gate before a challenge can be minted.
//     The gate's refusal does not count as a failed login;
//  5. the password step resets the counter only when no second factor follows: the
//     second step resets it, else knowing the password would buy a fresh round of code
//     guesses on every sign-in;
//  6. a Passkey login (ADR 0052) finds the account by the credential, consults that
//     account's throttle before verifying, and counts no failure: it replaces both steps.
package login

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Outcome is what the password step decided.
type Outcome int

const (
	// SecondFactor: the password is right and a second step follows. Result.Challenge
	// is its token.
	SecondFactor Outcome = iota + 1
	// Authenticated: the password is right and nothing else is needed. The counter is
	// reset; the adapter issues the session.
	Authenticated
)

// The refusals of signing in. Every surface answers them alike (review rule 15).
var (
	// ErrInvalidCredentials is the password step's refusal of an unknown address, a wrong
	// password or an account without a password, indistinguishably. The failure is counted.
	ErrInvalidCredentials = validation.Unauthorized("login: invalid credentials", i18n.ErrorsInvalidCredentials)
	// ErrChallengeInvalid is the second step's refusal of a challenge that no longer stands
	// (forged, expired, spent, moved, its account gone or its factor gone). It has no trusted
	// address, so nothing is counted.
	ErrChallengeInvalid = validation.Unauthorized("login: challenge invalid", i18n.ErrorsLoginChallengeInvalid)
	// ErrInvalidCode is the second step's refusal of a wrong code, counted against the same
	// budget as a wrong password.
	ErrInvalidCode = validation.Unauthorized("login: invalid code", i18n.ErrorsSecondFactorCodeInvalid)
	// ErrPasskeyFailed is every refusal of a Passkey login, indistinguishably: an unknown
	// credential, a response that does not verify (no user verification included), a spent or
	// expired challenge, an account the verification gate refuses. Nothing is counted.
	ErrPasskeyFailed = validation.Unauthorized("login: passkey sign-in failed", i18n.ErrorsPasskeyLoginFailed)
	// ErrPasswordIncorrect is Prove's refusal of a password that is not the account's (or of an
	// account without one). The failure is counted on the same budget as a login failure.
	ErrPasswordIncorrect = validation.Denied("login: current password incorrect", i18n.ErrorsCurrentPasswordIncorrect)
)

// ErrNoChallenge is what an adapter's Parse returns for a challenge that does not stand; the
// second step refuses it with ErrChallengeInvalid.
var ErrNoChallenge = errors.New("login: no such challenge")

// ErrPasskeyUnknown is what an adapter's PasskeyFind returns for a response that names no
// credential (malformed, or a credential nobody registered).
var ErrPasskeyUnknown = errors.New("login: passkey unknown")

// ErrPasskeyInvalid is what an adapter's PasskeyVerify returns for a response that does not
// verify: a bad signature, no user verification, a spent or expired challenge.
var ErrPasskeyInvalid = errors.New("login: passkey response invalid")

// PasskeyAssertion is what the browser sent to finish a Passkey login: the ceremony cookie
// that carries the challenge and the authenticator's response.
type PasskeyAssertion struct {
	Ceremony string
	Response []byte
}

// PasskeyResult is the one answer of the Passkey step (ADR 0052): the credential is proven and
// the person verified. The counter is reset; the adapter issues the session. No Second factor
// follows.
type PasskeyResult[P any] struct {
	Principal P
}

// Pending is a challenge the adapter parsed: the account it was minted for, the address
// that counts the second step's failures and what the session needs to know.
type Pending[P any] struct {
	Principal P
	// Address is the account's throttle key.
	Address string
	// Method names how the first step proved the person; ProviderLoginAt is the time of
	// a provider login the challenge follows (zero for a password login).
	Method          string
	ProviderLoginAt time.Time
	// Binding is the adapter's own single-use proof, handed back to Verify.
	Binding string
}

// Result is the one answer of the password step.
type Result[P any] struct {
	Outcome   Outcome
	Principal P
	// Challenge is the second step's token, for a SecondFactor result.
	Challenge string
}

// SecondResult is the one answer of the second step: the code is right. The counter is reset;
// the adapter issues the session for Principal, with Method and ProviderLoginAt, which come from
// the challenge.
type SecondResult[P any] struct {
	Principal       P
	Method          string
	ProviderLoginAt time.Time
}

// Throttle is the failure counter of one login surface (a User's, or a Staff member's:
// each has its own, so one cannot lock the other). It puts an address in Email case itself.
type Throttle interface {
	Delay(ctx context.Context, address string) (time.Duration, error)
	RecordFailure(ctx context.Context, address string) error
	RecordSuccess(ctx context.Context, address string) error
	Limit() int
	Now() time.Time
}

// Account is what a Store knows about an address.
type Account[P any] struct {
	Principal P
	// PasswordHash is empty for an account without a password.
	PasswordHash string
	// SecondFactor reports that a second step follows a right password.
	SecondFactor bool
}

// Store looks an account up by its address, in whatever case it was typed (the owner of the
// account puts it in Email case, ADR 0107); ok is false when there is none.
type Store[P any] interface {
	Lookup(ctx context.Context, address string) (acc Account[P], ok bool, err error)
}

// Config wires the module to one surface.
type Config[P any] struct {
	Throttle Throttle
	Store    Store[P]
	// Passwords hashes the decoy a password is checked against when no account matches: the
	// hasher the stored passwords were made with, so the check costs the same.
	Passwords *credentials.Hasher
	// Gate, when set, is the refusal of an account that may not sign in yet (an Unverified
	// User, ADR 0030), in its owner's words, and nil for one that may. The password step
	// consults it after the password is proven and before minting a challenge or authenticating.
	Gate func(P) error
	// Challenge mints the second step's token for an account with a second factor.
	Challenge func(ctx context.Context, principal P) (string, error)
	// Parse turns a challenge token into its Pending, or returns ErrNoChallenge when it does not
	// stand (forged, expired, used, or its account or factor gone), which the step refuses with
	// ErrChallengeInvalid.
	Parse func(ctx context.Context, token string) (Pending[P], error)
	// Verify checks a code for a Pending under the adapter's lock (a TOTP code, or a
	// recovery code, which it spends) and says what it found (Verdict).
	Verify func(ctx context.Context, p Pending[P], code string) (Verdict, error)
	// PasskeyFind names the account (Pending.Principal and the throttle key Pending.Address)
	// a Passkey response belongs to, by its credential id, or returns ErrPasskeyUnknown. It
	// verifies nothing. Left nil, the surface has no Passkey login.
	PasskeyFind func(ctx context.Context, a PasskeyAssertion) (Pending[P], error)
	// PasskeyVerify checks the response for the account PasskeyFind named: signature,
	// challenge, user verification, single use. It returns ErrPasskeyInvalid when it does not
	// hold.
	PasskeyVerify func(ctx context.Context, p Pending[P], a PasskeyAssertion) error
}

// Verdict is what an adapter's Verify found of a second step's code: the step words the refusal
// of each (ErrInvalidCode, ErrChallengeInvalid) itself.
type Verdict int

const (
	// CodeAccepted is a code that holds.
	CodeAccepted Verdict = iota
	// CodeWrong is a wrong code, counted against the address's budget.
	CodeWrong
	// ChallengeGone is a challenge that stopped standing (the factor is gone, or a racing second
	// step moved it first).
	ChallengeGone
)

// Module is the password step.
type Module[P any] struct {
	cfg Config[P]
	// decoy is a real password hash nobody knows the password of, hashed on first use. A decoy
	// that could not be hashed is empty: it verifies nothing, and the login it guards is refused
	// either way.
	decoy func() string
}

// New builds the module over a surface's adapter.
func New[P any](cfg Config[P]) *Module[P] {
	return &Module[P]{cfg: cfg, decoy: sync.OnceValue(func() string {
		decoy, err := cfg.Passwords.Hash("decoy password: no account matches")
		if err != nil {
			return ""
		}
		return decoy
	})}
}

// resetCounter clears the address's failure counter after a proven sign-in. It is best-effort:
// a counter that did not reset must not cost the sign-in.
func (m *Module[P]) resetCounter(ctx context.Context, address string) {
	if err := m.cfg.Throttle.RecordSuccess(ctx, address); err != nil {
		slog.ErrorContext(ctx, "login: counter not reset", "error", err)
	}
}

// throttle consults the throttle for an address: while the address must wait,
// whatever the password or code, it is refused with a *ratelimit.WaitError of the per-account
// login policy, which says how long, the failure threshold and the throttle's clock.
func (m *Module[P]) throttle(ctx context.Context, address string) error {
	d, err := m.cfg.Throttle.Delay(ctx, address)
	if err != nil || d <= 0 {
		return err
	}
	return &ratelimit.WaitError{Wait: d, Limit: m.cfg.Throttle.Limit(), Policy: ratelimit.PolicyLoginAccount, At: m.cfg.Throttle.Now()}
}

// Password runs the first step for an address and a password as typed. A refusal is its
// error: the running delay (*ratelimit.WaitError), ErrInvalidCredentials for an unknown
// account or wrong password, or users.ErrEmailNotVerified for a proven password on a gated account.
func (m *Module[P]) Password(ctx context.Context, address, password string) (Result[P], error) {
	if err := m.throttle(ctx, address); err != nil {
		return Result[P]{}, err
	}

	acc, found, err := m.cfg.Store.Lookup(ctx, address)
	if err != nil {
		return Result[P]{}, err
	}
	ok := m.verify(acc.PasswordHash, password)

	if !found || !ok {
		if err := m.cfg.Throttle.RecordFailure(ctx, address); err != nil {
			return Result[P]{}, err
		}
		return Result[P]{}, ErrInvalidCredentials
	}
	if m.cfg.Gate != nil {
		if err := m.cfg.Gate(acc.Principal); err != nil {
			return Result[P]{}, err
		}
	}
	if acc.SecondFactor {
		challenge, err := m.cfg.Challenge(ctx, acc.Principal)
		if err != nil {
			return Result[P]{}, err
		}
		return Result[P]{Outcome: SecondFactor, Principal: acc.Principal, Challenge: challenge}, nil
	}
	// The password is proven.
	m.resetCounter(ctx, address)
	return Result[P]{Outcome: Authenticated, Principal: acc.Principal}, nil
}

// SecondFactor runs the second step for a challenge and a code as typed. Order: a bad
// challenge is refused (ErrChallengeInvalid) without counting; the throttle is consulted before the code, so
// a correct code is refused while the delay runs (*ratelimit.WaitError); a wrong code counts against the same
// budget as a wrong password (ErrInvalidCode; a counting error refuses the attempt); a committed second
// factor resets the counter, and a reset that fails is logged, not fatal.
func (m *Module[P]) SecondFactor(ctx context.Context, challenge, code string) (SecondResult[P], error) {
	p, err := m.cfg.Parse(ctx, challenge)
	if errors.Is(err, ErrNoChallenge) {
		return SecondResult[P]{}, ErrChallengeInvalid
	}
	if err != nil {
		return SecondResult[P]{}, err
	}
	return m.ConfirmSecondFactor(ctx, p, code)
}

// ConfirmSecondFactor checks a code for a trusted Pending supplied by the surface. Staff
// reconfirmation takes the account from an authenticated session instead of a login challenge.
func (m *Module[P]) ConfirmSecondFactor(ctx context.Context, p Pending[P], code string) (SecondResult[P], error) {
	if err := m.throttle(ctx, p.Address); err != nil {
		return SecondResult[P]{}, err
	}

	switch verdict, err := m.cfg.Verify(ctx, p, code); {
	case err != nil:
		return SecondResult[P]{}, err
	case verdict == CodeWrong:
		if err := m.cfg.Throttle.RecordFailure(ctx, p.Address); err != nil {
			return SecondResult[P]{}, err
		}
		return SecondResult[P]{}, ErrInvalidCode
	case verdict == ChallengeGone:
		return SecondResult[P]{}, ErrChallengeInvalid
	}
	// The second factor is committed (a code is spent).
	m.resetCounter(ctx, p.Address)
	return SecondResult[P]{Principal: p.Principal, Method: p.Method, ProviderLoginAt: p.ProviderLoginAt}, nil
}

// Passkey runs the Passkey login for a response as the browser sent it (ADR 0052). The
// account is found by the credential, never by an address. Every refusal is ErrPasskeyFailed,
// but the running delay (*ratelimit.WaitError).
// Order: an unknown credential is refused without counting; the throttle of the account found is consulted before the
// response is verified, so a correct response is refused while the delay runs; the
// verification gate refuses an account that may not sign in yet, with the same answer and no
// count; a response that does not verify is the same refusal and counts nothing (without the
// private key a guess cannot succeed); a verified response resets the counter, and a reset
// that fails is logged, not fatal. A Passkey replaces the password and the Second factor, so
// no second step follows.
func (m *Module[P]) Passkey(ctx context.Context, a PasskeyAssertion) (PasskeyResult[P], error) {
	p, err := m.cfg.PasskeyFind(ctx, a)
	if errors.Is(err, ErrPasskeyUnknown) {
		return PasskeyResult[P]{}, ErrPasskeyFailed
	}
	if err != nil {
		return PasskeyResult[P]{}, err
	}
	if err := m.throttle(ctx, p.Address); err != nil {
		return PasskeyResult[P]{}, err
	}
	if m.cfg.Gate != nil && m.cfg.Gate(p.Principal) != nil {
		// The same refusal as any other: a Passkey login does not tell that the address waits.
		return PasskeyResult[P]{}, ErrPasskeyFailed
	}

	err = m.cfg.PasskeyVerify(ctx, p, a)
	if errors.Is(err, ErrPasskeyInvalid) {
		return PasskeyResult[P]{}, ErrPasskeyFailed
	}
	if err != nil {
		return PasskeyResult[P]{}, err
	}
	m.resetCounter(ctx, p.Address)
	return PasskeyResult[P]{Principal: p.Principal}, nil
}

// verify checks the password; an empty hash (no account, or no password) is checked
// against a throwaway hash of the same cost so the work is the same.
func (m *Module[P]) verify(hash, password string) bool {
	if hash == "" {
		credentials.VerifyPassword(m.decoy(), password)
		return false
	}
	return credentials.VerifyPassword(hash, password)
}
