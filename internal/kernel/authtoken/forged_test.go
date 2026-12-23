package authtoken_test

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/authtoken"
)

func forge(t *testing.T, claims jwt.MapClaims) string {
	t.Helper()
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("whatever"))
	require.NoError(t, err)
	return tok
}

// The binding is looked up from the claimed uid, so a token without a usable uid must
// be refused before any lookup happens.
func TestParseRejectsTokensWithoutAUsableUserID(t *testing.T) {
	s := authtoken.New(secret, time.Now)
	lookups := 0
	binding := func(int64) (string, error) { lookups++; return "b", nil }
	exp := int64(4102444800)

	cases := map[string]struct {
		claims jwt.MapClaims
		want   string
	}{
		"no uid":      {jwt.MapClaims{"prp": string(authtoken.PurposeEmailVerify), "exp": exp}, "missing uid claim"},
		"numeric uid": {jwt.MapClaims{"uid": 42, "prp": string(authtoken.PurposeEmailVerify), "exp": exp}, "Claims.uid of type int64"},
		"non-int uid": {jwt.MapClaims{"uid": "abc", "prp": string(authtoken.PurposeEmailVerify), "exp": exp}, "Claims.uid of type int64"},
		"no purpose":  {jwt.MapClaims{"uid": "42", "exp": exp}, "purpose mismatch"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, _, err := s.Parse(forge(t, c.claims), authtoken.PurposeEmailVerify, binding)
			require.ErrorContains(t, err, c.want)
		})
	}
	assert.Zero(t, lookups)
}

func TestParseRejectsGarbageAndUnsignedTokens(t *testing.T) {
	s := authtoken.New(secret, time.Now)
	_, _, err := s.Parse("not.a.jwt", authtoken.PurposeEmailVerify, constBinding("b"))
	require.ErrorIs(t, err, jwt.ErrTokenMalformed)

	unsigned, err := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{"uid": "1", "prp": "email_verify", "exp": int64(4102444800)}).
		SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)
	_, _, err = s.Parse(unsigned, authtoken.PurposeEmailVerify, constBinding("b"))
	assert.ErrorContains(t, err, "signing method none is invalid", "alg=none must never verify")
}
