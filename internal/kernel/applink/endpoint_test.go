package applink_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
)

// An Endpoint's pattern, registered on a ServeMux, routes the link the same Endpoint builds, and
// the handler reads back the parameter it was built with.
func TestAnEndpointRoutesItsOwnLink(t *testing.T) {
	report := applink.NewEndpoint("/w/{workspace}/reports/{token}")
	mux := http.NewServeMux()
	var workspace, token string
	mux.HandleFunc(report.Pattern(http.MethodGet), func(_ http.ResponseWriter, r *http.Request) {
		workspace, token = r.PathValue("workspace"), r.PathValue("token")
	})
	link := report.Link("acme", "a/b c").With(url.Values{"x": {"1"}}).On(origin.Origin("https://app.example"))

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, link, http.NoBody))

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "https://app.example/w/acme/reports/a%2Fb%20c?x=1", link)
	assert.Equal(t, "acme", workspace)
	assert.Equal(t, "a/b c", token)
}

func TestAStaticEndpoint(t *testing.T) {
	token := applink.NewEndpoint("/oauth/token")

	assert.Equal(t, "POST /oauth/token", token.Pattern(http.MethodPost))
	assert.Equal(t, "/oauth/token", token.Link().String())
}

func TestAnEndpointWithAWrongParameterCountPanics(t *testing.T) {
	hook := applink.NewEndpoint("/hooks/{key}")

	assert.Panics(t, func() { hook.Link() })
	assert.Panics(t, func() { hook.Link("a", "b") })
}
