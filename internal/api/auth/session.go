package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
)

// SessionCookie is the name of the cookie that carries the session token; the
// /site contract's cookie security scheme reads it.
const SessionCookie = "JWT"

// sessionIssuer is the token issuer and audience of every session.
const sessionIssuer = "sphericon"

// SessionClaims is the payload of a session token (ADR 0020, ADR 0147): the registered claims the
// parser validates (issuer, audience and an expiry it requires, against the Instance clock) and
// the session's own. A token whose own claims do not hold is refused by Validate, which the parser
// runs after the registered ones.
type SessionClaims struct {
	jwt.RegisteredClaims

	// UserID is the User's id, the lookup key of every request.
	UserID int64 `json:"uid,string"`
	// Epoch is the User's session_epoch at issuance; a bump ends every earlier session, and a
	// token without one is refused.
	Epoch *int64 `json:"epoch"`
	// Method is how the session was obtained. A token without a known method is refused: the User
	// signs in again (ADR 0052).
	Method sessions.Method `json:"method"`
	// ProviderLogin is the time of the Sign-in provider login the session began with (ADR 0048).
	// It is the stateless proof that stands in for the password of a User who has none; only a
	// provider login sets it, and a reissue keeps the original time.
	ProviderLogin *jwt.NumericDate `json:"provider_login,omitempty"`
	// PasskeyCheck is the time of the last fresh Passkey check of the session: a Passkey login or
	// a step-up check (ADR 0052). Like ProviderLogin it is a stateless proof for a User with no
	// password, and a reissue keeps the original time.
	PasskeyCheck *jwt.NumericDate `json:"passkey_check,omitempty"`
	// Proof is the time of the last fresh proof of the password with a Second factor code, or of a
	// mailed deletion link (ADR 0176): the stateless proof User deletion asks.
	Proof *jwt.NumericDate `json:"proof,omitempty"`
}

// NewSessionClaims are the claims of a session of u that begins at now and lives ttl: its id,
// current session epoch and how it began. It is the one shape of a session token: Issue signs it,
// and the test harness mints its tokens from it.
func NewSessionClaims(u *ent.User, sess sessions.Session, now time.Time, ttl time.Duration) SessionClaims {
	c := SessionClaims{
		Issuer:    sessionIssuer,
		Audience:  jwt.ClaimStrings{sessionIssuer},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		UserID:    u.ID,
		Epoch:     new(sessions.Epoch(u)),
		Method:    sess.Method,
	}
	if !sess.ProviderLoginAt.IsZero() {
		c.ProviderLogin = jwt.NewNumericDate(sess.ProviderLoginAt)
	}
	if !sess.PasskeyCheckAt.IsZero() {
		c.PasskeyCheck = jwt.NewNumericDate(sess.PasskeyCheckAt)
	}
	if !sess.ProofAt.IsZero() {
		c.Proof = jwt.NewNumericDate(sess.ProofAt)
	}
	return c
}

var errSessionClaims = errors.New("auth: the session token names no User, epoch or known method")

// Validate refuses a token without a User id, an epoch or a known method (jwt.ClaimsValidator).
func (c SessionClaims) Validate() error {
	if c.UserID == 0 || c.Epoch == nil || !c.Method.Known() {
		return errSessionClaims
	}
	return nil
}

// session is how the token's session began.
func (c SessionClaims) session() sessions.Session {
	sess := sessions.Session{Method: c.Method}
	if c.ProviderLogin != nil {
		sess.ProviderLoginAt = c.ProviderLogin.Time
	}
	if c.PasskeyCheck != nil {
		sess.PasskeyCheckAt = c.PasskeyCheck.Time
	}
	if c.Proof != nil {
		sess.ProofAt = c.Proof.Time
	}
	return sess
}

// Sessions issues and clears the site session (ADR 0020): a JWT signed with the
// instance secret, carried in an HttpOnly, SameSite=Lax cookie that lives as long as
// the token (SPHERICON_SESSION_TTL, no refresh). It is the one place a session is minted; the
// login operations hand its cookie to the client.
type Sessions struct {
	// key signs every session; parser verifies with it and then with each secondary secret.
	key    []byte
	parser sessionParser
	ttl    time.Duration
	secure bool
	now    func() time.Time
}

