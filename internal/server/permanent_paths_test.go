package server_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The paths written where the Instance cannot update them (ADR 0036) are spelled out here, not read from
// the constants that route them: moving one must fail. Each is answered by its own handler, neither by
// the app's page, which answers every unknown path, nor by a router that has no such route.
func TestEveryPermanentPathIsServed(t *testing.T) {
	env := testhelper.Setup(t)
	answer := func(method, path string) string {
		rec := env.Serve(httptest.NewRequestWithContext(t.Context(), method, env.AppURL+path, http.NoBody))
		return rec.Body.String()
	}
	unrouted := []string{answer(http.MethodGet, "/no-such-path"), answer(http.MethodPost, "/no-such-path"), "404 page not found\n"}

	for _, permanent := range []struct{ method, path string }{
		{http.MethodGet, "/t.js"},
		{http.MethodPost, "/collect/events"},
		{http.MethodPost, "/collect/identify"},
		{http.MethodGet, "/forms/display.js"},
		{http.MethodGet, "/forms/solver.js"},
		{http.MethodGet, "/forms/config"},
		{http.MethodGet, "/e/o/token"},
		{http.MethodGet, "/e/c/token"},
		{http.MethodGet, "/e/u/token"},
		{http.MethodPost, "/e/u/token"},
		{http.MethodGet, "/e/confirm/token"},
		{http.MethodPost, "/hooks/key"},
		{http.MethodPost, "/hooks/connections/key"},
		{http.MethodPost, "/sources/segment"},
		{http.MethodPost, "/sources/rudderstack"},
		{http.MethodGet, "/site/sign-in-providers/google/callback"},
		{http.MethodPost, "/mcp"},
		{http.MethodGet, "/api/contacts"},
		{http.MethodPost, "/oauth/register"},
		{http.MethodGet, "/oauth/authorize"},
		{http.MethodPost, "/oauth/token"},
		{http.MethodGet, "/.well-known/oauth-protected-resource"},
		{http.MethodGet, "/.well-known/oauth-protected-resource/mcp"},
		{http.MethodGet, "/.well-known/oauth-authorization-server"},
	} {
		assert.NotContains(t, unrouted, answer(permanent.method, permanent.path), "%s %s", permanent.method, permanent.path)
	}
}

// The rest answer an unknown token or key as a router does, or are pages of the app: their addresses are
// built from the endpoints and links that route them, which keep their paths.
func TestThePermanentLinksKeepTheirPaths(t *testing.T) {
	assert.Equal(t, "/c/token", paths.ShortLinkEndpoint.Link("token").String())
	assert.Equal(t, "/media/key", paths.MediaEndpoint.Link("key").String())
	assert.Equal(t, "/invitations/token", pagelinks.InvitationsToken("token").String())
	assert.Equal(t, "/join/token", pagelinks.JoinToken("token").String())
	assert.Equal(t, "/oauth/provider", pagelinks.OauthProvider().String())
}
