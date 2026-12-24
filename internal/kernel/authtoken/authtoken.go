// Package authtoken mints and verifies the short-lived, purpose-scoped tokens
// behind the self-service account flows: password reset, email verification, and
// email change. Tokens are signed JWTs (HS256), reusing the app's JWT secret
// rather than hand-rolling a MAC — the same choice as internal/domain/sending/messagetoken.
//
// Two properties make the single secret safe to share across flows:
//
//   - A `prp` (purpose) claim is validated on parse, so a token minted for one
//     flow (say, signup verification) cannot be replayed against another (reset).
//   - The HMAC signing key is *derived per token* from (purpose, userID, binding) with HKDF,
//     where `binding` is a value that changes when the action completes — the
//     user's password hash for reset, their current email for a change. Once the
//     action lands, the binding no longer matches and the token stops verifying,
//     giving single-use semantics with no extra database column.
package authtoken

import (
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// BindingError is the failure of the binding lookup a Parse was given: the lookup failed, which
// says nothing about the token. A caller tells a user that is gone (the token is stale) from a
// storage failure (the answer is a server error, not "invalid link") by what Err is.
type BindingError struct{ Err error }

func (e *BindingError) Error() string { return "authtoken: binding lookup: " + e.Err.Error() }

func (e *BindingError) Unwrap() error { return e.Err }

// Purpose scopes a token to one flow. It is both baked into the signing key and
// carried as a validated claim.
type Purpose string

const (
	PurposePasswordReset   Purpose = "pwreset"
	PurposeEmailVerify     Purpose = "email_verify"
	PurposeUndoEmailChange Purpose = "undo_email_change"
	PurposeEmailChange     Purpose = "email_change"
	// PurposeIdentityNotMe is the "this was not me" link of the notice mailed when a
	// Sign-in provider was linked (ADR 0048, ADR 0176). It carries the Linked identity to
	// undo and has no binding: once the identity is gone the link has nothing left to do.
	PurposeIdentityNotMe Purpose = "identity_not_me"
	// PurposeUserDeletion is the one-time link mailed to a User with no password to confirm
	// their own User deletion (ADR 0050). Keyed to the User id and session epoch, never to
	// the address.
	PurposeUserDeletion Purpose = "user_deletion"
	// PurposeLoginChallenge is the challenge between the password step and the
	// Second factor step of a login (ADR 0020).
	PurposeLoginChallenge Purpose = "login_challenge"
	// PurposeStaffLoginChallenge is the same step for a Staff member (ADR 0026). Its
	// own purpose, and a signer on the Staff member secret, keep it from ever verifying
	// as a User's challenge: Staff member and User ids share no space.
	PurposeStaffLoginChallenge Purpose = "staff_login_challenge"
	// PurposeStaffAuthenticatorReplacement binds a pending key to a Staff member's session epoch.
	PurposeStaffAuthenticatorReplacement Purpose = "staff_authenticator_replacement"
	// PurposePendingSignup is the signed reference of a Sign-in provider's sign-up held for the
	// Sign-up items (ADR 0062). Its id is the pending sign-up's, not a User's, and it is keyed to
	// the provider's subject: once the pending sign-up is gone the reference names nothing.
	PurposePendingSignup Purpose = "pending_signup"
	// PurposeSigninConfirmation is the mailed link that confirms a Sign-in provider's sign-in
	// (ADR 0048). Its id is the pending sign-up's and it is keyed to the provider's subject and the
	// address it was mailed to: once the pending sign-up is gone the link names nothing.
	PurposeSigninConfirmation Purpose = "signin_confirmation"
	// PurposeSignUpBrowser is the value of the Sign-up browser's cookie (ADR 0030, ADR 0358): a
	// Proof of the password hash stored for an Unverified User, never a token.
	PurposeSignUpBrowser Purpose = "sign_up_browser"
)

// claims are the token's typed payload. The user id travels as a JSON string
// (`,string`) so it never passes through float64; extra carries purpose-specific
// string claims under one key.
type claims struct {
	jwt.RegisteredClaims

	UserID  int64             `json:"uid,string"`
	Purpose Purpose           `json:"prp"`
	Extra   map[string]string `json:"x,omitempty"`
}

// Signer mints and parses authtoken JWTs against a single secret.
type Signer struct {
	secret []byte
	now    func() time.Time
}

// New builds a Signer from the shared JWT secret that mints and checks expiry against now, the
// Instance clock (tests move it past a token's lifetime instead of sleeping).
func New(secret string, now func() time.Time) *Signer {
	return &Signer{secret: []byte(secret), now: now}
}

// Mint signs a token for purpose + userID, keyed to binding (the value that
// changes when the action completes, giving single-use for free) and expiring
// after ttl. extra carries purpose-specific string claims (e.g. the requested new
// email for a change); nil is fine.
func (s *Signer) Mint(purpose Purpose, userID int64, binding string, ttl time.Duration, extra map[string]string) (string, error) {
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, &claims{
		ExpiresAt: jwt.NewNumericDate(s.now().Add(ttl)),
		UserID:    userID,
		Purpose:   purpose,
		Extra:     extra,
	})
	key, err := s.deriveKey(purpose, userID, binding)
	if err != nil {
		return "", err
	}
	return tok.SignedString(key)
}

// Parse validates a token for the expected purpose and returns the user id plus
// any extra claims. bindingFor loads the current binding value for the decoded
// user id (e.g. their password hash) so a completed action invalidates the token;
// it is called with the claimed user id before the signature is verified.
func (s *Signer) Parse(token string, purpose Purpose, bindingFor func(userID int64) (string, error)) (userID int64, extra map[string]string, err error) {
	var c claims
	// golang-jwt has filled c with the parsed (not-yet-verified) claims when it calls keyFunc, so we
	// resolve the per-user signing key here from the claimed uid + its current binding.
	_, err = jwt.ParseWithClaims(token, &c, func(*jwt.Token) (any, error) {
		if c.Purpose != purpose {
			return nil, errors.New("authtoken: purpose mismatch")
		}
		if c.UserID == 0 {
			return nil, errors.New("authtoken: missing uid claim")
		}
		binding, err := bindingFor(c.UserID)
		if err != nil {
			return nil, &BindingError{Err: err}
		}
		return s.deriveKey(purpose, c.UserID, binding)
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithTimeFunc(s.now))
	if err != nil {
		return 0, nil, err
	}
	if c.Extra == nil {
		c.Extra = map[string]string{}
	}
	return c.UserID, c.Extra, nil
}

// Proof is an opaque value only this signer derives from binding for purpose: it names no User and
// carries no expiry, so it says nothing to whoever holds it, and it stops matching once the
// binding changes. An empty binding has no proof.
func (s *Signer) Proof(purpose Purpose, binding string) (string, error) {
	if binding == "" {
		return "", errors.New("authtoken: a proof needs a binding")
	}
	key, err := s.deriveKey(purpose, 0, binding)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(key), nil
}

// Expired reports that a signed token passed signature verification and its deadline has passed.
func Expired(err error) bool { return errors.Is(err, jwt.ErrTokenExpired) }

// deriveKey binds the signing key to (purpose, userID, binding) so the token is
// scoped to one flow and one user, and stops verifying once the binding changes. It is
// HKDF-SHA256 of the secret with the three as its info: a purpose holds no "|" and a user id
// only digits, so the binding, last, cannot make two triples read alike.
func (s *Signer) deriveKey(purpose Purpose, userID int64, binding string) ([]byte, error) {
	info := fmt.Sprintf("%s|%d|%s", purpose, userID, binding)
	return hkdf.Key(sha256.New, s.secret, nil, info, sha256.Size)
}
