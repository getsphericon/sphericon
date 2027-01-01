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
	anchor := env.ExternalAnchor(t)

	info, err := anchor.MeGet(t.Context())

	require.NoError(t, err)
	assert.Equal(t, fixtures.AnchorTokenName, info.Name)
	assert.Equal(t, int64(fixtures.AnchorTokenID), testhelper.Key(info.ID))
}

func TestExternalAuthMeRequiresACredential(t *testing.T) {
	env := testhelper.Setup(t)
	nobody := env.ExternalAnonymous(t)

	_, err := nobody.MeGet(t.Context())

	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)
}

func TestExternalTokensOfADeletedWorkspaceAreRefused(t *testing.T) {
	env := testhelper.Setup(t)
	doomed := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.DoomedID, apitokens.ScopeContactsRead))

	_, err := doomed.MeGet(t.Context())

	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)
}

func TestExternalTokensOfARestoredWorkspaceWorkAgain(t *testing.T) {
	env := testhelper.Setup(t)
	doomed := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.DoomedID, apitokens.ScopeContactsRead))
	env.RestoreDoomed(t) // test writes: the restore is what lifts the refusal, and that is what the test checks

	_, err := doomed.MeGet(t.Context())

	require.NoError(t, err)
}

// sxTokens is an /api client of the SxTokens Workspace, whose four named tokens the list test reads: it
// calls with the Workspace's own anchor token.
func sxTokens(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.SxTokensAnchorPrefix, fixtures.SxTokensAnchorSecret))
}

// The list holds exactly the caller's Workspace's tokens, no other tenant's, ascending by id.
func TestExternalAuthTokensListIsWorkspaceScopedAndAscendingByID(t *testing.T) {
	env := testhelper.Setup(t)
	caller := sxTokens(t, env)
	params := externalapi.TokensListParams{PageSize: externalapi.NewOptInt32(100)}

	page, err := caller.TokensList(t.Context(), params)

	require.NoError(t, err)
	listed := lo.Map(page.Items, func(it externalapi.APITokenInfo, _ int) int64 { return testhelper.Key(it.ID) })
	assert.Equal(t,
		[]int64{fixtures.SxTokensAnchorID, fixtures.SxTokensProductionID, fixtures.SxTokensRevokedID, fixtures.SxTokensExpiredID},
		listed)
	assert.Equal(t, int32(1), page.TotalPages)
}

func TestExternalAuthTokensListNeedsTheTokensScope(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	_, err := reader.TokensList(t.Context(), externalapi.TokensListParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// The secret in the answer is the one the stored hash verifies, so it authenticates.
func TestExternalAuthTokensCreate(t *testing.T) {
	env := testhelper.Setup(t)
	anchor := env.ExternalAnchor(t)
	expires := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	form := &externalapi.CreateAPITokenInput{
		Name:      "ci",
		Scopes:    []externalapi.APITokenScope{externalapi.APITokenScopeContactsRead},
		ExpiresAt: externalapi.NewOptNilTimestamp(externalapi.Timestamp(expires)),
	}

	created, err := anchor.TokensCreate(t.Context(), form, externalapi.TokensCreateParams{})

	require.NoError(t, err)
	row, err := env.Unscoped.APIToken.Get(t.Context(), testhelper.Key(created.Response.TokenInfo.ID))
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.AcmeID), row.WorkspaceID)
	assert.Equal(t, "ci", row.Name)
	assert.Equal(t, []string{"contacts:read"}, row.Scopes)
	require.NotNil(t, row.ExpiresAt)
	assert.True(t, row.ExpiresAt.Equal(expires))
	minted := credentials.APIToken.Parse(created.Response.Token)
	require.NotNil(t, minted)
	assert.Equal(t, row.Prefix, minted.Prefix)
	assert.True(t, credentials.VerifySecret(minted.Secret, row.SecretHash))
}

