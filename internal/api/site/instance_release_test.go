package site_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// releases is a GitHub Releases source whose answer a test changes: a tag, or a status that
// fails the request.
type releases struct {
	tag    atomic.Value
	status atomic.Int64
}

func newReleases(t *testing.T, tag string) (r *releases, url string) {
	t.Helper()
	r = &releases{}
	r.tag.Store(tag)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if s := int(r.status.Load()); s != 0 {
			http.Error(w, "down", s)
			return
		}
		assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{"tag_name": r.tag.Load(), "assets": []any{}}))
	}))
	t.Cleanup(srv.Close)
	return r, srv.URL
}

func releaseEnv(t *testing.T, version, url string, edit ...func(*config.Config)) (*testhelper.TestEnv, *time.Time) {
	t.Helper()
	now := time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t,
		testhelper.WithRunningVersion(version),
		testhelper.WithClock(func() time.Time { return now }),
		testhelper.WithConfig(func(c *config.Config) {
			c.GitHubAPIURL = url
			c.ReleaseCheck = true
			c.IsDev = false // the Release check never runs in a development or test environment
			for _, e := range edit {
				e(c)
			}
		}))
	return env, &now
}

func TestReleaseCheckStoresANewerReleaseAndTheBannerShowsItToAnOwner(t *testing.T) {
	_, url := newReleases(t, "v0.2.0")
	env, now := releaseEnv(t, "0.1.0", url)

	// test writes: the release check is the operation under test: it stores or keeps the result the banner reads
	require.NoError(t, testhelper.Module[*instancestates.Module](env).CheckRelease(t.Context()))

	row, err := env.DB.InstanceState.Get(t.Context(), 1)
	require.NoError(t, err)
	require.NotNil(t, row.LatestRelease)
	assert.Equal(t, "0.2.0", *row.LatestRelease)
	require.NotNil(t, row.LatestReleaseCheckedAt)
	assert.True(t, row.LatestReleaseCheckedAt.Equal(*now))
	release := latestRelease(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	assert.Equal(t, "0.2.0", release.Value)
	requireReleaseRefused(t, env.SiteActor(t, fixtures.MemberMaryEmail))
}

func TestReleaseCheckNeverStoresAnEqualOlderOrPrerelease(t *testing.T) {
	for name, tag := range map[string]string{"equal": "v0.1.0", "older": "v0.0.9", "prerelease": "v0.3.0-rc.1"} {
		t.Run(name, func(t *testing.T) {
			_, url := newReleases(t, tag)
			env, _ := releaseEnv(t, "0.1.0", url)

			// test writes: the release check is the operation under test: it stores or keeps the result the banner reads
			require.NoError(t, testhelper.Module[*instancestates.Module](env).CheckRelease(t.Context()))

			// test writes: the read of the Instance state row ensures it exists: the stored release check result is what the test asserts
			row, err := testhelper.Module[*instancestates.Module](env).Ensure(t.Context())
			require.NoError(t, err)
			assert.Nil(t, row.LatestRelease)
			assert.Nil(t, row.LatestReleaseCheckedAt)
			release := latestRelease(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
			assert.False(t, release.Set)
		})
	}
}

func TestReleaseCheckKeepsThePreviousResultWhenTheSourceIsDown(t *testing.T) {
	src, url := newReleases(t, "v0.2.0")
	env, now := releaseEnv(t, "0.1.0", url)
	// test writes: the release check is the operation under test: it stores or keeps the result the banner reads
	require.NoError(t, testhelper.Module[*instancestates.Module](env).CheckRelease(t.Context()))
	first := *now

	*now = now.Add(24 * time.Hour)
	src.status.Store(http.StatusBadGateway)
	// test writes: the release check is the operation under test: it stores or keeps the result the banner reads
	require.NoError(t, testhelper.Module[*instancestates.Module](env).CheckRelease(t.Context()))

	row, err := env.DB.InstanceState.Get(t.Context(), 1)
	require.NoError(t, err)
	require.NotNil(t, row.LatestRelease)
	assert.Equal(t, "0.2.0", *row.LatestRelease)
	assert.True(t, row.LatestReleaseCheckedAt.Equal(first))
	release := latestRelease(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	assert.Equal(t, "0.2.0", release.Value)
}

func TestReleaseCheckSwitchedOffAsksNobodyAndShowsNothing(t *testing.T) {
	for name, configure := range map[string]func(*config.Config){
		"mode disables release check": func(c *config.Config) { c.ReleaseCheck = false },
		"do not track":                func(c *config.Config) { c.DoNotTrack = true },
	} {
		t.Run(name, func(t *testing.T) {
			var asked atomic.Bool
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				asked.Store(true)
				assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{"tag_name": "v0.2.0", "assets": []any{}}))
			}))
			t.Cleanup(srv.Close)
			env, _ := releaseEnv(t, "0.1.0", srv.URL, configure)

			// test writes: the release check is the operation under test: it stores or keeps the result the banner reads
			require.NoError(t, testhelper.Module[*instancestates.Module](env).CheckRelease(t.Context()))

			release := latestRelease(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
			assert.False(t, release.Set)
			assert.False(t, asked.Load())
		})
	}
}

