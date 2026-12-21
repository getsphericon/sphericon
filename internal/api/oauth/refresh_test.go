package oauth_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/oauthrefreshtoken"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	Scope        string `json:"scope"`
	Error        string `json:"error"`
}

func decodeToken(t *testing.T, rec *httptest.ResponseRecorder) tokenResponse {
	t.Helper()
	var tok tokenResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &tok), rec.Body.String())
	return tok
}

// agentConnectionOf is the Agent connection the access token was issued for.
func agentConnectionOf(t *testing.T, env *testhelper.TestEnv, accessToken string) *ent.ApiToken {
	t.Helper()
	parsed := credentials.APIToken.Parse(accessToken)
	require.NotNil(t, parsed, "an access token is an API token")
	row, err := env.Unscoped.ApiToken.Query().Where(apitoken.Prefix(parsed.Prefix)).Only(t.Context())
	require.NoError(t, err)
	return row
}

// agentConnection is the fixture Agent connection with the id, as it is stored now.
func agentConnection(t *testing.T, env *testhelper.TestEnv, id int64) *ent.ApiToken {
	t.Helper()
	return env.Unscoped.ApiToken.GetX(t.Context(), id)
}

// The access tokens of the fixture Agent connections (fixtures/api_tokens.yml), as the client was issued
// them; their refresh tokens are fixtures.VehementOwnerRefreshToken and VehementMemberRefreshToken.
var (
	valsAgentConnection  = credentials.APIToken.Value(fixtures.VehementOwnerAgentConnectionPrefix, fixtures.VehementOwnerAgentConnectionSecret)
	adasAgentConnection  = credentials.APIToken.Value(fixtures.VehementAdminAgentConnectionPrefix, fixtures.VehementAdminAgentConnectionSecret)
	melsAgentConnection  = credentials.APIToken.Value(fixtures.VehementMemberAgentConnectionPrefix, fixtures.VehementMemberAgentConnectionSecret)
	ritasAgentConnection = credentials.APIToken.Value(fixtures.UmbrellaRitaAgentConnectionPrefix, fixtures.UmbrellaRitaAgentConnectionSecret)
)

func refreshForm(refreshToken string) url.Values {
	return url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
		"client_id":     {fixtureClientID},
	}
}

// mcpStatus calls /mcp with a bearer and returns the HTTP status.
func mcpStatus(t *testing.T, env *testhelper.TestEnv, bearer string) int {
	t.Helper()
	return env.Serve(mcpRequest(t, bearer)).Code
}

// mcpRequest is a call of /mcp with a bearer.
func mcpRequest(t *testing.T, bearer string) *http.Request {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, testhelper.MCPEndpoint, strings.NewReader(`{}`))
	req.Header.Set("Authorization", "Bearer "+bearer)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	return req
}

func TestCodeExchangeIssuesAnExpiringTokenAndARefreshToken(t *testing.T) {
	env := testhelper.Setup(t)
	rec := exchange(t, env, tokenForm(fixtures.OAuthCodeFlow15Code))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	tok := decodeToken(t, rec)

	assert.Equal(t, 3600, tok.ExpiresIn)
	assert.NotEmpty(t, tok.RefreshToken)
	row := agentConnectionOf(t, env, tok.AccessToken)
	require.NotNil(t, row.ExpiresAt)
	assert.WithinDuration(t, row.CreatedAt.Add(time.Hour), *row.ExpiresAt, time.Minute)
	refresh, err := env.DB.OAuthRefreshToken.Query().Where(oauthrefreshtoken.APITokenID(row.ID)).Only(t.Context())
	require.NoError(t, err)
	assert.Nil(t, refresh.UsedAt)
	assert.NotEqual(t, tok.RefreshToken, refresh.TokenHash, "only the hash is stored")
}

func TestAnExpiredAccessTokenIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	live := mcpStatus(t, env, valsAgentConnection)
	require.NotEqual(t, http.StatusUnauthorized, live)

	expired := mcpStatus(t, env, credentials.APIToken.Value(fixtures.ExpiredAgentConnectionPrefix, fixtures.ExpiredAgentConnectionSecret))
	assert.Equal(t, http.StatusUnauthorized, expired)
}

func TestRefreshRotatesTheTokenInPlace(t *testing.T) {
	env := testhelper.Setup(t)
	before := agentConnection(t, env, fixtures.VehementOwnerAgentConnectionID)

	rec := exchange(t, env, refreshForm(fixtures.VehementOwnerRefreshToken))

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	second := decodeToken(t, rec)
	assert.Equal(t, 3600, second.ExpiresIn)
	assert.Equal(t, "contacts:read segments:read", second.Scope)
	assert.NotEqual(t, valsAgentConnection, second.AccessToken)
	assert.NotEqual(t, fixtures.VehementOwnerRefreshToken, second.RefreshToken)

	// The Agent connection keeps its row; the old secret is dead and the new one works.
	assert.True(t, strings.HasPrefix(second.AccessToken, "omtk_"+before.Prefix+"_"), "the prefix stays")
	after := agentConnection(t, env, fixtures.VehementOwnerAgentConnectionID)
	assert.Nil(t, after.RevokedAt)
	assert.NotEqual(t, before.SecretHash, after.SecretHash)
	oldStatus := mcpStatus(t, env, valsAgentConnection)
	assert.Equal(t, http.StatusUnauthorized, oldStatus)
	newStatus := mcpStatus(t, env, second.AccessToken)
	assert.NotEqual(t, http.StatusUnauthorized, newStatus)

	// The old refresh token is kept, used, so a replay is recognised.
	spent, err := env.DB.OAuthRefreshToken.Query().
		Where(oauthrefreshtoken.ID(fixtures.VehementOwnerRefreshID), oauthrefreshtoken.UsedAtNotNil()).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, spent)
}

