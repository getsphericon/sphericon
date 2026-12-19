package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Provider the app has never heard of is described only by its manifest (ADR 0319).
func TestSiteCatalogServesAMadeUpSendingProviderFromItsManifest(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	catalog, err := actor.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
	})
	require.NoError(t, err)
	require.Equal(t, []string{testhelper.FixtureSendingProviderID}, providerCatalogIDs(catalog))
	entry := catalog[0]

	assert.Equal(t, siteapi.ProviderSendersPerAccountOne, entry.SendersPerAccount)
	assert.Equal(t, "workspace", entry.AccountNoun)
	assert.Equal(t, "workspaces", entry.AccountNounPlural)
	assert.False(t, entry.BuiltIn)
	assert.Equal(t, siteapi.ProviderSetupKindAccountSchema, entry.SetupKind)
	assert.Contains(t, entry.AccountSchema, `"apiKey"`)
	assert.ElementsMatch(t, []string{string(siteapi.ProviderCapabilityEmailSend), string(siteapi.ProviderCapabilitySmsSend), string(siteapi.ProviderCapabilityTelegramBot)}, lo.Keys(entry.UseSchemas))
	assert.Contains(t, entry.UseSchemas["emailSend"], `"x-identity":["from"]`)
	assert.Contains(t, entry.UseSchemas["telegramBot"], `"chat"`)
	assert.Equal(t, []string{"fixture-hook"}, lo.Map(entry.InboundAdapters, func(a siteapi.SiteProviderInboundAdapter, _ int) string { return a.Name }))
	assert.Equal(t, "hmac-sha256", entry.InboundAdapters[0].SigningScheme)
	assert.Contains(t, entry.InboundAdapters[0].SecretSchema, `"secret"`)
}
