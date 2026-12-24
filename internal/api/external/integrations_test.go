package external_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestExternalIntegrationsListIsScopedAndAscendingByID(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	_, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.MeteredID, apitokens.ScopeContactsRead)).IntegrationsList(ctx, externalapi.IntegrationsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden, "integrations:read is required")

	list, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.MeteredID, apitokens.ScopeIntegrationsRead)).IntegrationsList(ctx, externalapi.IntegrationsListParams{})
	require.NoError(t, err)
	metered, err := env.DB.Scoped(fixtures.MeteredID).Integration().Query().Order(ent.Asc(integration.FieldID)).IDs(ctx)
	require.NoError(t, err)
	listed := lo.Map(list.Items, func(it externalapi.IntegrationResource, _ int) int64 { return testhelper.Key(it.ID) })
	require.Equal(t, metered, listed, "Metered's Integrations, ascending by id")
	for _, it := range list.Items {
		assert.NotEqual(t, fixtures.IntegrationGlobexName, it.Name, "Globex's Integrations are not visible")
	}

	def, found := lo.Find(list.Items, func(it externalapi.IntegrationResource) bool {
		return testhelper.Key(it.ID) == fixtures.IntegrationMeteredDefaultID
	})
	require.True(t, found, "the default Integration is listed")
	assert.Equal(t, entityIDString(fixtures.IntegrationMeteredDefaultID), def.ID)
	assert.Equal(t, fixtures.IntegrationMeteredDefaultName, def.Name)
	assert.True(t, def.IsDefault)
}

// The Provider limit is the Connection's (ADR 0327): the Connection carries what is set on it and
// what is enforced, the Integration through it carries none, and a save of the limit moves it.
func TestExternalConnectionCarriesTheProviderLimitAndAnIntegrationNone(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.MeteredID, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite))
	s := env.DB.Scoped(fixtures.MeteredID)
	connectionOf := func(integrationID int64) externalapi.ConnectionsGetParams {
		row, err := s.Integration().Get(ctx, integrationID)
		require.NoError(t, err)
		require.NotNil(t, row.ConnectionID)
		return externalapi.ConnectionsGetParams{ConnectionID: entityIDString(*row.ConnectionID)}
	}

	limited, err := c.ConnectionsGet(ctx, connectionOf(fixtures.IntegrationMeteredDefaultID))
	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilInt32(14), limited.Response.MaxPerSecond)
	assert.Equal(t, externalapi.NewNilInt32(50000), limited.Response.MaxPerDay)
	assert.Equal(t, int32(14), limited.Response.ProviderLimit.PerSecond.Limit.Or(0))
	assert.Equal(t, externalapi.ProviderLimitSourceManual, limited.Response.ProviderLimit.PerSecond.Source.Or(""))
	assert.Empty(t, limited.Response.ProviderLimit.Warnings)

	unlimited, err := c.ConnectionsGet(ctx, connectionOf(fixtures.IntegrationMeteredSesID))
	require.NoError(t, err)
	assert.True(t, unlimited.Response.MaxPerSecond.Null)
	assert.True(t, unlimited.Response.ProviderLimit.PerSecond.Limit.Null)
	assert.Equal(t, []externalapi.ProviderLimitWarning{externalapi.ProviderLimitWarningUnlimited}, unlimited.Response.ProviderLimit.Warnings)

	updated, err := c.ConnectionsUpdate(ctx, &externalapi.UpdateConnectionInput{
		Name:         unlimited.Response.Name,
		MaxPerSecond: externalapi.NewOptNilMaxPerSecond(10),
	}, externalapi.ConnectionsUpdateParams{ConnectionID: unlimited.Response.ID, IfMatch: testhelper.ETag(env.ConnectionRevision(ctx, t, testhelper.Key(unlimited.Response.ID)))})
	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilInt32(10), updated.Response.MaxPerSecond)
	assert.Equal(t, int32(10), updated.Response.ProviderLimit.PerSecond.Limit.Or(0))
	assert.Empty(t, updated.Response.ProviderLimit.Warnings)
	assert.True(t, updated.Response.MaxPerDay.Null, "a limit omitted is kept as it was")

	cleared, err := c.ConnectionsUpdate(ctx, &externalapi.UpdateConnectionInput{
		Name:         unlimited.Response.Name,
		MaxPerSecond: externalapi.OptNilMaxPerSecond{Set: true, Null: true},
	}, externalapi.ConnectionsUpdateParams{ConnectionID: unlimited.Response.ID, IfMatch: testhelper.ETag(env.ConnectionRevision(ctx, t, testhelper.Key(unlimited.Response.ID)))})
	require.NoError(t, err)
	assert.True(t, cleared.Response.MaxPerSecond.Null, "null clears it")

	_, err = c.ConnectionsUpdate(ctx, &externalapi.UpdateConnectionInput{
		Name:         unlimited.Response.Name,
		MaxPerSecond: externalapi.NewOptNilMaxPerSecond(0),
	}, externalapi.ConnectionsUpdateParams{ConnectionID: unlimited.Response.ID, IfMatch: testhelper.ETag(env.ConnectionRevision(ctx, t, testhelper.Key(unlimited.Response.ID)))})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

func TestExternalIntegrationsListIsPaginatedAndWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead)

	kept, err := env.DB.Scoped(fixtures.AcmeID).Integration().Query().Order(ent.Asc(integration.FieldID)).IDs(ctx)
	require.NoError(t, err)
	idsOf := func(items []externalapi.IntegrationResource) []int64 {
		return lo.Map(items, func(it externalapi.IntegrationResource, _ int) int64 { return testhelper.Key(it.ID) })
	}
	var paged []int64
	for page := int32(1); page <= narrow.Int32(len(kept)); page++ {
		got, err := c.IntegrationsList(ctx, externalapi.IntegrationsListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(1)})
		require.NoError(t, err)
		paged = append(paged, idsOf(got.Items)...)
	}
	assert.Equal(t, kept, paged, "ascending by id, none skipped or repeated")

	all, err := c.IntegrationsList(ctx, externalapi.IntegrationsListParams{})
	require.NoError(t, err)
	assert.Equal(t, kept[:min(len(kept), 25)], idsOf(all.Items))
	for _, it := range all.Items {
		assert.NotEqual(t, fixtures.IntegrationGlobexName, it.Name)
	}
}

// The resource carries the provider config redacted: the serialized response names no
// credential field and holds nothing of the stored secrets.
func TestExternalIntegrationsListRedactsSecrets(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	list, err := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead).IntegrationsList(ctx, externalapi.IntegrationsListParams{})
	require.NoError(t, err)
	body, err := json.Marshal(&list)
	require.NoError(t, err)

	var decoded struct {
		Items []map[string]any `json:"items"`
	}
	require.NoError(t, json.Unmarshal(body, &decoded))
	require.NotEmpty(t, decoded.Items)
	for _, item := range decoded.Items {
		for key := range item {
			assert.NotContains(t, []string{"configEncrypted", "secret", "password", "secretAccessKey"}, key)
		}
	}
	for _, row := range env.Unscoped.Integration.Query().AllX(ctx) {
		assert.NotContains(t, string(body), row.ConfigEncrypted, "the sealed config is not echoed")
	}
	for _, needle := range []string{"AKIAEXAMPLE", "secretAccessKey"} {
		assert.NotContains(t, string(body), needle, "credentials never appear")
	}
}
