package testhelper

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
)

// ExpiredConfirmToken is a confirmation token for target, signed like the
// Tracker's but already past its exp: the state a link reaches after its TTL.
// Mint live tokens with env.Tracker; this exists only for the expiry path.
func (env *TestEnv) ExpiredConfirmToken(t *testing.T, target linktarget.Confirmation) string {
	t.Helper()
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"dest": target.Destination,
		"ws":   ID(target.WorkspaceID),
		"cid":  ID(target.ContactID),
		"exp":  time.Now().Add(-time.Hour).Unix(),
	}).SignedString([]byte(Module[*config.Config](env).JWTSecret))
	require.NoError(t, err)
	return signed
}
