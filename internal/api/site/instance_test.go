package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Instance's settings are the Staff console's (ADR 0063); a Workspace Owner sees only the
// version that runs and the banner of a newer release (ADR 0032).

// latestRelease is the release banner as the caller reads it.
func latestRelease(t *testing.T, c *siteapi.Client) siteapi.OptString {
	t.Helper()
	release, err := c.SiteInstanceGetRelease(t.Context())
	require.NoError(t, err)
	return release.LatestRelease
}

// requireReleaseRefused asserts the caller holds release:read in no Workspace.
func requireReleaseRefused(t *testing.T, c *siteapi.Client) {
	t.Helper()
	_, err := c.SiteInstanceGetRelease(t.Context())
	refused := testhelper.SiteRefusal(t, err, http.StatusForbidden)
	assert.NotEmpty(t, testhelper.SiteMessage(refused))
}

// John owns Acme, the oldest Workspace, and Jane owns Globex: an owner of any Workspace is told.
// Mary is a member of both and Oscar of none: neither is.
func TestTheReleaseBannerReachesAnOwnerOfAnyWorkspaceAndNoOneElse(t *testing.T) {
	env, _ := releaseEnvWith(t, "0.1.0", "", []testhelper.Option{testhelper.WithStoredRelease("0.2.0")})

	john := latestRelease(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	jane := latestRelease(t, env.SiteActor(t, fixtures.OwnerJaneEmail))

	assert.Equal(t, "0.2.0", john.Value)
	assert.Equal(t, "0.2.0", jane.Value)
	requireReleaseRefused(t, env.SiteActor(t, fixtures.MemberMaryEmail))
	requireReleaseRefused(t, env.SiteActor(t, fixtures.OutsiderOscarEmail))
	_, err := env.SiteAnonymous(t).SiteInstanceGetRelease(t.Context())
	require.ErrorContains(t, err, "code 401")
}

// An owner of a self-hosted Instance reads the version that runs, and the notes of a release.
func TestAnOwnerOfASelfHostedInstanceReadsTheRunningVersion(t *testing.T) {
	tests := []struct {
		name    string
		running string
		version string
		notes   siteapi.OptString
	}{
		{name: "a release", running: "0.1.0", version: "0.1.0", notes: siteapi.NewOptString("https://github.com/getsphericon/sphericon/releases/tag/v0.1.0")},
		{name: "a development build", running: "dev", version: "dev"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithRunningVersion(tc.running))

			release, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteInstanceGetRelease(t.Context())

			require.NoError(t, err)
			assert.Equal(t, siteapi.NewOptString(tc.version), release.RunningVersion)
			assert.Equal(t, tc.notes, release.RunningReleaseNotesURL)
		})
	}
}

// In the saas Mode the version is no business of the Workspaces: their owner reads none.
func TestTheSaasModeTellsAnOwnerNoVersion(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS), testhelper.WithRunningVersion("0.1.0"), testhelper.WithStoredRelease("0.2.0"))

	release, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteInstanceGetRelease(t.Context())

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteInstanceRelease{}, *release)
}
