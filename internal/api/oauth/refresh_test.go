package oauth_test

import (
	"encoding/json"
	"maps"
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
	externalapi "github.com/getsphericon/sphericon/gen/external"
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
func agentConnectionOf(t *testing.T, env *testhelper.TestEnv, accessToken string) *ent.APIToken {
	t.Helper()
	parsed := credentials.APIToken.Parse(accessToken)
	require.NotNil(t, parsed, "an access token is an API token")
	row, err := env.Unscoped.APIToken.Query().Where(apitoken.Prefix(parsed.Prefix)).Only(t.Context())
	require.NoError(t, err)
	return row
}

// agentConnection is the fixture Agent connection with the id, as it is stored now.
func agentConnection(t *testing.T, env *testhelper.TestEnv, id int64) *ent.APIToken {
	t.Helper()
	return env.Unscoped.APIToken.GetX(t.Context(), id)
}

// The access tokens of the fixture Agent connections (fixtures/api_tokens.yml), as the client was issued
// them; their refresh tokens are fixtures.VehementOwnerRefreshToken and VehementMemberRefreshToken.
var (
	valsAgentConnection  = credentials.APIToken.Value(fixtures.VehementOwnerAgentConnectionPrefix, fixtures.VehementOwnerAgentConnectionSecret)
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

func TestAnAccessTokenIsRefusedOnceExpired(t *testing.T) {
	for name, tc := range map[string]struct {
		bearer  string
		refused bool
	}{
		"live":    {bearer: valsAgentConnection},
		"expired": {bearer: credentials.APIToken.Value(fixtures.ExpiredAgentConnectionPrefix, fixtures.ExpiredAgentConnectionSecret), refused: true},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			status := mcpStatus(t, env, tc.bearer)

			assert.Equal(t, tc.refused, status == http.StatusUnauthorized, status)
		})
	}
}

// The Agent connection keeps its row and prefix; its secret and its refresh token are new, and the old
// refresh token is kept, used, so a replay is recognised.
func TestRefreshRotatesTheTokenInPlace(t *testing.T) {
	env := testhelper.Setup(t)
	before := agentConnection(t, env, fixtures.VehementOwnerAgentConnectionID)
	form := refreshForm(fixtures.VehementOwnerRefreshToken)

	rec := exchange(t, env, form)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	second := decodeToken(t, rec)
	assert.Equal(t, 3600, second.ExpiresIn)
	assert.Equal(t, "contacts:read segments:read", second.Scope)
	assert.NotEqual(t, fixtures.VehementOwnerRefreshToken, second.RefreshToken)
	issued := credentials.APIToken.Parse(second.AccessToken)
	require.NotNil(t, issued)
	assert.Equal(t, before.Prefix, issued.Prefix, "the prefix stays")
	after := agentConnection(t, env, fixtures.VehementOwnerAgentConnectionID)
	assert.Nil(t, after.RevokedAt)
	assert.NotEqual(t, before.SecretHash, after.SecretHash, "the old secret is dead")
	assert.Equal(t, credentials.HashSecret(issued.Secret), after.SecretHash, "the new one works")
	spent, err := env.DB.OAuthRefreshToken.Query().
		Where(oauthrefreshtoken.ID(fixtures.VehementOwnerRefreshID), oauthrefreshtoken.UsedAtNotNil()).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, spent)
	made := env.Unscoped.OAuthRefreshToken.Query().
		Where(oauthrefreshtoken.TokenHash(credentials.HashSecret(second.RefreshToken))).OnlyX(t.Context())
	assert.Equal(t, int64(fixtures.VehementOwnerAgentConnectionID), made.APITokenID, "the returned refresh token works")
}

// The narrower grant is the connection's from then on: a later refresh cannot widen it (the
// narrowed grant below).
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
	made := env.Unscoped.OAuthRefreshToken.Query().
		Where(oauthrefreshtoken.TokenHash(credentials.HashSecret(narrowed.RefreshToken))).OnlyX(t.Context())
	assert.Equal(t, int64(fixtures.VehementOwnerAgentConnectionID), made.APITokenID, "the returned refresh token works")
}

// A refresh token rotated away and presented again may be stolen: the grant ends (ADR 0016).
func TestReusingARotatedRefreshTokenRevokesTheGrant(t *testing.T) {
	env := testhelper.Setup(t)
	form := refreshForm(fixtures.TrailheadUsedRefreshToken)

	rec := exchange(t, env, form)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	refusal := decodeToken(t, rec)
	assert.Equal(t, "invalid_grant", refusal.Error)
	row := agentConnection(t, env, fixtures.TrailheadOwnerAgentConnectionID)
	assert.NotNil(t, row.RevokedAt)
}

func TestRevokingAnAgentConnection(t *testing.T) {
	env := testhelper.Setup(t)
	val := env.SiteActor(t, fixtures.VehementOwnerValEmail)
	params := siteapi.SiteAgentConnectionsDeleteParams{
		WorkspaceID:       testhelper.EID[siteapi.EntityID](fixtures.VehementID),
		AgentConnectionID: testhelper.EID[siteapi.EntityID](fixtures.VehementOwnerAgentConnectionID),
	}

	// test writes: revoking the Agent connection is the operation under test
	err := val.SiteAgentConnectionsDelete(t.Context(), params)

	require.NoError(t, err)
	row := agentConnection(t, env, fixtures.VehementOwnerAgentConnectionID)
	assert.NotNil(t, row.RevokedAt)
}

