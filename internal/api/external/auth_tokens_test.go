package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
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
	assert.Equal(t, fixtures.AnchorTokenName, info.Response.Name)
	assert.EqualValues(t, fixtures.AnchorTokenID, testhelper.Key(info.Response.ID))
}

func TestExternalAuthMeRequiresACredential(t *testing.T) {
	env := testhelper.Setup(t)
	_, err := env.ExternalAnonymous(t).AuthMeGet(t.Context())
	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)
}

func TestExternalTokensOfADeletedWorkspaceAreRefused(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.DeleteWorkspace(t, fixtures.AcmeID, time.Now())

	_, err := env.ExternalAnchor(t).AuthMeGet(ctx)
	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)

	env.Feed(t, func(tx *ent.Client) error {
		return tx.Workspace.UpdateOneID(fixtures.AcmeID).ClearDiscardedAt().Exec(ctx)
	})
	_, err = env.ExternalAnchor(t).AuthMeGet(ctx)
	require.NoError(t, err, "restored, the token works again")
}

func TestExternalAuthTokensListIsWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	list, err := env.ExternalAnchor(t).AuthTokensList(ctx, externalapi.AuthTokensListParams{})
	require.NoError(t, err)

	acme, err := env.DB.ApiToken.Query().Where(apitoken.WorkspaceID(fixtures.AcmeID)).IDs(ctx)
	require.NoError(t, err)
	want := lo.Map(acme, func(id int64, _ int) externalapi.EntityId { return entityIDString(id) })
	listed := lo.Map(list.Response.Items, func(it externalapi.ApiTokenInfo, _ int) externalapi.EntityId { return it.ID })
	assert.ElementsMatch(t, want, listed, "exactly the caller's workspace tokens")
	globex, err := env.DB.ApiToken.Query().Where(apitoken.WorkspaceID(fixtures.GlobexID)).All(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, globex)
	for _, it := range list.Response.Items {
		for _, g := range globex {
			assert.NotEqual(t, entityIDString(g.ID), it.ID, "another tenant's token leaked")
		}
	}

	_, err = env.ExternalScoped(t, apitokens.ScopeContactsRead).AuthTokensList(ctx, externalapi.AuthTokensListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestExternalAuthTokensListIsNewestFirst(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	list, err := env.ExternalAnchor(t).AuthTokensList(ctx, externalapi.AuthTokensListParams{})
	require.NoError(t, err)
	got := lo.Map(list.Response.Items, func(it externalapi.ApiTokenInfo, _ int) int64 { return testhelper.Key(it.ID) })

	want, err := env.DB.ApiToken.Query().
		Where(apitoken.WorkspaceID(fixtures.AcmeID)).
		Order(ent.Desc(apitoken.FieldCreatedAt), ent.Desc(apitoken.FieldID)).
		IDs(ctx)
	require.NoError(t, err)
	assert.Equal(t, want, got)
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

	row, err := env.DB.ApiToken.Get(ctx, testhelper.Key(created.Response.TokenInfo.ID))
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

	_, err := c.AuthTokensDelete(ctx, externalapi.AuthTokensDeleteParams{ID: victim})
	require.NoError(t, err)

	revoked, err := env.DB.ApiToken.Get(ctx, fixtures.ContractTokenID)
	require.NoError(t, err)
	assert.NotNil(t, revoked.RevokedAt, "delete revokes rather than removes")
	bearer := credentials.APIToken.Value(fixtures.ContractTokenPrefix, fixtures.ContractTokenSecret)
	_, err = env.ExternalWithToken(t, bearer).ContactsList(ctx, externalapi.ContactsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized, "a revoked token no longer authenticates")

	_, err = c.AuthTokensDelete(ctx, externalapi.AuthTokensDeleteParams{ID: testhelper.EID[externalapi.EntityId](999999)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	_, err = env.ExternalScoped(t, apitokens.ScopeTokensRead).AuthTokensDelete(ctx, externalapi.AuthTokensDeleteParams{ID: victim})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestExternalAuthTokensDeleteCannotTouchAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	_, err := env.ExternalAnchor(t).AuthTokensDelete(ctx, externalapi.AuthTokensDeleteParams{ID: entityIDString(fixtures.TokenGlobexID)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	still, err := env.DB.ApiToken.Get(ctx, fixtures.TokenGlobexID)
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
	row, err := env.DB.ApiToken.Get(ctx, testhelper.Key(created.Response.TokenInfo.ID))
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

	minted, err := env.DB.ApiToken.Query().Where(apitoken.Name("escalate")).All(ctx)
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

	_, err := c.AuthTokensDelete(ctx, externalapi.AuthTokensDeleteParams{ID: id})
	require.NoError(t, err)

	_, err = c.AuthTokensDelete(ctx, externalapi.AuthTokensDeleteParams{ID: id})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound, "an already-revoked token is not found, as on /site")
}