func TestReleaseCheckRunsWithTelemetryOff(t *testing.T) {
	_, url := newReleases(t, "v0.2.0")
	env, _ := releaseEnv(t, "0.1.0", url, func(c *config.Config) {
		off := false
		c.Telemetry = &off
	})

	// test writes: the release check is the operation under test: it stores or keeps the result the banner reads
	require.NoError(t, testhelper.Module[*instancestates.Module](env).CheckRelease(t.Context()))

	// test writes: the read of the release setting is the operation under test, which ensures its row
	setting, err := testhelper.Module[*instancestates.Module](env).Setting(t.Context())
	require.NoError(t, err)
	release := latestRelease(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	assert.Equal(t, "0.2.0", release.Value)
	assert.False(t, setting.Enabled)
}

func TestAReleaseThatIsNoLongerNewerIsNotShownAfterAnUpgrade(t *testing.T) {
	_, url := newReleases(t, "v0.2.0")
	env, _ := releaseEnv(t, "0.2.0", url)
	// test writes: the Instance's single row (every test reads it) is the state the check left before the
	// upgrade: a stored release of 0.2.0, which an Instance running 0.2.0 no longer shows
	env.DB.InstanceState.UpdateOneID(1).SetLatestRelease("0.2.0").ExecX(t.Context())
	// test writes: the release check is the operation under test: it stores or keeps the result the banner reads
	require.NoError(t, testhelper.Module[*instancestates.Module](env).CheckRelease(t.Context()))

	// test writes: the read of the Instance state row ensures it exists: the stored release check result is what the test asserts
	row, err := testhelper.Module[*instancestates.Module](env).Ensure(t.Context())
	require.NoError(t, err)
	require.NotNil(t, row.LatestRelease)
	assert.Equal(t, "0.2.0", *row.LatestRelease, "the stored release is still there, so the read is what hides it")
	release := latestRelease(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	assert.False(t, release.Set)
}

func TestABuildThatIsNotAReleaseNeitherAsksNorShowsABanner(t *testing.T) {
	var asked atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked.Store(true)
		assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{"tag_name": "v9.0.0", "assets": []any{}}))
	}))
	t.Cleanup(srv.Close)
	env, _ := releaseEnv(t, "dev", srv.URL)

	// test writes: the release check is the operation under test: it stores or keeps the result the banner reads
	require.NoError(t, testhelper.Module[*instancestates.Module](env).CheckRelease(t.Context()))

	// test writes: the read of the Instance state row ensures it exists: the stored release check result is what the test asserts
	row, err := testhelper.Module[*instancestates.Module](env).Ensure(t.Context())
	require.NoError(t, err)
	assert.Nil(t, row.LatestRelease)
	assert.False(t, asked.Load())
	release := latestRelease(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	assert.False(t, release.Set)
}

func TestADevelopmentEnvironmentNeverAsksForANewerRelease(t *testing.T) {
	var asked atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked.Store(true)
		assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{"tag_name": "v9.0.0", "assets": []any{}}))
	}))
	t.Cleanup(srv.Close)
	env, _ := releaseEnv(t, "0.1.0", srv.URL, func(c *config.Config) { c.IsDev = true })

	// test writes: the release check is the operation under test: it stores or keeps the result the banner reads
	require.NoError(t, testhelper.Module[*instancestates.Module](env).CheckRelease(t.Context()))

	// test writes: the read of the Instance state row ensures it exists: the stored release check result is what the test asserts
	row, err := testhelper.Module[*instancestates.Module](env).Ensure(t.Context())
	require.NoError(t, err)
	assert.Nil(t, row.LatestRelease)
	assert.False(t, asked.Load())
}
