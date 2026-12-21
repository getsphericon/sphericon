package site_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/suppression"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Provider the app has never heard of, registered only through its manifest in a fresh executor
// registry, goes through the whole flow of Settings -> Sending providers over HTTP (ADR 0319, spec
// #3315): the catalog, an account with its first sender, a refusal at a field path, adding and
// changing a sender, a warning as a code with its property, the setup steps, the connection check,
// a callback through its Inbound adapter, and a Built-in provider with no Connection that the
// auto-default skips. The names of both Providers appear only in the test helper's fixture.
func TestSiteSendingProviderFlowOfAMadeUpProvider(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureProvidersExecutor(t)))
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityID](fixtures.InitechID)
	senders := func() []siteapi.SiteIntegrationResource {
		rows, err := owner.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceID: workspace})
		require.NoError(t, err)
		return rows
	}

	t.Run("the catalog serves both Providers from their manifests", func(t *testing.T) {
		catalog, err := owner.SiteConnectionsCatalog(ctx, siteapi.SiteConnectionsCatalogParams{WorkspaceID: workspace})
		require.NoError(t, err)
		sending, ok := lo.Find(catalog, func(e siteapi.SiteProviderCatalogEntry) bool {
			return e.ProviderID == testhelper.FixtureSendingProviderID
		})
		require.True(t, ok)
		assert.Equal(t, siteapi.ProviderSendersPerAccountOne, sending.SendersPerAccount)
		assert.Equal(t, "workspace", sending.AccountNoun)
		assert.False(t, sending.BuiltIn)
		assert.Equal(t, []siteapi.ProviderSetupStep{
			siteapi.ProviderSetupStepSendingDomain, siteapi.ProviderSetupStepDeliveryNotifications, siteapi.ProviderSetupStepBusinessDetails,
		}, sending.SetupSteps, "setup steps come from the Channel, Capabilities and Inbound adapters")
		builtIn, ok := lo.Find(catalog, func(e siteapi.SiteProviderCatalogEntry) bool {
			return e.ProviderID == testhelper.FixtureBuiltInProviderID
		})
		require.True(t, ok)
		assert.True(t, builtIn.BuiltIn)
	})

	t.Run("a Built-in provider's sender has no Connection and is not made the default", func(t *testing.T) {
		created, err := owner.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{Config: builtInInput(testhelper.FixtureBuiltInProviderID)},
			siteapi.SiteIntegrationsCreateParams{WorkspaceID: workspace})
		require.NoError(t, err)
		config, ok := created.Config.OneOf.GetSiteGenericConfig()
		require.True(t, ok)
		assert.False(t, config.ConnectionID.IsSet())
		assert.False(t, created.IsDefault)
	})

	var account siteapi.EntityID
	t.Run("an account with its first sender is saved together, and a refusal names its field path", func(t *testing.T) {
		input := func(authorization siteapi.ConnectionSettings, from string) *siteapi.SiteCreateConnectionInput {
			return &siteapi.SiteCreateConnectionInput{
				Name: "Flow account", ProviderID: testhelper.FixtureSendingProviderID, Authorization: authorization,
				Sender: firstSender(siteapi.SiteSenderValues{"from": from}),
			}
		}
		params := siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace}
		_, err := owner.SiteConnectionsCreate(ctx, input(siteapi.ConnectionSettings{}, "hello@example.com"), params)
		refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/authorization/apiKey")
		_, err = owner.SiteConnectionsCreate(ctx, input(siteapi.ConnectionSettings{"apiKey": "flow-key"}, ""), params)
		refused = testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/sender/config/values/from")
		assert.Equal(t, []string{testhelper.FixtureBuiltInProviderID}, lo.Map(senders(), func(row siteapi.SiteIntegrationResource, _ int) string { return row.Provider }),
			"a refusal saves nothing: only the Built-in provider's sender is there")

		created, err := owner.SiteConnectionsCreate(ctx, input(siteapi.ConnectionSettings{"apiKey": "flow-key"}, "hello@example.com"), params)
		require.NoError(t, err)
		account = created.ID
		sent, ok := lo.Find(senders(), func(row siteapi.SiteIntegrationResource) bool {
			return row.Provider == testhelper.FixtureSendingProviderID
		})
		require.True(t, ok)
		assert.True(t, sent.IsDefault, "the first real sender of the Channel is its default, the Built-in provider's was skipped")
		builtIn, ok := lo.Find(senders(), func(row siteapi.SiteIntegrationResource) bool {
			return row.Provider == testhelper.FixtureBuiltInProviderID
		})
		require.True(t, ok)
		assert.False(t, builtIn.IsDefault)
	})

	t.Run("a sender is changed and warned of by code and property, and an account takes no second one", func(t *testing.T) {
		_, err := owner.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
			Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
				genericSender(account, siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"from": "news@example.com"}),
			)},
		}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: workspace})
		refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/config/connectionId", "the Provider takes one sender per account")

		first, ok := lo.Find(senders(), func(row siteapi.SiteIntegrationResource) bool {
			return row.Provider == testhelper.FixtureSendingProviderID
		})
		require.True(t, ok)
		assert.Empty(t, first.Warnings)
		changed, err := owner.SiteIntegrationsSaveCredentials(ctx, &siteapi.SiteSaveIntegrationCredentialsInput{
			Config: siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteIntegrationConfigInputSum(
				genericSender(account, siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"from": testhelper.FixtureUncheckedFrom}),
			)},
		}, siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: workspace, IntegrationID: first.ID})
		require.NoError(t, err)
		config, ok := changed.Config.OneOf.GetSiteGenericConfig()
		require.True(t, ok)
		assert.Equal(t, testhelper.FixtureUncheckedFrom, config.Address)
		assert.Equal(t, []siteapi.SenderWarning{{Code: siteapi.SenderWarningCodeSettingNotFound, Property: "from"}}, changed.Warnings)
	})

	t.Run("the connection check reports the account", func(t *testing.T) {
		report, err := owner.SiteConnectionsCheck(ctx, siteapi.SiteConnectionsCheckParams{WorkspaceID: workspace, ConnectionID: account})
		require.NoError(t, err)
		assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
		assert.Empty(t, report.Warnings)
	})

	t.Run("a callback is read through the Provider's Inbound adapter", func(t *testing.T) {
		const secret = "flow-hook-secret"
		hookedAccount, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
			Name: "Hooked account", ProviderID: testhelper.FixtureSendingProviderID,
			Authorization: siteapi.ConnectionSettings{"apiKey": "hooked-key"}, Sender: firstSender(siteapi.SiteSenderValues{"from": "hooked@example.com"}),
		}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
		require.NoError(t, err)
		sender := senderOfAccount(ctx, t, owner, workspace, hookedAccount.ID)
		hooked, err := owner.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{
			Inbound: siteapi.NewOptNilSiteInboundInput(inboundOf("fixture-hook", map[string]string{"secret": secret})),
		}, siteapi.SiteIntegrationsUpdateParams{WorkspaceID: workspace, IntegrationID: sender.ID})
		require.NoError(t, err)
		hookPath := strings.TrimPrefix(hooked.HookURL, "https://"+strings.SplitN(strings.TrimPrefix(hooked.HookURL, "https://"), "/", 2)[0])
		post := func(signature string) int {
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, hookPath, strings.NewReader(`{}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set(testhelper.FixtureHookSignatureHeader, signature)
			return env.Serve(req).Code
		}
		assert.Equal(t, http.StatusForbidden, post("not-the-secret"))
		assert.Equal(t, http.StatusOK, post(secret))
		suppressed, err := env.Unscoped.Suppression.Query().
			Where(suppression.WorkspaceID(fixtures.InitechID), suppression.Destination(testhelper.FixtureHookDestination), suppression.LiftedAtIsNil()).
			Exist(ctx)
		require.NoError(t, err)
		assert.True(t, suppressed)
	})
}