func TestExternalAuthTokensCreateNeedsTheWriteScope(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeTokensRead)
	form := &externalapi.CreateAPITokenInput{Name: "by a reader"}

	_, err := reader.TokensCreate(t.Context(), form, externalapi.TokensCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	created, err := env.Unscoped.APIToken.Query().Where(apitoken.Name(string(form.Name))).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, created)
}

// Delete revokes rather than removes.
func TestExternalAuthTokensDelete(t *testing.T) {
	env := testhelper.Setup(t)
	anchor := env.ExternalAnchor(t)
	params := externalapi.TokensDeleteParams{TokenID: entityIDString(fixtures.ContractTokenID)}

	err := anchor.TokensDelete(t.Context(), params)

	require.NoError(t, err)
	revoked, err := env.Unscoped.APIToken.Get(t.Context(), fixtures.ContractTokenID)
	require.NoError(t, err)
	assert.NotNil(t, revoked.RevokedAt)
}

func TestExternalARevokedTokenNoLongerAuthenticates(t *testing.T) {
	env := testhelper.Setup(t)
	revoked := env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.RevokedTokenPrefix, fixtures.RevokedTokenSecret))

	_, err := revoked.ContactsList(t.Context(), externalapi.ContactsListParams{})

	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)
}

func TestExternalAuthTokensDeleteNeedsTheWriteScope(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeTokensRead)
	params := externalapi.TokensDeleteParams{TokenID: entityIDString(fixtures.ContractTokenID)}

	err := reader.TokensDelete(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	kept, err := env.Unscoped.APIToken.Get(t.Context(), fixtures.ContractTokenID)
	require.NoError(t, err)
	assert.Nil(t, kept.RevokedAt)
}

func TestExternalAuthTokensDeleteCannotTouchAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	anchor := env.ExternalAnchor(t)
	params := externalapi.TokensDeleteParams{TokenID: entityIDString(fixtures.TokenGlobexID)}

	err := anchor.TokensDelete(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	kept, err := env.Unscoped.APIToken.Get(t.Context(), fixtures.TokenGlobexID)
	require.NoError(t, err)
	assert.Nil(t, kept.RevokedAt)
}

// An already-revoked token is not found, as on /ui.
func TestExternalAuthTokensDeleteOfARevokedTokenIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	anchor := env.ExternalAnchor(t)
	params := externalapi.TokensDeleteParams{TokenID: entityIDString(fixtures.RevokedTokenID)}
	before := env.Unscoped.APIToken.GetX(t.Context(), fixtures.RevokedTokenID)

	err := anchor.TokensDelete(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	after := env.Unscoped.APIToken.GetX(t.Context(), fixtures.RevokedTokenID)
	assert.Equal(t, before.RevokedAt, after.RevokedAt)
}

// bootstrapSecret is the bootstrap token the tests of the bootstrap configure.
const bootstrapSecret = "bootstrap-secret"

func withBootstrapSecret() testhelper.Option {
	return testhelper.WithConfig(func(c *config.Config) { c.BootstrapToken = bootstrapSecret })
}

// bootstrapInput is the body of the first API token's creation.
func bootstrapInput() *externalapi.CreateAPITokenInput {
	return &externalapi.CreateAPITokenInput{Name: "first", Scopes: []externalapi.APITokenScope{externalapi.APITokenScopeTokensWrite}}
}

// Bootstrap has no caller token: it is gated by the configured bootstrap token and mints into the
// oldest Workspace (apitokens.Bootstrap).
func TestExternalInitialTokensCreate(t *testing.T) {
	env := testhelper.Setup(t, withBootstrapSecret())
	operator := env.ExternalWithBootstrapToken(t, bootstrapSecret)

	created, err := operator.InitialTokensCreate(t.Context(), bootstrapInput())

	require.NoError(t, err)
	row, err := env.Unscoped.APIToken.Get(t.Context(), testhelper.Key(created.Response.TokenInfo.ID))
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.AcmeID), row.WorkspaceID, "the oldest workspace")
	assert.Equal(t, "first", row.Name)
	assert.Equal(t, []string{"tokens:write"}, row.Scopes)
	minted := credentials.APIToken.Parse(created.Response.Token)
	require.NotNil(t, minted)
	assert.Equal(t, row.Prefix, minted.Prefix)
	assert.True(t, credentials.VerifySecret(minted.Secret, row.SecretHash))
}

