package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/apitoken"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestExternalAuthMeDescribesTheCallingToken(t *testing.T) {
	env := testhelper.Setup(t)
	info, err := env.ExternalAnchor(t).AuthMeGet(t.Context())
	require.NoError(t, err)
	assert.Equal(t, fixtures.AnchorTokenName, info.Name)
	assert.EqualValues(t, fixtures.AnchorTokenID, testhelper.Key(info.ID))
}

func TestExternalAuthMeRequiresACredential(t *testing.T) {
	env := testhelper.Setup(t)
	_, err := env.ExternalAnonymous(t).AuthMeGet(t.Context())
	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)
}

func TestExternalTokensOfADeletedWorkspaceAreRefused(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	doomed := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.DoomedID, apitokens.ScopeContactsRead))

	_, err := doomed.AuthMeGet(ctx)
	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)

	env.RestoreDoomed(t) // test writes: the restore is what lifts the refusal, and that is what the test checks
	_, err = doomed.AuthMeGet(ctx)
	require.NoError(t, err, "restored, the token works again")
}

// sxTokens is an /api client of the SxTokens Workspace, whose four named tokens the list tests read: it
// calls with the Workspace's own anchor token.
func sxTokens(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.SxTokensAnchorPrefix, fixtures.SxTokensAnchorSecret))
}

// tokenIDs are the ids of the listed tokens.
func tokenIDs(items []externalapi.ApiTokenInfo) []int64 {
	return lo.Map(items, func(it externalapi.ApiTokenInfo, _ int) int64 { return testhelper.Key(it.ID) })
}

// allTokens lists every page of the tokens the client may read.
func allTokens(t *testing.T, c *externalapi.Client) []externalapi.ApiTokenInfo {
	t.Helper()
	var items []externalapi.ApiTokenInfo
	params := externalapi.AuthTokensListParams{Limit: externalapi.NewOptInt32(100)}
	for {
		page, err := c.AuthTokensList(t.Context(), params)
		require.NoError(t, err)
		items = append(items, page.Items...)
		if page.NextCursor.Null {
			return items
		}
		params.Cursor = externalapi.NewOptString(page.NextCursor.Value)
	}
}

func TestExternalAuthTokensListIsWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	listed := allTokens(t, sxTokens(t, env))

	assert.ElementsMatch(t,
		[]int64{fixtures.SxTokensAnchorID, fixtures.SxTokensProductionID, fixtures.SxTokensRevokedID, fixtures.SxTokensExpiredID},
		tokenIDs(listed), "exactly the caller's workspace tokens")
	globex, err := env.Unscoped.ApiToken.Query().Where(apitoken.WorkspaceID(fixtures.GlobexID)).All(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, globex)
	for _, it := range listed {
		for _, g := range globex {
			assert.NotEqual(t, entityIDString(g.ID), it.ID, "another tenant's token leaked")
		}
	}

	_, err = env.ExternalScoped(t, apitokens.ScopeContactsRead).AuthTokensList(ctx, externalapi.AuthTokensListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestExternalAuthTokensListIsNewestFirst(t *testing.T) {
	env := testhelper.Setup(t)

	listed := allTokens(t, sxTokens(t, env))

	assert.Equal(t,
		[]int64{fixtures.SxTokensExpiredID, fixtures.SxTokensProductionID, fixtures.SxTokensRevokedID, fixtures.SxTokensAnchorID},
		tokenIDs(listed))
}

func TestExternalAuthTokensCreate(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalAnchor(t)

	expires := time.Now().Add(24 * time.Hour).UTC().Truncate(time.Second)
	created, err := c.AuthTokensCreate(ctx, &externalapi.CreateApiTokenInput{
		Name:      "ci",
		Scopes:    []externalapi.ApiTokenScope{externalapi.ApiTokenScopeContactsRead},
		ExpiresAt: externalapi.NewOptNilTimestamp(externalapi.Timestamp(expires)),
	}, externalapi.AuthTokensCreateParams{})
	require.NoError(t, err)
	assert.NotEmpty(t, created.Response.Token)

	row, err := env.Unscoped.ApiToken.Get(ctx, testhelper.Key(created.Response.TokenInfo.ID))
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.AcmeID, row.WorkspaceID)
	assert.Equal(t, []string{"contacts:read"}, row.Scopes)
	require.NotNil(t, row.ExpiresAt)
	assert.True(t, row.ExpiresAt.Equal(expires))

	// The minted secret authenticates, within its scope only.
	minted := env.ExternalWithToken(t, created.Response.Token)
	_, err = minted.ContactsList(ctx, externalapi.ContactsListParams{})
	require.NoError(t, err)
	_, err = minted.ContactsCreate(ctx, &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress("x@example.com")}, externalapi.ContactsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	_, err = env.ExternalScoped(t, apitokens.ScopeTokensRead).AuthTokensCreate(ctx, &externalapi.CreateApiTokenInput{Name: "n"}, externalapi.AuthTokensCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestExternalAuthTokensDelete(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalAnchor(t)
	victim := entityIDString(fixtures.ContractTokenID)

	err := c.AuthTokensDelete(ctx, externalapi.AuthTokensDeleteParams{TokenId: victim})
	require.NoError(t, err)

	revoked, err := env.Unscoped.ApiToken.Get(ctx, fixtures.ContractTokenID)
	require.NoError(t, err)
	assert.NotNil(t, revoked.RevokedAt, "delete revokes rather than removes")
	bearer := credentials.APIToken.Value(fixtures.ContractTokenPrefix, fixtures.ContractTokenSecret)
	_, err = env.ExternalWithToken(t, bearer).ContactsList(ctx, externalapi.ContactsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized, "a revoked token no longer authenticates")

	err = c.AuthTokensDelete(ctx, externalapi.AuthTokensDeleteParams{TokenId: testhelper.EID[externalapi.EntityId](999999)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	err = env.ExternalScoped(t, apitokens.ScopeTokensRead).AuthTokensDelete(ctx, externalapi.AuthTokensDeleteParams{TokenId: victim})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestExternalAuthTokensDeleteCannotTouchAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := env.ExternalAnchor(t).AuthTokensDelete(ctx, externalapi.AuthTokensDeleteParams{TokenId: entityIDString(fixtures.TokenGlobexID)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	still, err := env.Unscoped.ApiToken.Get(ctx, fixtures.TokenGlobexID)
	require.NoError(t, err)
	assert.Nil(t, still.RevokedAt)
}

// Bootstrap has no caller token: it is gated by the configured bootstrap token and mints into the
// oldest Workspace (apitokens.Module.Bootstrap).
func TestExternalAuthTokensBootstrap(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.BootstrapToken = "bootstrap-secret" }))
	ctx := t.Context()
	c := env.ExternalAnonymous(t)
	in := &externalapi.CreateApiTokenInput{Name: "first", Scopes: []externalapi.ApiTokenScope{externalapi.ApiTokenScopeTokensWrite}}

	_, err := c.AuthTokensBootstrap(ctx, in, externalapi.AuthTokensBootstrapParams{XBootstrapToken: "nope"})
	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)

	created, err := c.AuthTokensBootstrap(ctx, in, externalapi.AuthTokensBootstrapParams{XBootstrapToken: "bootstrap-secret"})
	require.NoError(t, err)
	row, err := env.Unscoped.ApiToken.Get(ctx, testhelper.Key(created.Response.TokenInfo.ID))
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.AcmeID, row.WorkspaceID, "the oldest workspace")
	assert.Equal(t, []string{"tokens:write"}, row.Scopes)
}

// The test env configures no bootstrap token, so the bootstrap admits no one.
func TestExternalAuthTokensBootstrapDisabledWithoutConfiguredSecret(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.ExternalAnonymous(t).AuthTokensBootstrap(t.Context(), &externalapi.CreateApiTokenInput{Name: "first"},
		externalapi.AuthTokensBootstrapParams{XBootstrapToken: "guess"})

	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)
}

func TestExternalAuthTokensCreateCannotGrantAScopeTheCallerLacks(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeTokensWrite, apitokens.ScopeContactsRead)

	_, err := c.AuthTokensCreate(ctx, &externalapi.CreateApiTokenInput{
		Name:   "escalate",
		Scopes: []externalapi.ApiTokenScope{externalapi.ApiTokenScopeContactsRead, externalapi.ApiTokenScopeEmailsSend},
	}, externalapi.AuthTokensCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	minted, err := env.Unscoped.ApiToken.Query().Where(apitoken.Name("escalate")).All(ctx)
	require.NoError(t, err)
	assert.Empty(t, minted, "a refused mint creates no token")
}

func TestExternalAuthTokensCreateRefusesABlankNameWith400(t *testing.T) {
	env := testhelper.Setup(t)
	_, err := env.ExternalAnchor(t).AuthTokensCreate(t.Context(), &externalapi.CreateApiTokenInput{
		Name:   "   ",
		Scopes: []externalapi.ApiTokenScope{externalapi.ApiTokenScopeContactsRead},
	}, externalapi.AuthTokensCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

func TestExternalAuthTokensDeleteTwiceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalAnchor(t)
	id := entityIDString(fixtures.ContractTokenID)

	err := c.AuthTokensDelete(ctx, externalapi.AuthTokensDeleteParams{TokenId: id})
	require.NoError(t, err)

	err = c.AuthTokensDelete(ctx, externalapi.AuthTokensDeleteParams{TokenId: id})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound, "an already-revoked token is not found, as on /site")
}