// NewSessions builds the issuer. secure sets the cookie's Secure attribute (the
// instance is served over HTTPS); now is the Instance clock of the token's expiry,
// which is required. A session is signed with jwtSecret and verified against it and then
// against each of verifyWith, the secondary key of a JWT secret rotation.
func NewSessions(jwtSecret string, ttl time.Duration, secure bool, now func() time.Time, verifyWith ...string) *Sessions {
	if now == nil {
		panic("auth: the sessions need the Instance clock")
	}
	return &Sessions{
		key:    []byte(jwtSecret),
		parser: newSessionParser(jwtSecret, verifyWith, now),
		ttl:    ttl,
		secure: secure,
		now:    now,
	}
}

// Issue signs a session for u, stamped with its id, current session epoch and how it began,
// and returns the cookie that carries it. The provider login time rides the token, so a step
// that asks a passwordless User for proof can tell how recent the login was without a store.
func (s *Sessions) Issue(u *ent.User, sess sessions.Session) (*http.Cookie, error) {
	claims := NewSessionClaims(u, sess, s.now(), s.ttl)
	tk, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.key)
	if err != nil {
		return nil, err
	}
	return s.cookie(SessionCookie, tk, "/", int(s.ttl.Seconds()), http.SameSiteLaxMode), nil
}

// Holder reads a raw session token the request carries without requiring one (a
// public operation that keeps the acting session when there is one): it checks the
// signature and expiry and returns the User id and epoch the token was issued
// under. The caller compares the epoch with the User's; ok is false for a token
// that does not verify, is expired or records no known method, as for SessionOf.
func (s *Sessions) Holder(raw string) (id, epoch int64, ok bool) {
	claims, err := s.parser.parse(raw)
	if err != nil {
		return 0, 0, false
	}
	return claims.UserID, *claims.Epoch, true
}

// SessionOf is how a raw session token began; ok is false for a token that does not verify,
// is expired or records no known method.
func (s *Sessions) SessionOf(raw string) (sessions.Session, bool) {
	claims, err := s.parser.parse(raw)
	if err != nil {
		return sessions.Session{}, false
	}
	return claims.session(), true
}

// Cleared is the cookie that ends the session on the client: empty and expired.
func (s *Sessions) Cleared() *http.Cookie {
	return s.expired(SessionCookie, "/", -1, http.SameSiteLaxMode)
}

// cookie is the one shape of the cookies the sign-in flows set: HttpOnly, and Secure when the
// Instance is served over HTTPS.
func (s *Sessions) cookie(name, value, path string, maxAge int, sameSite http.SameSite) *http.Cookie {
	return &http.Cookie{
		Name: name, Value: value, Path: path, MaxAge: maxAge,
		HttpOnly: true, Secure: s.secure, SameSite: sameSite,
	}
}

// expired is the cookie that removes name from the browser: empty, with an Expires in the past.
// A negative maxAge also sends Max-Age=0; zero sends no Max-Age.
func (s *Sessions) expired(name, path string, maxAge int, sameSite http.SameSite) *http.Cookie {
	c := s.cookie(name, "", path, maxAge, sameSite)
	c.Expires = time.Unix(0, 0)
	return c
}

// sessionParser verifies a session token against the primary secret and then each secondary one,
// and validates its claims: HS256 only, this issuer and audience, an expiry that is required and
// not reached on the Instance clock, and the session's own claims (SessionClaims.Validate).
type sessionParser struct {
	keys   jwt.VerificationKeySet
	parser *jwt.Parser
}

func newSessionParser(primary string, secondary []string, now func() time.Time) sessionParser {
	secrets := append([]string{primary}, secondary...)
	return sessionParser{
		keys: jwt.VerificationKeySet{Keys: lo.Map(secrets, func(s string, _ int) jwt.VerificationKey { return []byte(s) })},
		parser: jwt.NewParser(
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			jwt.WithIssuer(sessionIssuer),
			jwt.WithAudience(sessionIssuer),
			jwt.WithExpirationRequired(),
			jwt.WithTimeFunc(now),
		),
	}
}

func (p sessionParser) parse(raw string) (*SessionClaims, error) {
	var claims SessionClaims
	if _, err := p.parser.ParseWithClaims(raw, &claims, func(*jwt.Token) (any, error) { return p.keys, nil }); err != nil {
		return nil, err
	}
	return &claims, nil
}
