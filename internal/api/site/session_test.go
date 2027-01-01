package site_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// workspacesStatus answers the status of a protected site request carrying the
// session cookie.
func workspacesStatus(t *testing.T, env *testhelper.TestEnv, session string) int {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/ui/workspaces", nil)
	req.AddCookie(testhelper.RequestCookie("JWT", session))
	rec := env.Serve(req)
	return rec.Code
}

func TestSiteSessionOpensTheFrontendUntilItsLifetimeEnds(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	token := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	clock.Advance(24*time.Hour - time.Minute)

	workspaces, err := env.SiteWithToken(t, token).SiteWorkspacesList(t.Context())

	require.NoError(t, err)
	names := lo.Map(workspaces, func(w siteapi.SiteWorkspaceResource, _ int) string { return w.Name })
	assert.Equal(t, []string{fixtures.AcmeName}, names)
}

func TestSiteSessionEndsAfterItsLifetime(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	token := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	clock.Advance(24*time.Hour + time.Minute)

	_, err := env.SiteWithToken(t, token).SiteWorkspacesList(t.Context())

	testhelper.SiteRefusal(t, err, http.StatusUnauthorized)
}

// A change that ends the sessions moves the User's epoch on, and a token of an earlier one is refused
// (ADR 0020). Eda's stands at 2.
func TestSiteSessionRefusesATokenOfAnEarlierEpoch(t *testing.T) {
	env := testhelper.Setup(t)
	token := env.SiteToken(t, fixtures.SessionMovedEdaEmail, func(c *apiauth.SessionClaims) { c.Epoch = new(int64(1)) })

	_, err := env.SiteWithToken(t, token).SiteWorkspacesList(t.Context())

	testhelper.SiteRefusal(t, err, http.StatusUnauthorized)
}

// John's session epoch stands at 0.
func TestSiteSessionRefusesATokenThatDoesNotStand(t *testing.T) {
	env := testhelper.Setup(t)
	for name, edit := range map[string]func(*apiauth.SessionClaims){
		"expired":                     func(c *apiauth.SessionClaims) { c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute)) },
		"of an epoch not reached yet": func(c *apiauth.SessionClaims) { c.Epoch = new(int64(1)) },
		"without an epoch":            func(c *apiauth.SessionClaims) { c.Epoch = nil },
		"without a method":            func(c *apiauth.SessionClaims) { c.Method = "" },
		"of an unknown method":        func(c *apiauth.SessionClaims) { c.Method = "telepathy" },
	} {
		t.Run(name, func(t *testing.T) {
			token := env.SiteToken(t, fixtures.OwnerJohnEmail, edit)

			_, err := env.SiteWithToken(t, token).SiteWorkspacesList(t.Context())

			testhelper.SiteRefusal(t, err, http.StatusUnauthorized)
		})
	}
}

func TestSiteSessionIsNeeded(t *testing.T) {
	env := testhelper.Setup(t)
	for name, call := range map[string]func(context.Context, *siteapi.Client) error{
		"to list the Workspaces": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteWorkspacesList(ctx)
			return err
		},
		"to sign out everywhere": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteUserSessionsDelete(ctx)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := call(t.Context(), env.SiteAnonymous(t))

			testhelper.SiteRefusal(t, err, http.StatusUnauthorized)
		})
	}
}