func TestExternalInitialTokensCreateRefusesAnotherSecret(t *testing.T) {
	env := testhelper.Setup(t, withBootstrapSecret())
	stranger := env.ExternalWithBootstrapToken(t, "nope")

	_, err := stranger.InitialTokensCreate(t.Context(), bootstrapInput())

	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)
	minted, err := env.Unscoped.APIToken.Query().Where(apitoken.Name("first")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, minted)
}

// The bootstrap mints once, and only the right secret learns that it is spent.
//
// request sequence: the bootstrap token is used twice; no fixture row spends it, as that would spend it for every test.
func TestExternalInitialTokensCreateMintsOnce(t *testing.T) {
	for name, tt := range map[string]struct {
		secret string
		status int
		code   externalapi.ProblemCode
	}{
		"the right secret": {secret: bootstrapSecret, status: http.StatusConflict, code: externalapi.ProblemCodeBootstrapTokenSpent},
		"another secret":   {secret: "nope", status: http.StatusUnauthorized, code: externalapi.ProblemCodeUnauthorized},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, withBootstrapSecret())
			_, err := env.ExternalWithBootstrapToken(t, bootstrapSecret).InitialTokensCreate(t.Context(), bootstrapInput())
			require.NoError(t, err)

			_, err = env.ExternalWithBootstrapToken(t, tt.secret).InitialTokensCreate(t.Context(), bootstrapInput())

			problem := testhelper.ExternalRefusal(t, err, tt.status)
			assert.Equal(t, tt.code, problem.Code)
			minted, err := env.Unscoped.APIToken.Query().Where(apitoken.Name("first")).Select(apitoken.FieldName).Strings(t.Context())
			require.NoError(t, err)
			assert.Equal(t, []string{"first"}, minted)
		})
	}
}

// The test env configures no bootstrap token, so the bootstrap admits no one.
func TestExternalInitialTokensCreateDisabledWithoutConfiguredSecret(t *testing.T) {
	env := testhelper.Setup(t)
	stranger := env.ExternalWithBootstrapToken(t, "guess")

	_, err := stranger.InitialTokensCreate(t.Context(), bootstrapInput())

	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)
	minted, err := env.Unscoped.APIToken.Query().Where(apitoken.Name("first")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, minted)
}

func TestExternalAuthTokensCreateCannotGrantAScopeTheCallerLacks(t *testing.T) {
	env := testhelper.Setup(t)
	caller := env.ExternalScoped(t, apitokens.ScopeTokensWrite, apitokens.ScopeContactsRead)
	form := &externalapi.CreateAPITokenInput{
		Name:   "escalate",
		Scopes: []externalapi.APITokenScope{externalapi.APITokenScopeContactsRead, externalapi.APITokenScopeEmailsSend},
	}

	_, err := caller.TokensCreate(t.Context(), form, externalapi.TokensCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	minted, err := env.Unscoped.APIToken.Query().Where(apitoken.Name(string(form.Name))).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, minted, "a refused mint creates no token")
}

func TestExternalAuthTokensCreateRefusesABlankNameWith400(t *testing.T) {
	env := testhelper.Setup(t)
	anchor := env.ExternalAnchor(t)
	form := &externalapi.CreateAPITokenInput{Name: "   ", Scopes: []externalapi.APITokenScope{externalapi.APITokenScopeContactsRead}}
	before := env.Unscoped.APIToken.Query().Where(apitoken.WorkspaceID(fixtures.AcmeID)).IDsX(t.Context())

	_, err := anchor.TokensCreate(t.Context(), form, externalapi.TokensCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	after := env.Unscoped.APIToken.Query().Where(apitoken.WorkspaceID(fixtures.AcmeID)).IDsX(t.Context())
	assert.ElementsMatch(t, before, after)
}
