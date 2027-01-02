package server_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/sitelinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// loginWithFetchSite posts the fixture owner's credentials through the whole server,
// with an optional Sec-Fetch-Site (actors cannot set it or expose the cookies).
func loginWithFetchSite(t *testing.T, env *testhelper.TestEnv, fetchSite string) *httptest.ResponseRecorder {
	t.Helper()
	body := testhelper.JSONOf(t, &siteapi.SiteLoginInput{Email: fixtures.OwnerJohnEmail, Password: fixtures.OwnerJohnPassword})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/ui/session", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if fetchSite != "" {
		req.Header.Set("Sec-Fetch-Site", fetchSite)
	}
	return env.Serve(req)
}

func TestSessionCookieIsSameSiteLax(t *testing.T) {
	env := testhelper.Setup(t)

	rec := loginWithFetchSite(t, env, "same-origin")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	jwt, found := lo.Find(rec.Result().Cookies(), func(c *http.Cookie) bool { return c.Name == "JWT" })
	require.True(t, found, "login sets the JWT cookie")
	assert.Equal(t, http.SameSiteLaxMode, jwt.SameSite)
	assert.True(t, jwt.HttpOnly)
}

func TestCrossSiteLoginIsRejected(t *testing.T) {
	env := testhelper.Setup(t)

	rec := loginWithFetchSite(t, env, "cross-site")
	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.Empty(t, rec.Result().Cookies())
}

// A page of another site cannot start a provider sign-in that joins a Workspace: the sign-in may end in
// a Membership with no click of the person's. A plain sign-in and a start from the frontend are let through.
func TestACrossSiteStartOfASignInThatJoinsAWorkspaceIsRefused(t *testing.T) {
	start := sitelinks.AuthSignInProviderAuthorizationGet("google")
	joining := start.With(url.Values{"join": {"token"}}).String()
	invited := start.With(url.Values{"invitation": {"token"}}).String()
	for name, tc := range map[string]struct {
		target, fetchSite string
		refused           bool
	}{
		"a Join link from another site":     {joining, "cross-site", true},
		"an Invitation from another site":   {invited, "cross-site", true},
		"a Join link from a sibling host":   {joining, "same-site", true},
		"a plain sign-in from another site": {start.String(), "cross-site", false},
		"a Join link from the frontend":     {joining, "same-origin", false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.target, http.NoBody)
			req.Header.Set("Sec-Fetch-Site", tc.fetchSite)

			rec := env.Serve(req)

			assert.Equal(t, tc.refused, rec.Code == http.StatusForbidden, "got %d", rec.Code)
		})
	}
}
