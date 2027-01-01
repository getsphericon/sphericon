package releasehost_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/releasehost"
	"github.com/getsphericon/sphericon/internal/infra/releasehost/releasehosttest"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestLatestReleaseIsTheNewestStableOne(t *testing.T) {
	gh := releasehosttest.New(t, t.TempDir(), releasehosttest.Published{Tag: "v0.3.0-rc.1", Prerelease: true},
		releasehosttest.Published{Tag: "v0.2.0"}, releasehosttest.Published{Tag: "v0.1.0"})

	v, err := gh.LatestRelease(t.Context())

	require.NoError(t, err)
	assert.Equal(t, "0.2.0", v)
}

func TestLatestReleaseFailsWhenGitHubDoes(t *testing.T) {
	gh := releasehosttest.New(t, t.TempDir())

	_, err := gh.LatestRelease(t.Context())

	assert.ErrorContains(t, err, "releases/latest: 404")
}

func TestGitHubHonoursTheProxyVariables(t *testing.T) {
	hit := make(chan string, 1)
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit <- r.URL.Path
		assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{"tag_name": "v9.9.9"}))
	}))
	t.Cleanup(proxy.Close)
	t.Setenv("HTTP_PROXY", proxy.URL)
	t.Setenv("NO_PROXY", "")
	t.Setenv("no_proxy", "")
	// httptest listens on loopback, which ProxyFromEnvironment never proxies; a named host does.
	remote, err := releasehost.NewGitHub("http://github.test")
	require.NoError(t, err)

	v, err := remote.LatestRelease(t.Context())

	require.NoError(t, err)
	assert.Equal(t, "9.9.9", v)
	called := testhelper.Receive(t, hit, "the release source is called")
	assert.Equal(t, path.Join("/repos", releasehosttest.Repo, "releases", "latest"), called)
}
