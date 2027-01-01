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
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// integrationIDs are the ids of the listed Integrations.
func integrationIDs(items []externalapi.IntegrationResource) []int64 {
	return lo.Map(items, func(it externalapi.IntegrationResource, _ int) int64 { return testhelper.Key(it.ID) })
}

// Metered's Integrations, ascending by id: no other Workspace's.
func TestExternalIntegrationsListIsScopedAndAscendingByID(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.MeteredID, apitokens.ScopeIntegrationsRead))

	list, err := reader.IntegrationsList(t.Context(), externalapi.IntegrationsListParams{})

	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.IntegrationMeteredDefaultID, fixtures.IntegrationMeteredSesID}, integrationIDs(list.Items))
	assert.Equal(t, fixtures.IntegrationMeteredDefaultName, list.Items[0].Name)
	assert.True(t, list.Items[0].IsDefault)
}

func TestExternalIntegrationsListNeedsTheReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.MeteredID, apitokens.ScopeContactsRead))

	_, err := reader.IntegrationsList(t.Context(), externalapi.IntegrationsListParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden, "integrations:read is required")
}

// The Provider limit is the Connection's (ADR 0327): the Connection carries what is set on it and
// what is enforced, the Integration through it carries none.
func TestExternalConnectionCarriesTheProviderLimitAndAnIntegrationNone(t *testing.T) {
	env := testhelper.Setup(t)
	reader := integrationsManager(t, env, fixtures.MeteredID)
	params := externalapi.ConnectionsGetParams{ConnectionID: entityIDString(fixtures.ConnectionMeteredSmtpID)}

	limited, err := reader.ConnectionsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilInt32(14), limited.Response.MaxPerSecond)
	assert.Equal(t, externalapi.NewNilInt32(50000), limited.Response.MaxPerDay)
	assert.Equal(t, int32(14), limited.Response.ProviderLimit.PerSecond.Limit.Or(0))
	assert.Equal(t, externalapi.ProviderLimitSourceManual, limited.Response.ProviderLimit.PerSecond.Source.Or(""))
	assert.Empty(t, limited.Response.ProviderLimit.Warnings)
}

func TestExternalConnectionWithNoProviderLimitWarns(t *testing.T) {
	env := testhelper.Setup(t)
	reader := integrationsManager(t, env, fixtures.MeteredID)
	params := externalapi.ConnectionsGetParams{ConnectionID: entityIDString(fixtures.ConnectionMeteredSesID)}

	unlimited, err := reader.ConnectionsGet(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, unlimited.Response.MaxPerSecond.Null)
	assert.True(t, unlimited.Response.ProviderLimit.PerSecond.Limit.Null)
	assert.Equal(t, []externalapi.ProviderLimitWarning{externalapi.ProviderLimitWarningUnlimited}, unlimited.Response.ProviderLimit.Warnings)
}

// A save of the limit moves it, and a limit omitted is kept as it was.
func TestExternalConnectionProviderLimitIsSet(t *testing.T) {
	env := testhelper.Setup(t)
	manager := integrationsManager(t, env, fixtures.MeteredID)
	form := &externalapi.UpdateConnectionInput{Name: "ses fixture account", MaxPerSecond: externalapi.NewOptNilMaxPerSecond(10)}
	params := externalapi.ConnectionsUpdateParams{ConnectionID: entityIDString(fixtures.ConnectionMeteredSesID), IfMatch: testhelper.ETag(1)}

	updated, err := manager.ConnectionsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilInt32(10), updated.Response.MaxPerSecond)
	assert.Equal(t, int32(10), updated.Response.ProviderLimit.PerSecond.Limit.Or(0))
	assert.Empty(t, updated.Response.ProviderLimit.Warnings)
	assert.True(t, updated.Response.MaxPerDay.Null, "a limit omitted is kept as it was")
	stored := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionMeteredSesID)
	assert.Equal(t, new(10), stored.MaxPerSecond)
}

func TestExternalConnectionProviderLimitIsClearedByNull(t *testing.T) {
	env := testhelper.Setup(t)
	manager := integrationsManager(t, env, fixtures.MeteredID)
	form := &externalapi.UpdateConnectionInput{Name: "smtp fixture account", MaxPerSecond: externalapi.OptNilMaxPerSecond{Set: true, Null: true}}
	params := externalapi.ConnectionsUpdateParams{ConnectionID: entityIDString(fixtures.ConnectionMeteredSmtpID), IfMatch: testhelper.ETag(1)}

	cleared, err := manager.ConnectionsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, cleared.Response.MaxPerSecond.Null)
	stored := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionMeteredSmtpID)
	assert.Nil(t, stored.MaxPerSecond)
	require.NotNil(t, stored.MaxPerDay, "a limit omitted is kept as it was")
	assert.Equal(t, 50000, *stored.MaxPerDay)
}

func TestExternalConnectionProviderLimitOfZeroIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	manager := integrationsManager(t, env, fixtures.MeteredID)
	form := &externalapi.UpdateConnectionInput{Name: "smtp fixture account", MaxPerSecond: externalapi.NewOptNilMaxPerSecond(0)}
	params := externalapi.ConnectionsUpdateParams{ConnectionID: entityIDString(fixtures.ConnectionMeteredSmtpID), IfMatch: testhelper.ETag(1)}

	_, err := manager.ConnectionsUpdate(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	stored := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionMeteredSmtpID)
	require.NotNil(t, stored.MaxPerSecond)
	assert.Equal(t, 14, *stored.MaxPerSecond)
	assert.Equal(t, int64(1), stored.Revision)
}

// Ascending by id, none skipped or repeated from page to page.
func TestExternalIntegrationsListIsPaginatedAndWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead)
	kept := env.Unscoped.Integration.Query().Where(integration.WorkspaceID(fixtures.AcmeID), integration.DiscardedAtIsNil()).Order(ent.Asc(integration.FieldID)).IDsX(t.Context())
	// an archived Integration is not listed
	require.NotContains(t, kept, fixtures.IntegrationAcmeArchivedID)
	require.NotContains(t, kept, fixtures.IntegrationAcmeInboxArchivedID)
	for name, tc := range map[string]struct {
		page, size int32
		want       []int64
	}{
		"the default page": {1, 25, kept[:min(len(kept), 25)]},
		"the second page":  {2, 2, kept[2:4]},
		"the third page":   {3, 2, kept[4:6]},
	} {
		t.Run(name, func(t *testing.T) {
			params := externalapi.IntegrationsListParams{Page: externalapi.NewOptInt32(tc.page), PageSize: externalapi.NewOptInt32(tc.size)}

			list, err := reader.IntegrationsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, integrationIDs(list.Items))
		})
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
	for _, needle := range []string{"AKIAEXAMPLE", "secretAccessKey", smtpSecret} {
		assert.NotContains(t, string(body), needle, "credentials never appear")
	}
}
