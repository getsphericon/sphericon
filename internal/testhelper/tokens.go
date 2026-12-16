package testhelper

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// ExpiredConfirmToken is a confirmation token for target minted eight days before the Instance's
// clock, beyond the link's seven-day lifetime.
func (env *TestEnv) ExpiredConfirmToken(t *testing.T, target linktarget.Confirmation) string {
	t.Helper()
	cfg := Module[*config.Config](env)
	now := Module[app.Clock](env)().Add(-8 * 24 * time.Hour)
	tracker := messagetoken.New(env.Cipher, cfg.JWTSecret, cfg.AppURL, func() time.Time { return now })
	link, err := tracker.ConfirmURL(target)
	require.NoError(t, err)
	token, ok := strings.CutPrefix(link, paths.ConfirmEndpoint.Link("").On(cfg.AppURL))
	require.True(t, ok, "%q is not a confirmation link", link)
	return token
}
