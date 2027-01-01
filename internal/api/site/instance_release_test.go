package site_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Release check has no endpoint: a job runs it daily (ADR 0032). What the frontend shows of its stored
// result is in instance_test.go.

// releaseSource is a GitHub Releases source that answers one tag, or fails when tag is "", and keeps what it was asked.
type releaseSource struct {
	url string

	mu    sync.Mutex
	asked []string
}

// requests are the requests the source got, each its method and path.
func (s *releaseSource) requests() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.asked)
}

func newReleaseSource(t *testing.T, tag string) *releaseSource {
	t.Helper()
	source := &releaseSource{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		source.mu.Lock()
		source.asked = append(source.asked, r.Method+" "+r.URL.Path)
		source.mu.Unlock()
		if tag == "" {
			http.Error(w, "down", http.StatusBadGateway)
			return
		}
		assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{"tag_name": tag, "assets": []any{}}))
	}))
	t.Cleanup(srv.Close)
	source.url = srv.URL
	return source
}

// releaseCheckedAt is the clock of the Instances whose release check runs.
var releaseCheckedAt = time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC)

// checksReleases is a self-hosted Instance of the given version that asks source for newer releases.
func checksReleases(version string, source *releaseSource, edit func(*config.Config)) []testhelper.Option {
	return []testhelper.Option{
		testhelper.WithMode(config.ModeSelfHosted),
		testhelper.WithRunningVersion(version),
		testhelper.WithClock(func() time.Time { return releaseCheckedAt }),
		testhelper.WithConfig(func(c *config.Config) {
			c.GitHubAPIURL = source.url
			c.ReleaseCheck = true
			c.IsDev = false // the Release check never runs in a development or test environment
			edit(c)
		}),
	}
}

// storedRelease is the Instance's row, where the release check keeps its result.
func storedRelease(t *testing.T, env *testhelper.TestEnv) *ent.InstanceState {
	t.Helper()
	row, err := env.DB.InstanceState.Get(t.Context(), 1)
	require.NoError(t, err)
	return row
}

// The telemetry switch does not reach the check.
func TestReleaseCheckStoresANewerRelease(t *testing.T) {
	telemetryOff := false
	for name, edit := range map[string]func(*config.Config){
		"by default":         func(*config.Config) {},
		"with telemetry off": func(c *config.Config) { c.Telemetry = &telemetryOff },
	} {
		t.Run(name, func(t *testing.T) {
			source := newReleaseSource(t, "v0.2.0")
			env := testhelper.Setup(t, checksReleases("0.1.0", source, edit)...)

			// test writes: the release check is the operation under test
			err := testhelper.Module[*instancestates.Releases](env).CheckRelease(t.Context())

			require.NoError(t, err)
			row := storedRelease(t, env)
			assert.Equal(t, new("0.2.0"), row.LatestRelease)
			require.NotNil(t, row.LatestReleaseCheckedAt)
			assert.WithinDuration(t, releaseCheckedAt, *row.LatestReleaseCheckedAt, 0)
		})
	}
}

func TestReleaseCheckNeverStoresAnEqualOlderOrPrerelease(t *testing.T) {
	for name, tag := range map[string]string{"equal": "v0.1.0", "older": "v0.0.9", "prerelease": "v0.3.0-rc.1"} {
		t.Run(name, func(t *testing.T) {
			source := newReleaseSource(t, tag)
			env := testhelper.Setup(t, checksReleases("0.1.0", source, func(*config.Config) {})...)

			// test writes: the release check is the operation under test
			err := testhelper.Module[*instancestates.Releases](env).CheckRelease(t.Context())

			require.NoError(t, err)
			row := storedRelease(t, env)
			assert.Nil(t, row.LatestRelease)
			assert.Nil(t, row.LatestReleaseCheckedAt)
		})
	}
}

// The stored release is what an earlier check left: one that finds nothing newer to store, or no source to ask,
// leaves it with the time it was found at.
func TestReleaseCheckKeepsTheStoredRelease(t *testing.T) {
	for name, tc := range map[string]struct{ running, tag string }{
		"while the source is down":     {"0.1.0", ""},
		"after the upgrade to it":      {"0.2.0", "v0.2.0"},
		"when the source answers less": {"0.1.0", "v0.1.0"},
	} {
		t.Run(name, func(t *testing.T) {
			source := newReleaseSource(t, tc.tag)
			env := testhelper.Setup(t, append(checksReleases(tc.running, source, func(*config.Config) {}), testhelper.WithStoredRelease("0.2.0"))...)
			before := storedRelease(t, env)

			// test writes: the release check is the operation under test
			err := testhelper.Module[*instancestates.Releases](env).CheckRelease(t.Context())

			require.NoError(t, err)
			asked := source.requests()
			assert.Equal(t, []string{"GET /repos/getsphericon/sphericon/releases/latest"}, asked)
			after := storedRelease(t, env)
			assert.Equal(t, new("0.2.0"), after.LatestRelease)
			assert.Equal(t, before.LatestReleaseCheckedAt, after.LatestReleaseCheckedAt)
		})
	}
}

func TestReleaseCheckAsksNobody(t *testing.T) {
	for name, tc := range map[string]struct {
		running string
		edit    func(*config.Config)
	}{
		"switched off":                 {"0.1.0", func(c *config.Config) { c.ReleaseCheck = false }},
		"with do not track":            {"0.1.0", func(c *config.Config) { c.DoNotTrack = true }},
		"in a development environment": {"0.1.0", func(c *config.Config) { c.IsDev = true }},
		"for a build of no release":    {"dev", func(*config.Config) {}},
	} {
		t.Run(name, func(t *testing.T) {
			source := newReleaseSource(t, "v9.0.0")
			env := testhelper.Setup(t, checksReleases(tc.running, source, tc.edit)...)

			// test writes: the release check is the operation under test
			err := testhelper.Module[*instancestates.Releases](env).CheckRelease(t.Context())

			require.NoError(t, err)
			asked := source.requests()
			assert.Empty(t, asked)
			row := storedRelease(t, env)
			assert.Nil(t, row.LatestRelease)
		})
	}
}