// What the revocation of an Agent connection ends: the fixtures hold one already revoked, its secret
// and its refresh token unexpired.
func TestARevokedAgentConnectionsTokensAreRefused(t *testing.T) {
	revoked := credentials.APIToken.Value(fixtures.TrailheadRevokedAgentConnectionPrefix, fixtures.TrailheadRevokedAgentConnectionSecret)

	t.Run("on /mcp", func(t *testing.T) {
		env := testhelper.Setup(t)

		status := mcpStatus(t, env, revoked)

		assert.Equal(t, http.StatusUnauthorized, status)
	})
	t.Run("on /api", func(t *testing.T) {
		env := testhelper.Setup(t)

		_, err := env.ExternalOverMCP(t, revoked).ContactsList(t.Context(), externalapi.ContactsListParams{})

		testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)
	})
	t.Run("its refresh token", func(t *testing.T) {
		env := testhelper.Setup(t)
		form := refreshForm(fixtures.TrailheadRevokedRefreshToken)

		rec := exchange(t, env, form)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		refusal := decodeToken(t, rec)
		assert.Equal(t, "invalid_grant", refusal.Error)
	})
}

func TestRefreshRefusals(t *testing.T) {
	for name, tc := range map[string]struct {
		token string
		edit  url.Values
		want  string
	}{
		"unknown token":          {token: "nope", want: "invalid_grant"},
		"other client":           {token: fixtures.VehementOwnerRefreshToken, edit: url.Values{"client_id": {"someone-else"}}, want: "invalid_grant"},
		"another known client":   {token: fixtures.VehementOwnerRefreshToken, edit: url.Values{"client_id": {"native-client"}}, want: "invalid_grant"},
		"a grant with no client": {token: fixtures.NoClientRefreshToken, want: "invalid_grant"},
		"expired":                {token: fixtures.ExpiredRefreshToken, want: "invalid_grant"},
		"foreign resource":       {token: fixtures.VehementOwnerRefreshToken, edit: url.Values{"resource": {"https://elsewhere.example/mcp"}}, want: "invalid_target"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := refreshForm(tc.token)
			maps.Copy(form, tc.edit)
			unused := env.Unscoped.OAuthRefreshToken.Query().Where(oauthrefreshtoken.UsedAtIsNil()).Order(oauthrefreshtoken.ByID())
			before := unused.Clone().IDsX(t.Context())

			rec := exchange(t, env, form)

			assert.Equal(t, http.StatusBadRequest, rec.Code)
			refusal := decodeToken(t, rec)
			assert.Equal(t, tc.want, refusal.Error)
			after := unused.IDsX(t.Context())
			assert.Equal(t, before, after, "a refusal spends no token")
		})
	}
}

// A refresh never widens the grant, one that an earlier refresh narrowed included, and asking for more leaves
// the connection as it was.
func TestARefreshCannotWidenTheGrant(t *testing.T) {
	for name, tc := range map[string]struct {
		token      string
		connection int64
		scope      string
	}{
		"a scope never granted": {fixtures.VehementOwnerRefreshToken, fixtures.VehementOwnerAgentConnectionID, "contacts:read contacts:write"},
		"a scope narrowed away": {fixtures.TrailheadNarrowedRefreshToken, fixtures.TrailheadNarrowedAgentConnectionID, "contacts:read segments:read"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := refreshForm(tc.token)
			form.Set("scope", tc.scope)
			before := agentConnection(t, env, tc.connection)

			rec := exchange(t, env, form)

			assert.Equal(t, http.StatusBadRequest, rec.Code)
			refusal := decodeToken(t, rec)
			assert.Equal(t, "invalid_scope", refusal.Error)
			after := agentConnection(t, env, tc.connection)
			assert.Nil(t, after.RevokedAt)
			assert.Equal(t, before.SecretHash, after.SecretHash)
			assert.Equal(t, before.Scopes, after.Scopes)
			assert.Equal(t, before.ExpiresAt, after.ExpiresAt)
			unspent := env.Unscoped.OAuthRefreshToken.Query().
				Where(oauthrefreshtoken.TokenHash(credentials.HashSecret(tc.token)), oauthrefreshtoken.UsedAtIsNil()).ExistX(t.Context())
			assert.True(t, unspent, "a refusal spends no token")
		})
	}
}

// Deleting an OAuth client removes its refresh tokens: its Agent connections go with it, and a
// refresh token goes with its grant.
func TestDeletingAnOAuthClientRemovesItsRefreshTokens(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	ofVals := env.Unscoped.OAuthRefreshToken.Query().Where(oauthrefreshtoken.APITokenID(fixtures.VehementOwnerAgentConnectionID))
	require.True(t, ofVals.Clone().ExistX(ctx))

	// test writes: the delete of the client is the operation under test.
	require.NoError(t, env.Unscoped.OAuthClient.DeleteOneID(fixtures.FixtureConnectorID).Exec(ctx))

	left := ofVals.IDsX(ctx)
	assert.Empty(t, left)
}
