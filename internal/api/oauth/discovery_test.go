package oauth_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func appURL(t *testing.T) string {
	t.Helper()
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	return cfg.AppURL.String()
}

func getJSON(t *testing.T, env *testhelper.TestEnv, path string) map[string]any {
	t.Helper()
	rec := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var doc map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &doc))
	return doc
}

const splitMCPURL = "https://mcp.sphericon.example"

func TestMCPChallengePointsAtProtectedResourceMetadata(t *testing.T) {
	for name, auth := range map[string][]string{
		"no token":      nil,
		"unknown token": {"Bearer omtk_deadbeef_invalidsecret"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, testhelper.MCPEndpoint, strings.NewReader(`{}`))
			req.Header["Authorization"] = auth
			rec := env.Serve(req)

			assert.Equal(t, http.StatusUnauthorized, rec.Code)
			base := appURL(t)
			assert.Contains(t, rec.Header().Get("WWW-Authenticate"),
				`resource_metadata="`+base+`/.well-known/oauth-protected-resource/mcp"`)
		})
	}
}

var protectedResourcePaths = []string{
	"/.well-known/oauth-protected-resource/mcp",
	"/.well-known/oauth-protected-resource",
}

const authorizationServerPath = "/.well-known/oauth-authorization-server"

func TestProtectedResourceMetadata(t *testing.T) {
	base := appURL(t)
	for _, path := range protectedResourcePaths {
		t.Run(path, func(t *testing.T) {
			env := testhelper.Setup(t)

			prm := getJSON(t, env, path)

			assert.Equal(t, applink.At(paths.MCP).On(origin.Origin(base)), prm["resource"])
			assert.Equal(t, []any{base}, prm["authorization_servers"])
		})
	}
}

func TestAuthorizationServerMetadata(t *testing.T) {
	env := testhelper.Setup(t)
	base := appURL(t)

	as := getJSON(t, env, authorizationServerPath)

	assert.Equal(t, base, as["issuer"])
	assert.Equal(t, applink.At(paths.OAuth, "authorize").On(origin.Origin(base)), as["authorization_endpoint"])
	assert.Equal(t, applink.At(paths.OAuth, "token").On(origin.Origin(base)), as["token_endpoint"])
	assert.Equal(t, applink.At(paths.OAuth, "register").On(origin.Origin(base)), as["registration_endpoint"])
	assert.Equal(t, []any{"code"}, as["response_types_supported"])
	assert.Equal(t, []any{"authorization_code", "refresh_token"}, as["grant_types_supported"])
	assert.Equal(t, []any{"S256"}, as["code_challenge_methods_supported"])
	assert.Equal(t, []any{"none"}, as["token_endpoint_auth_methods_supported"])
	assert.Equal(t, true, as["authorization_response_iss_parameter_supported"])
}

func TestSplitHostProtectedResourceMetadata(t *testing.T) {
	issuer := appURL(t)
	for _, path := range protectedResourcePaths {
		t.Run(path, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.MCPURL = splitMCPURL }))

			prm := getJSON(t, env, path)

			assert.Equal(t, applink.At(paths.MCP).On(splitMCPURL), prm["resource"])
			assert.Equal(t, []any{issuer}, prm["authorization_servers"])
		})
	}
}

func TestSplitHostAuthorizationServerMetadata(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.MCPURL = splitMCPURL }))
	issuer := appURL(t)

	as := getJSON(t, env, authorizationServerPath)

	assert.Equal(t, issuer, as["issuer"])
	assert.Equal(t, applink.At(paths.OAuth, "authorize").On(origin.Origin(issuer)), as["authorization_endpoint"])
	assert.Equal(t, applink.At(paths.OAuth, "token").On(origin.Origin(issuer)), as["token_endpoint"])
}

func TestSplitHostChallengeNamesTheMCPHost(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.MCPURL = splitMCPURL }))

	rec := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodPost, testhelper.MCPEndpoint, strings.NewReader(`{}`)))

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Contains(t, rec.Header().Get("WWW-Authenticate"),
		`resource_metadata="`+splitMCPURL+`/.well-known/oauth-protected-resource/mcp"`)
}
