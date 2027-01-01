package releasehost_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/getsphericon/sphericon/internal/infra/releasehost"
	"github.com/getsphericon/sphericon/internal/infra/releasehost/releasehosttest"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestReleaseFetchTracesAPIAndDownloadWithoutExposingTheSignedURL(t *testing.T) {
	recorder := testhelper.RecordSpans(t)
	ctx, parent := testhelper.TracedParent(t, "fetch release")

	type receipt struct {
		remote trace.SpanContext
		query  string
	}
	received := make(chan receipt, 10)
	observe := func(r *http.Request) {
		received <- receipt{remote: testhelper.RemoteSpan(r), query: r.URL.RawQuery}
	}
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		observe(r)
		_, _ = w.Write([]byte("release asset"))
	}))
	t.Cleanup(cdn.Close)

	mux := http.NewServeMux()
	base := path.Join("/repos", releasehosttest.Repo, "releases")
	mux.HandleFunc("GET "+path.Join(base, "tags", "v0.2.0"), func(w http.ResponseWriter, r *http.Request) {
		observe(r)
		assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"tag_name": "v0.2.0",
			"assets": []map[string]any{
				{"id": 1, "name": "sphericon_0.2.0_linux_arm64.tar.gz"},
				{"id": 2, "name": "checksums.txt"},
			},
		}))
	})
	query := url.Values{"token": {"short-lived-credential"}}
	signed := query.Encode()
	mux.HandleFunc("GET "+path.Join(base, "assets", "{id}"), func(w http.ResponseWriter, r *http.Request) {
		observe(r)
		http.Redirect(w, r, applink.At("/asset").With(query).On(origin.Origin(cdn.URL)), http.StatusFound)
	})
	api := httptest.NewServer(mux)
	t.Cleanup(api.Close)

	github, err := releasehost.NewGitHub(api.URL)
	require.NoError(t, err)
	release, err := github.Fetch(ctx, "0.2.0", releasehost.Platform{OS: "linux", Arch: "arm64"})
	require.NoError(t, err)
	t.Cleanup(release.Cleanup)

	for _, query := range []string{"", "", signed, "", signed} {
		hit := testhelper.Receive(t, received, "the request sent by the traced release client")
		assert.Equal(t, query, hit.query)
		span := testhelper.RequireClientSpan(t, recorder, hit.remote, parent.SpanContext())
		assert.NotContains(t, testhelper.AttrKeys(span), attribute.Key("url.full"))
	}
}
