package server_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestTrackerScriptServed(t *testing.T) {
	env := testhelper.Setup(t)

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, applink.At("/t.js").On(origin.Origin(env.AppURL)), nil)
	env.Server.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.True(t, strings.HasPrefix(rec.Header().Get("Content-Type"), "application/javascript"),
		"Content-Type = %q", rec.Header().Get("Content-Type"))
	assert.NotEmpty(t, rec.Body.Bytes())
}

func TestTrackerScriptServedOnConfiguredFormHost(t *testing.T) {
	const formHost = "forms.sphericon.example"
	const trackerHost = "t.sphericon.example"
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) {
		c.FormURL = "https://" + formHost
		c.TrackerURL = "https://" + trackerHost
	}))

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, applink.At("/t.js").On(origin.Origin("https://"+formHost)), nil)
	req.Header.Set("Origin", "https://customer.example")
	res := env.Serve(req)
	require.Equal(t, http.StatusOK, res.Code)
	assert.Contains(t, res.Header().Get("Content-Type"), "application/javascript")
	assert.Equal(t, "public, max-age=3600", res.Header().Get("Cache-Control"))
	assert.NotEmpty(t, res.Body.Bytes())

	assert.Equal(t, http.StatusNotFound, hostReq(env, http.MethodGet, trackerHost, "/t.js").Code)
	req = httptest.NewRequestWithContext(t.Context(), http.MethodGet, applink.At("/t.js").On(origin.Origin(env.AppURL)), nil)
	assert.Equal(t, http.StatusNotFound, env.Serve(req).Code)
}

// Cross-origin ingestion: an arbitrary customer site must clear the CORS
// preflight against /collect, since the collect key is public.
func TestCollectCORSAllowsArbitraryOrigin(t *testing.T) {
	env := testhelper.Setup(t)

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodOptions, "/collect/events", nil)
	req.Header.Set("Origin", "https://customer.example")
	req.Header.Set("Access-Control-Request-Method", "POST")
	req.Header.Set("Access-Control-Request-Headers", "x-collect-key,content-type")
	env.Server.ServeHTTP(rec, req)

	require.Equal(t, http.StatusNoContent, rec.Code)
	assert.Equal(t, "https://customer.example", rec.Header().Get("Access-Control-Allow-Origin"))
	assert.Contains(t, strings.ToLower(rec.Header().Get("Access-Control-Allow-Headers")), "x-collect-key")
	assert.Equal(t, "7200", rec.Header().Get("Access-Control-Max-Age"))
	// Public key ⇒ no credentialed CORS (lets us echo any origin safely).
	assert.Empty(t, rec.Header().Get("Access-Control-Allow-Credentials"))
}

func TestTrackerConfigurationIsPublicOnTheFormHost(t *testing.T) {
	const formHost = "forms.example.com"
	const trackerHost = "tracking.example.com"
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) {
		c.FormURL = "https://" + formHost
		c.TrackerURL = "https://" + trackerHost
	}))
	path := applink.At(paths.Forms, "config").With(url.Values{"key": {fixtures.AcmeCollectKey}}).String()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://"+formHost+path, nil)
	req.Header.Set("Origin", "https://customer.example.com")
	result := env.Serve(req)

	require.Equal(t, http.StatusOK, result.Code)
	assert.Equal(t, "https://customer.example.com", result.Header().Get("Access-Control-Allow-Origin"))
	assert.Empty(t, result.Header().Get("Access-Control-Allow-Credentials"))
	assert.JSONEq(t, `{"requireTrackerConsent":false,"sites":[],"forms":[]}`, result.Body.String())
	assert.Equal(t, "public, max-age=60, must-revalidate", result.Header().Get("Cache-Control"))
	assert.Equal(t, "Age, Date", result.Header().Get("Access-Control-Expose-Headers"))
	tag := result.Header().Get("ETag")
	require.NotEmpty(t, tag)
	revalidate := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://"+formHost+path, nil)
	revalidate.Header.Set("If-None-Match", tag)
	assert.Equal(t, http.StatusNotModified, env.Serve(revalidate).Code)
	assert.Equal(t, http.StatusNotFound, hostReq(env, http.MethodGet, formHost, "/forms/config?key=unknown").Code)
	assert.Equal(t, http.StatusNotFound, hostReq(env, http.MethodGet, trackerHost, path).Code)
}