func TestRefreshNarrowsTheGrantForGood(t *testing.T) {
	env := testhelper.Setup(t)
	form := refreshForm(fixtures.VehementOwnerRefreshToken)
	form.Set("scope", "segments:read")

	rec := exchange(t, env, form)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	narrowed := decodeToken(t, rec)
	assert.Equal(t, "segments:read", narrowed.Scope)
	row := agentConnection(t, env, fixtures.VehementOwnerAgentConnectionID)
	assert.Equal(t, []string{"segments:read"}, row.Scopes)

	// It cannot be widened back to the original scopes.
	wider := refreshForm(narrowed.RefreshToken)
	wider.Set("scope", "contacts:read segments:read")
	widened := exchange(t, env, wider)
	refusal := decodeToken(t, widened)
	assert.Equal(t, "invalid_scope", refusal.Error)
}

func TestReusingARotatedRefreshTokenRevokesTheGrant(t *testing.T) {
	env := testhelper.Setup(t)
	rotated := decodeToken(t, exchange(t, env, refreshForm(fixtures.VehementOwnerRefreshToken)))

	replay := exchange(t, env, refreshForm(fixtures.VehementOwnerRefreshToken))

	assert.Equal(t, http.StatusBadRequest, replay.Code)
	refusal := decodeToken(t, replay)
	assert.Equal(t, "invalid_grant", refusal.Error)
	row := agentConnection(t, env, fixtures.VehementOwnerAgentConnectionID)
	assert.NotNil(t, row.RevokedAt)
	status := mcpStatus(t, env, rotated.AccessToken)
	assert.Equal(t, http.StatusUnauthorized, status)
	newest := exchange(t, env, refreshForm(rotated.RefreshToken))
	assert.Equal(t, http.StatusBadRequest, newest.Code, "the newest refresh token died with the grant")
}

func TestRevokingTheAgentConnectionKillsItsRefreshToken(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: revoking the Agent connection is the operation whose kill of the refresh token the test checks
	err := env.SiteActor(t, fixtures.VehementOwnerValEmail).SiteAgentConnectionsDelete(t.Context(), siteapi.SiteAgentConnectionsDeleteParams{
		WorkspaceId:       testhelper.EID[siteapi.EntityId](fixtures.VehementID),
		AgentConnectionId: testhelper.EID[siteapi.EntityId](fixtures.VehementOwnerAgentConnectionID),
	})
	require.NoError(t, err)

	status := mcpStatus(t, env, valsAgentConnection)
	assert.Equal(t, http.StatusUnauthorized, status)
	rec := exchange(t, env, refreshForm(fixtures.VehementOwnerRefreshToken))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	refusal := decodeToken(t, rec)
	assert.Equal(t, "invalid_grant", refusal.Error)
}

func TestRefreshRefusals(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		form url.Values
		want string
	}{
		"unknown token": {refreshForm("nope"), "invalid_grant"},
		"other client": {func() url.Values {
			f := refreshForm(fixtures.VehementOwnerRefreshToken)
			f.Set("client_id", "someone-else")
			return f
		}(), "invalid_grant"},
		"a grant with no client": {refreshForm(fixtures.NoClientRefreshToken), "invalid_grant"},
		"wider scope": {func() url.Values {
			f := refreshForm(fixtures.VehementOwnerRefreshToken)
			f.Set("scope", "contacts:read contacts:write")
			return f
		}(), "invalid_scope"},
		"foreign resource": {func() url.Values {
			f := refreshForm(fixtures.VehementOwnerRefreshToken)
			f.Set("resource", "https://elsewhere.example/mcp")
			return f
		}(), "invalid_target"},
	} {
		t.Run(name, func(t *testing.T) {
			rec := exchange(t, env, tc.form)
			assert.Equal(t, http.StatusBadRequest, rec.Code)
			refusal := decodeToken(t, rec)
			assert.Equal(t, tc.want, refusal.Error)
		})
	}

	// None of the refusals spent the token.
	rec := exchange(t, env, refreshForm(fixtures.VehementOwnerRefreshToken))
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestAnExpiredRefreshTokenIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	rec := exchange(t, env, refreshForm(fixtures.ExpiredRefreshToken))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	refusal := decodeToken(t, rec)
	assert.Equal(t, "invalid_grant", refusal.Error)
}

// Deleting an OAuth client removes its refresh tokens: its Agent connections go with it, and a
// refresh token goes with its grant.
func TestDeletingAnOAuthClientRemovesItsRefreshTokens(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	before, err := env.Unscoped.OAuthRefreshToken.Query().Where(oauthrefreshtoken.APITokenID(fixtures.VehementOwnerAgentConnectionID)).Exist(ctx)
	require.NoError(t, err)
	require.True(t, before)

	// test writes: the delete of the client is the operation under test.
	require.NoError(t, env.Unscoped.OAuthClient.DeleteOneID(fixtures.FixtureConnectorID).Exec(ctx))

	after, err := env.Unscoped.OAuthRefreshToken.Query().Where(oauthrefreshtoken.APITokenID(fixtures.VehementOwnerAgentConnectionID)).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, after)
	rec := exchange(t, env, refreshForm(fixtures.VehementOwnerRefreshToken))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
