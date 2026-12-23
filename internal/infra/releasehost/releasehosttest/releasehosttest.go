// Package releasehosttest is a fake of the release host's API (GitHub Releases) on httptest, for
// tests that read releases the way production does: through a releasehost.GitHub pointed at it.
package releasehosttest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/releasehost"
)

// Repo is the repository whose releases the release host serves.
const Repo = "getsphericon/sphericon"

// platform is the one the fake's releases carry an archive for.
var platform = releasehost.Platform{OS: "linux", Arch: "arm64"}

// Published is a release the fake lists: its tag and whether it is a prerelease.
type Published struct {
	Tag        string
	Prerelease bool
}

// New serves the releases of Repo; each release's files are the ones the test wrote into dir
// (sphericon_<version>_linux_arm64.tar.gz and checksums.txt). It returns the adapter over it.
func New(t *testing.T, dir string, releases ...Published) *releasehost.GitHub {
	t.Helper()
	mux := http.NewServeMux()
	body := func(r Published) map[string]any {
		assets := make([]map[string]any, 0, 2)
		for _, name := range []string{releasehost.ArchiveName(strings.TrimPrefix(r.Tag, "v"), platform), releasehost.ChecksumsName} {
			assets = append(assets, map[string]any{"name": name, "id": assetID(name)})
		}
		return map[string]any{"tag_name": r.Tag, "prerelease": r.Prerelease, "assets": assets}
	}
	mux.HandleFunc("GET /repos/"+Repo+"/releases/latest", func(w http.ResponseWriter, _ *http.Request) {
		for _, r := range releases {
			if !r.Prerelease {
				assert.NoError(t, json.NewEncoder(w).Encode(body(r)))
				return
			}
		}
		http.NotFound(w, nil)
	})
	mux.HandleFunc("GET /repos/"+Repo+"/releases/tags/{tag}", func(w http.ResponseWriter, req *http.Request) {
		for _, r := range releases {
			if r.Tag == req.PathValue("tag") {
				assert.NoError(t, json.NewEncoder(w).Encode(body(r)))
				return
			}
		}
		http.NotFound(w, req)
	})
	mux.HandleFunc("GET /repos/"+Repo+"/releases", func(w http.ResponseWriter, _ *http.Request) {
		all := make([]map[string]any, 0, len(releases))
		for _, r := range releases {
			all = append(all, body(r))
		}
		assert.NoError(t, json.NewEncoder(w).Encode(all))
	})
	mux.HandleFunc("GET /repos/"+Repo+"/releases/assets/{id}", func(w http.ResponseWriter, req *http.Request) {
		for _, f := range files(t, dir) {
			if strconv.FormatInt(assetID(f), 10) == req.PathValue("id") {
				http.ServeFile(w, req, filepath.Join(dir, f))
				return
			}
		}
		http.NotFound(w, req)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	remote, err := releasehost.NewGitHub(srv.URL)
	require.NoError(t, err)
	return remote
}

// assetID derives a stable id from a file name.
func assetID(name string) int64 {
	var id int64 = 1
	for _, c := range name {
		id = id*31 + int64(c)
		id %= 1 << 40
	}
	return id
}

func files(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}
