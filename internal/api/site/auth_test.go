package site_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

const loginPath = "/ui/session"

// loginBody is the JSON body of the site login operation.
func loginBody(t *testing.T, email, password string) string {
	t.Helper()
	return testhelper.JSONOf(t, &siteapi.SiteLoginInput{Email: email, Password: password})
}

// postLogin drives the real login endpoint through the whole server (cookies and
// headers are only observable on the wire).
func postLogin(t *testing.T, env *testhelper.TestEnv, email, password string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, loginPath, strings.NewReader(loginBody(t, email, password)))
	req.Header.Set("Content-Type", "application/json")
	rec := env.Serve(req)
	return rec
}

// sessionCookie returns the "JWT" cookie set on the response, or nil.
func sessionCookie(resp *http.Response) *http.Cookie {
	for _, c := range resp.Cookies() {
		if c.Name == "JWT" {
			return c
		}
	}
	return nil
}

func TestSiteLoginStartsASession(t *testing.T) {
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	env := testhelper.Setup(t)
	form := &siteapi.SiteLoginInput{Email: fixtures.OwnerJohnEmail, Password: fixtures.OwnerJohnPassword}

	login, err := env.SiteAnonymous(t).SiteAuthSessionCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteLoginResult{Outcome: siteapi.SiteLoginOutcomeSession}, login.Response)
	session := signinSessionOf(t, env, login.SetCookie.Value)
	assert.Equal(t, signinSession{UserID: fixtures.OwnerJohnID, Method: sessions.MethodPassword}, session)
	cookie := signinCookieOf(t, login.SetCookie.Value)
	assert.Equal(t, "/", cookie.Path)
	assert.True(t, cookie.HttpOnly)
	assert.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
	assert.Equal(t, cfg.SecureCookies(), cookie.Secure, "Secure whenever the instance is served over HTTPS")
	assert.Equal(t, 86400, cookie.MaxAge, "the cookie lives as long as the session, a day by default")
	logins := env.AuditEntries(t, fixtures.AcmeID, auditaction.UserLogin)
	targets := auditTargetIDs(logins)
	assert.Equal(t, []string{testhelper.ID(fixtures.OwnerJohnID)}, targets)
}

// The cookie and the session in it both end after the lifetime the operator sets, not after the default day.
func TestSiteLoginSessionEndsAfterTheConfiguredLifetime(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return signinStep }),
		testhelper.WithConfig(func(c *config.Config) { c.SessionTTL = 3 * time.Hour }))
	form := &siteapi.SiteLoginInput{Email: fixtures.OwnerJohnEmail, Password: fixtures.OwnerJohnPassword}

	login, err := env.SiteAnonymous(t).SiteAuthSessionCreate(t.Context(), form)

	require.NoError(t, err)
	cookie := signinCookieOf(t, login.SetCookie.Value)
	assert.Equal(t, 10800, cookie.MaxAge)
	var claims apiauth.SessionClaims
	_, _, err = jwt.NewParser().ParseUnverified(cookie.Value, &claims)
	require.NoError(t, err)
	assert.Equal(t, time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC), claims.ExpiresAt.UTC())
}

// An unknown email, a wrong password and an account with no password must not be told apart: the
// status, the body and the headers are the same, and there is no cookie.
func TestSiteLoginAnswersEveryFailureIdentically(t *testing.T) {
	env := testhelper.Setup(t)
	for name, email := range map[string]string{
		"a wrong password":            fixtures.OwnerJohnEmail,
		"an unknown email":            "nobody@nowhere.test",
		"what is no email":            "not-an-email",
		"an account with no password": fixtures.ProviderOnlyPiaEmail,
	} {
		t.Run(name, func(t *testing.T) {
			refused := postLogin(t, env, email, "wrong-password")

			assert.Equal(t, http.StatusUnauthorized, refused.Code)
			assert.JSONEq(t, `{"form":"invalid email or password","fields":{}}`, refused.Body.String())
			headers := refused.Header().Clone()
			headers.Del("X-Request-ID")
			assert.Equal(t, http.Header{
				"Access-Control-Expose-Headers": {"Ratelimit,Ratelimit-Policy,Retry-After"},
				"Content-Type":                  {"application/json; charset=utf-8"},
			}, headers, "no cookie, and nothing that tells one failure from another")
		})
	}
}

func TestSiteLogoutClearsTheSessionCookie(t *testing.T) {
	env := testhelper.Setup(t)

	loggedOut, err := env.SiteAnonymous(t).SiteAuthSessionDelete(t.Context())

	require.NoError(t, err)
	cookie := signinCookieOf(t, loggedOut.SetCookie)
	assert.Equal(t, "JWT", cookie.Name)
	assert.Empty(t, cookie.Value)
	assert.Negative(t, cookie.MaxAge, "the cookie is expired")
	assert.Equal(t, "/", cookie.Path)
}
