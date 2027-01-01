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

// selfHostedChecking is a self-hosted Instance of the given version that checks releases, whose last check
// stored release 0.2.0.
func selfHostedChecking(t *testing.T, version string, edit ...func(*config.Config)) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithRunningVersion(version), testhelper.WithStoredRelease("0.2.0"),
		testhelper.WithConfig(func(c *config.Config) {
			c.ReleaseCheck = true
			c.IsDev = false // the Release check never runs in a development or test environment
			for _, e := range edit {
				e(c)
			}
		}))
}

// John owns Acme, the oldest Workspace, and Jane owns Globex: an owner of any Workspace is told.
func TestTheReleaseBannerReachesAnOwnerOfAnyWorkspace(t *testing.T) {
	env := selfHostedChecking(t, "0.1.0")

	for name, email := range map[string]string{"the oldest": fixtures.OwnerJohnEmail, "another": fixtures.OwnerJaneEmail} {
		t.Run(name, func(t *testing.T) {
			owner := env.SiteActor(t, email)

			release, err := owner.SiteInstanceGetRelease(t.Context())

			require.NoError(t, err)
			assert.Equal(t, siteapi.NewOptString("0.2.0"), release.LatestRelease)
		})
	}
}

// Mary is a member of two Workspaces and Oscar of none: neither holds release:read. An anonymous caller has no
// session.
func TestTheReleaseBannerReachesNoOneButAnOwner(t *testing.T) {
	env := selfHostedChecking(t, "0.1.0")

	for name, tc := range map[string]struct {
		caller *siteapi.Client
		status int
	}{
		"a member":            {env.SiteActor(t, fixtures.MemberMaryEmail), http.StatusForbidden},
		"a member of nothing": {env.SiteActor(t, fixtures.OutsiderOscarEmail), http.StatusForbidden},
		"an anonymous caller": {env.SiteAnonymous(t), http.StatusUnauthorized},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := tc.caller.SiteInstanceGetRelease(t.Context())

			testhelper.SiteRefusal(t, err, tc.status)
		})
	}
}

// The stored release stays through an upgrade to it and through the check being switched off, so the read is what
// hides it; a build that is not a release is told of none.
func TestTheReleaseBannerIsNotShownWhereTheStoredReleaseSaysNothing(t *testing.T) {
	for name, tc := range map[string]struct {
		version string
		edit    func(*config.Config)
	}{
		"after the upgrade to it":     {"0.2.0", func(*config.Config) {}},
		"to a build of no release":    {"dev", func(*config.Config) {}},
		"with the check switched off": {"0.1.0", func(c *config.Config) { c.ReleaseCheck = false }},
		"with do not track":           {"0.1.0", func(c *config.Config) { c.DoNotTrack = true }},
	} {
		t.Run(name, func(t *testing.T) {
			env := selfHostedChecking(t, tc.version, tc.edit)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)

			release, err := john.SiteInstanceGetRelease(t.Context())

			require.NoError(t, err)
			assert.Equal(t, siteapi.OptString{}, release.LatestRelease)
		})
	}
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
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)

			release, err := john.SiteInstanceGetRelease(t.Context())

			require.NoError(t, err)
			assert.Equal(t, siteapi.NewOptString(tc.version), release.RunningVersion)
			assert.Equal(t, tc.notes, release.RunningReleaseNotesURL)
		})
	}
}

// In the saas Mode the version is no business of the Workspaces: their owner reads none.
func TestTheSaasModeTellsAnOwnerNoVersion(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS), testhelper.WithRunningVersion("0.1.0"), testhelper.WithStoredRelease("0.2.0"))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	release, err := john.SiteInstanceGetRelease(t.Context())

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteInstanceRelease{}, *release)
}
