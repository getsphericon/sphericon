package testhelper

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// ExpiredConfirmToken is a confirmation token for target minted eight days before the Instance's
// clock, beyond the link's seven-day lifetime.
func (env *TestEnv) ExpiredConfirmToken(t *testing.T, target linktarget.Confirmation) string {
	t.Helper()
	cfg := Module[*config.Config](env)
	now := Module[app.Clock](env)().Add(-8 * 24 * time.Hour)
	tracker := messagetoken.New(env.Cipher, cfg.JWTSecret, cfg.LinkOrigin(), func() time.Time { return now })
	link, err := tracker.ConfirmURL(target)
	require.NoError(t, err)
	return env.tokenOf(t, link, paths.ConfirmEndpoint)
}

// tokenOf is the token of the Instance's link to endpoint.
func (env *TestEnv) tokenOf(tb testing.TB, link string, endpoint applink.Endpoint) string {
	tb.Helper()
	token, ok := strings.CutPrefix(link, endpoint.Link("").On(Module[*config.Config](env).LinkOrigin()))
	require.True(tb, ok, "%q is not a link to %s", link, endpoint.Pattern(""))
	return token
}

// ConfirmationProof follows a real, unexpired token so a direct module test can supply proof.
func (env *TestEnv) ConfirmationProof(t *testing.T, target linktarget.Confirmation) destinationproof.Proof {
	t.Helper()
	link, err := env.Tracker.ConfirmURL(target)
	require.NoError(t, err)
	_, proof, err := env.Tracker.VerifyConfirmation(env.tokenOf(t, link, paths.ConfirmEndpoint))
	require.NoError(t, err)
	return proof
}

// PreferenceProof follows a fresh link so a direct module test can prove possession of its Destination.
func (env *TestEnv) PreferenceProof(t *testing.T, s *scoped.Scoped, target linktarget.Preference) destinationproof.Proof {
	t.Helper()
	link, err := env.Tracker.PreferenceURL(target)
	require.NoError(t, err)
	read, err := env.Tracker.ReadPreference(env.tokenOf(t, link, paths.UnsubscribeEndpoint))
	require.NoError(t, err)
	proof, err := Module[*outboundmessages.Module](env).PreferenceProof(t.Context(), s, read, target.Destination)
	require.NoError(t, err)
	require.True(t, proof.Matches(s.WorkspaceID(), target.Channel, target.Destination))
	return proof
}
