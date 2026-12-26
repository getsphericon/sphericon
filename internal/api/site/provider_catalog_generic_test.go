package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Provider the app has never heard of is described only by its manifest (ADR 0319).
func TestSiteCatalogServesAMadeUpSendingProviderFromItsManifest(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	catalog, err := actor.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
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
	assert.ElementsMatch(t, []string{string(siteapi.ProviderCapabilityEmailSend), string(siteapi.ProviderCapabilitySMSSend), string(siteapi.ProviderCapabilityTelegramBot)}, lo.Keys(entry.UseSchemas))
	assert.Contains(t, entry.UseSchemas["emailSend"], `"x-identity":["from"]`)
	assert.Contains(t, entry.UseSchemas["telegramBot"], `"chat"`)
	assert.Equal(t, []string{"fixture-hook"}, lo.Map(entry.InboundAdapters, func(a siteapi.SiteProviderInboundAdapter, _ int) string { return a.Name }))
	assert.Equal(t, "hmac-sha256", entry.InboundAdapters[0].SigningScheme)
	assert.Contains(t, entry.InboundAdapters[0].SecretSchema, `"secret"`)
}

// The permission that reads the send quota is the Provider's word for it, from its manifest.
func TestSiteCatalogNamesTheSendQuotaPermissionOfTheManifest(t *testing.T) {
	naming := testhelper.FixtureSendingManifest()
	naming.SendQuotaPermission = "read-quota"
	silent := proto.CloneOf(naming)
	silent.ProviderId, silent.SendQuotaPermission = "fixture-quiet", ""

	env := testhelper.Setup(t, testhelper.WithProviderExecutor(remoteCatalog(t, []*integrationv1.ProviderManifest{naming, silent})))
	catalog, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
	})
	require.NoError(t, err)
	permissions := lo.SliceToMap(catalog, func(entry siteapi.SiteProviderCatalogEntry) (string, siteapi.OptString) {
		return entry.ProviderID, entry.SendQuotaPermission
	})

	assert.Equal(t, map[string]siteapi.OptString{
		testhelper.FixtureSendingProviderID: siteapi.NewOptString("read-quota"),
		"fixture-quiet":                     {},
	}, permissions)
}

// The steps of an account's setup come from the Channel, the Capabilities and the Inbound adapters
// of its Provider, never from its id (ADR 0319).
func TestSiteCatalogSetupStepsComeFromChannelsCapabilitiesAndInboundAdapters(t *testing.T) {
	withAdapter := testhelper.FixtureSendingManifest()
	withoutAdapter := proto.CloneOf(withAdapter)
	withoutAdapter.ProviderId, withoutAdapter.InboundAdapters = "fixture-quiet", nil
	telegramOnly := proto.CloneOf(withoutAdapter)
	telegramOnly.ProviderId = "fixture-bot"
	telegramOnly.Capabilities = []integrationv1.Capability{integrationv1.Capability_CAPABILITY_TELEGRAM_BOT}

	env := testhelper.Setup(t, testhelper.WithProviderExecutor(remoteCatalog(t, []*integrationv1.ProviderManifest{withAdapter, withoutAdapter, telegramOnly})))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	catalog, err := actor.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
	})
	require.NoError(t, err)
	steps := lo.SliceToMap(catalog, func(entry siteapi.SiteProviderCatalogEntry) (string, []siteapi.ProviderSetupStep) {
		return entry.ProviderID, entry.SetupSteps
	})

	assert.Equal(t, []siteapi.ProviderSetupStep{
		siteapi.ProviderSetupStepSendingDomain, siteapi.ProviderSetupStepDeliveryNotifications, siteapi.ProviderSetupStepBusinessDetails,
	}, steps[testhelper.FixtureSendingProviderID])
	assert.Equal(t, []siteapi.ProviderSetupStep{
		siteapi.ProviderSetupStepSendingDomain, siteapi.ProviderSetupStepBusinessDetails,
	}, steps["fixture-quiet"], "without an Inbound adapter there is no delivery notifications step")
	assert.Empty(t, steps["fixture-bot"], "a Provider that sends no email has no email steps")
	for _, entry := range catalog {
		assert.Equal(t, siteapi.ProviderSetupAccountSchema, entry.Setup, "setup names no Provider: %s", entry.ProviderID)
	}
}

func TestSiteTelegramSenderUsesTheAccountIdentityOfAnotherProvider(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	provider := testhelper.FixtureSendingProviderID
	// test writes: connecting the unfamiliar Provider must derive its declared identity from the account.
	account, err := actor.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		Name: "Shop bulletin", ProviderID: provider, Authorization: siteapi.ConnectionSettings{"apiKey": "example-key"},
		Sender: firstSenderOf(provider, siteapi.IntegrationChannelTelegram, siteapi.SiteSenderValues{"chat": "wrong_value"}),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)

	sender := senderOfAccount(t.Context(), t, actor, workspace, account.ID)
	cfg, ok := sender.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	assert.Equal(t, "shop_bulletin", cfg.Address)
	assert.Equal(t, "shop_bulletin", cfg.Values["chat"])
}
