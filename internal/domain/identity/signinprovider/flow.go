package signinprovider

import (
	"crypto/hkdf"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Flow is the state of one sign-in between `start` and `callback`: what the callback needs
// to know the answer is for the flow this browser began. It travels in a short-lived signed
// cookie, never in the URL, and holds nothing the browser's owner may not see.
type Flow struct {
	Provider string `json:"p"`
	// State is echoed by the provider and compared in constant time.
	State string `json:"s"`
	// Verifier is the PKCE code verifier; the provider holds only its challenge.
	Verifier string `json:"v"`
	// Nonce binds an OIDC id_token to this flow.
	Nonce string `json:"n"`
	// ReturnTo is the validated relative in-app path to land on afterwards, "" for the home page.
	ReturnTo string `json:"r,omitempty"`
	// LinkUserID is the User a link flow adds the provider's subject to; 0 for a sign-in.
	LinkUserID int64 `json:"u,omitempty"`
	// Invitation is the raw token of the Invitation link the flow began from, "" for none.
	Invitation string `json:"i,omitempty"`
	// JoinLink is the raw token of the Join link the flow began from, "" for none (ADR 0317).
	JoinLink string `json:"j,omitempty"`
	// PendingID is the pending sign-up that waits for its mailed link, in the value of the cookie
	// that binds the link to this browser; 0 in a flow cookie.
	PendingID int64 `json:"w,omitempty"`
}

// ErrFlow is a flow cookie that cannot be used: missing, forged, expired, or another
// provider's.
var ErrFlow = errors.New("signin: the flow cookie is missing or invalid")

// FlowCodec seals and opens the flow cookie's value: an HS256 JWT keyed by a key derived
// from the instance secret for this one purpose, so no other token verifies as a flow.
type FlowCodec struct {
	key []byte
	now func() time.Time
}

// NewFlowCodec builds the codec from the instance's JWT secret; now is the Instance clock, which
// is required.
func NewFlowCodec(secret string, now func() time.Time) *FlowCodec {
	if now == nil {
		panic("signinprovider: a flow codec needs the Instance clock")
	}
	key, err := hkdf.Key(sha256.New, []byte(secret), nil, "signin_flow", sha256.Size)
	if err != nil {
		// HKDF refuses a key longer than 255 hashes, which one hash's length never is, and, in FIPS
		// 140-only mode, a secret shorter than 112 bits, which the configuration refuses outside
		// development.
		panic("signinprovider: " + err.Error())
	}
	return &FlowCodec{key: key, now: now}
}

type flowClaims struct {
	jwt.RegisteredClaims
	Flow
}

// Seal signs the flow, valid for ttl.
func (c *FlowCodec) Seal(f Flow, ttl time.Duration) (string, error) {
	claims := flowClaims{
		ExpiresAt: jwt.NewNumericDate(c.now().Add(ttl)),
		Flow:      f,
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, &claims).SignedString(c.key)
}

// Open verifies a cookie's value and returns its flow. It is ErrFlow for anything but a
// live flow sealed here for the provider.
func (c *FlowCodec) Open(raw, provider string) (Flow, error) {
	claims, err := c.parse(raw)
	if err != nil || claims.Provider != provider || claims.State == "" {
		return Flow{}, ErrFlow
	}
	return claims.Flow, nil
}

// parse verifies the signature and the lifetime of a sealed value.
func (c *FlowCodec) parse(raw string) (flowClaims, error) {
	var claims flowClaims
	_, err := jwt.ParseWithClaims(raw, &claims, func(*jwt.Token) (any, error) { return c.key, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithTimeFunc(c.now))
	return claims, err
}

// StateMatches compares the state the provider echoed with the flow's, in constant time.
func (f Flow) StateMatches(echoed string) bool {
	return echoed != "" && subtle.ConstantTimeCompare([]byte(f.State), []byte(echoed)) == 1
}

// SealConfirmation is the value of the cookie that lets this browser, and no other, finish the
// pending sign-up id of the flow f: what f began from, with none of its protocol secrets, so the
// value never passes for a flow cookie.
func (c *FlowCodec) SealConfirmation(f Flow, id int64, ttl time.Duration) (string, error) {
	return c.Seal(Flow{Provider: f.Provider, ReturnTo: f.ReturnTo, Invitation: f.Invitation, JoinLink: f.JoinLink, PendingID: id}, ttl)
}

// OpenConfirmation reads the value SealConfirmation made; ErrFlow for anything else.
func (c *FlowCodec) OpenConfirmation(raw string) (Flow, error) {
	claims, err := c.parse(raw)
	if err != nil || claims.PendingID == 0 {
		return Flow{}, ErrFlow
	}
	return claims.Flow, nil
}
