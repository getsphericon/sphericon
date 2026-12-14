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
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

func TestExternalIntegrationsListReportsProviderLimitAndUsage(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	_, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.MeteredID, apitokens.ScopeContactsRead)).IntegrationsList(ctx, externalapi.IntegrationsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden, "integrations:read is required")

	list, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.MeteredID, apitokens.ScopeIntegrationsRead)).IntegrationsList(ctx, externalapi.IntegrationsListParams{})
	require.NoError(t, err)
	metered, err := env.DB.Scoped(fixtures.MeteredID).Integration().Query().Order(ent.Desc(integration.FieldCreatedAt), ent.Desc(integration.FieldID)).IDs(ctx)
	require.NoError(t, err)
	listed := lo.Map(list.Items, func(it externalapi.IntegrationResource, _ int) int64 { return testhelper.Key(it.ID) })
	require.Equal(t, metered, listed, "Metered's Integrations, newest first")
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
	assert.Equal(t, int32(14), def.ProviderLimit.PerSecond.Limit.Or(0))
	assert.Equal(t, externalapi.ProviderLimitSourceManual, def.ProviderLimit.PerSecond.Source.Or(""))
	assert.Equal(t, int32(50000), def.ProviderLimit.PerDay.Limit.Or(0))
	assert.Empty(t, def.ProviderLimit.Warnings)

	ses, found := lo.Find(list.Items, func(it externalapi.IntegrationResource) bool {
		return testhelper.Key(it.ID) == fixtures.IntegrationMeteredSesID
	})
	require.True(t, found, "the SES Integration is listed")
	assert.True(t, ses.ProviderLimit.PerSecond.Limit.Null)
	assert.True(t, ses.ProviderLimit.PerSecond.Source.Null)
	assert.Equal(t, []externalapi.ProviderLimitWarning{externalapi.ProviderLimitWarningUnlimited}, ses.ProviderLimit.Warnings)
}

// Each Integration reports its own sends of the last 24 hours: Quota sent two through its default
// one inside the window, a third before it, and one through its SES one.
func TestExternalIntegrationsListReportsTheSendsOfEachIntegrationOfTheLast24Hours(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.QuotaID, apitokens.ScopeIntegrationsRead))

	list, err := c.IntegrationsList(t.Context(), externalapi.IntegrationsListParams{})
	require.NoError(t, err)

	sent := map[int64]int32{}
	for _, it := range list.Items {
		sent[testhelper.Key(it.ID)] = it.ProviderLimit.SentLast24h
	}
	assert.Equal(t, int32(2), sent[fixtures.IntegrationQuotaDefaultID], "two sends in the last 24 hours; the third is older")
	assert.Equal(t, int32(1), sent[fixtures.IntegrationQuotaSesID])
}

func TestExternalIntegrationsListIsPaginatedAndWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead)

	acme, err := env.DB.Scoped(fixtures.AcmeID).Integration().Query().
		Order(ent.Desc(integration.FieldCreatedAt), ent.Desc(integration.FieldID)).IDs(ctx)
	require.NoError(t, err)
	pages := cursorPages(t, func(cursor externalapi.OptString) (*externalapi.IntegrationList, error) {
		return c.IntegrationsList(ctx, externalapi.IntegrationsListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(1)})
	})
	paged := lo.Map(lo.Flatten(pages), func(it externalapi.IntegrationResource, _ int) int64 { return testhelper.Key(it.ID) })
	pagedIDs := lo.Map(pages, func(p []externalapi.IntegrationResource, _ int) []int64 {
		return lo.Map(p, func(it externalapi.IntegrationResource, _ int) int64 { return testhelper.Key(it.ID) })
	})
	assert.Equal(t, lo.Chunk(acme, 1), pagedIDs, "one Integration a page")
	assert.Equal(t, acme, paged, "newest first, none skipped or repeated")

	all, err := c.IntegrationsList(ctx, externalapi.IntegrationsListParams{})
	require.NoError(t, err)
	kept, err := env.DB.Scoped(fixtures.AcmeID).Integration().Query().Where(integration.ProviderIn(providers.SMTP, providers.SES, providers.Telegram, providers.Twilio)).Order(ent.Desc(integration.FieldCreatedAt), ent.Desc(integration.FieldID)).IDs(ctx)
	require.NoError(t, err)
	allIDs := lo.Map(all.Items, func(it externalapi.IntegrationResource, _ int) int64 { return testhelper.Key(it.ID) })
	assert.Equal(t, kept, allIDs)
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
	for _, needle := range []string{"AKIAEXAMPLE", "secretAccessKey", "password"} {
		assert.NotContains(t, string(body), needle, "credentials never appear")
	}
}

// An SES-compatible service needs both Provider limit values on /api too (ADR 0067).
func TestExternalIntegrationsSesCompatibleRequiresTheProviderLimit(t *testing.T) {
	env := testhelper.Setup(t)
	_, err := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite).IntegrationsCreate(t.Context(), &externalapi.CreateIntegrationInput{
		Name:         "Custom SES",
		MaxPerSecond: externalapi.NewOptNilMaxPerSecond(1),
		Config: externalapi.CreateIntegrationConfigInput{
			OneOf: externalapi.NewCreateSesCompatibleConfigInputCreateIntegrationConfigInputSum(externalapi.CreateSesCompatibleConfigInput{
				Kind: externalapi.CreateSesCompatibleConfigInputKindSesCompatible, Region: "ru-central1", AccessKeyId: "AKIA1234",
				SecretAccessKey: "secret", From: "noreply@acme.test",
				Endpoint: "https://email.example.com",
			}),
		},
	}, externalapi.IntegrationsCreateParams{})
	problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/maxPerDay")
	assert.NotContains(t, testhelper.FieldDetails(problem.Errors), "/maxPerSecond")
}
