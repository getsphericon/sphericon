// Package sessions holds the policy of a User's frontend session (ADR 0020, ADR 0052): how a
// session began, which of them are strong, how a session changes when a proof of the User is
// gone, and when a token's epoch still stands. The login operations return a Session; the site
// driver only signs it into the cookie and reads it back.
package sessions

import (
	"time"

	"github.com/getsphericon/sphericon/ent"
)

// Method is how a session was obtained (ADR 0052). The Two-factor requirement reads it:
// a session is Strong when the person proved more than a password or a provider account.
type Method string

const (
	// MethodPassword is a login by email and password with no Second factor step.
	MethodPassword Method = "password"
	// MethodProvider is a login with a Sign-in provider (ADR 0048) with no Second factor step.
	MethodProvider Method = "provider"
	// MethodEmail is the session a verification link starts: it proves the mailbox only.
	MethodEmail Method = "email"
	// MethodSecondFactor is a login that passed a Second factor or Recovery code step.
	MethodSecondFactor Method = "second_factor"
	// MethodPasskey is a login with a Passkey, which verifies the person and replaces both steps.
	MethodPasskey Method = "passkey"
)

// Strong reports whether a session of this method meets a Workspace's Two-factor requirement
// without the User having a Second factor. It is the one reading of "is this session strong".
func (m Method) Strong() bool { return m == MethodSecondFactor || m == MethodPasskey }

// Known reports whether m is a method a session can have.
func (m Method) Known() bool {
	switch m {
	case MethodPassword, MethodProvider, MethodEmail, MethodSecondFactor, MethodPasskey:
		return true
	}
	return false
}

// Session is what a session records about how it began: its Method, the time of the
// Sign-in provider login it began with (zero otherwise) and the time of its last Passkey
// check (zero when it has none). The two times are the proofs that stand in for a password.
type Session struct {
	Method          Method
	ProviderLoginAt time.Time
	PasskeyCheckAt  time.Time
	// ProofAt is the time of the session's last fresh proof by the password with a Second factor
	// code, or by a mailed deletion link (ADR 0176, ADR 0330). Unlike the two above it stands in
	// for nothing but the steps that ask it, as User deletion does.
	ProofAt time.Time
}

// Password is the session of a login by password with no Second factor step.
func Password() Session { return Session{Method: MethodPassword} }

// Email is the session a verification link starts.
func Email() Session { return Session{Method: MethodEmail} }

// Provider is the session of a Sign-in provider login made at loginAt.
func Provider(loginAt time.Time) Session {
	return Session{Method: MethodProvider, ProviderLoginAt: loginAt}
}

// SecondFactor is the session of a login that passed a Second factor step. providerLoginAt is
// the time of the Sign-in provider login the step followed, zero after a password.
func SecondFactor(providerLoginAt time.Time) Session {
	return Session{Method: MethodSecondFactor, ProviderLoginAt: providerLoginAt}
}

// Passkey is the session of a Passkey login at at, which is also its first Passkey check.
func Passkey(at time.Time) Session {
	return Session{Method: MethodPasskey, PasskeyCheckAt: at}
}

// WithProviderLogin is the session with a fresh Sign-in provider login at at, which stands in
// for the password.
func (s Session) WithProviderLogin(at time.Time) Session {
	s.ProviderLoginAt = at
	return s
}

// WithPasskeyCheck is the session after a fresh Passkey check at at, which stands in for the
// password for a few minutes.
func (s Session) WithPasskeyCheck(at time.Time) Session {
	s.PasskeyCheckAt = at
	return s
}

// WithProof is the session after a fresh proof at at, by the password with a code or by a
// mailed deletion link.
func (s Session) WithProof(at time.Time) Session {
	s.ProofAt = at
	return s
}

// WithoutSecondFactor is the session after its Second factor is gone: a session that was
// strong only because it passed a Second factor step falls back to the weakest method it began
// with.
func (s Session) WithoutSecondFactor() Session {
	if s.Method != MethodSecondFactor {
		return s
	}
	return s.fallBack()
}

// WithoutPasskeys is the session after the User's last Passkey is gone: a Passkey session
// falls back to the weakest method it began with, and its Passkey check no longer stands in
// for a password.
func (s Session) WithoutPasskeys() Session {
	if s.Method != MethodPasskey {
		return s
	}
	s.PasskeyCheckAt = time.Time{}
	return s.fallBack()
}

// fallBack is the session as the password or the provider login it began with.
func (s Session) fallBack() Session {
	if s.ProviderLoginAt.IsZero() {
		s.Method = MethodPassword
	} else {
		s.Method = MethodProvider
	}
	return s
}

// Epoch is the generation of u's sessions a new token is issued under: a bump ends every
// earlier session.
func Epoch(u *ent.User) int64 { return u.SessionEpoch }

// Current reports whether a token issued under epoch is still a session of u.
func Current(u *ent.User, epoch int64) bool { return u.SessionEpoch == epoch }
