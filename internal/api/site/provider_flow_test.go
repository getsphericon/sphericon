package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Provider the app has never heard of, registered only through its manifest in a fresh executor
// registry, serves the whole of Settings -> Sending providers over HTTP (ADR 0319). The names of both
// Providers appear only in the test helper's fixture. Its callback is
// TestSiteGenericSenderReadsTheCallbacksItsAdapterVerifies.
func TestSiteMadeUpProvidersAreOfferedFromTheirManifests(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureProvidersExecutor(t)))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.CourierID)}

	catalog, err := cora.SiteConnectionsCatalog(t.Context(), params)

	require.NoError(t, err)
	builtIn := lo.SliceToMap(catalog, func(e siteapi.SiteProviderCatalogEntry) (string, bool) { return e.ProviderID, e.BuiltIn })
	assert.Equal(t, map[string]bool{testhelper.FixtureSendingProviderID: false, testhelper.FixtureBuiltInProviderID: true}, builtIn)
}

// The sender of a Built-in provider has no Connection, and is not made the default of a Channel that has
// none.
func TestSiteBuiltInProvidersSenderIsNoDefault(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureProvidersExecutor(t)))
	pam := env.SiteActor(t, fixtures.PapermillOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.PapermillID)}
	form := &siteapi.SiteCreateIntegrationInput{Config: builtInInput(testhelper.FixtureBuiltInProviderID)}

	created, err := pam.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.False(t, created.Config.OneOf.SiteGenericConfig.ConnectionID.IsSet())
	assert.False(t, created.IsDefault)
	stored, err := env.Unscoped.Integration.Get(t.Context(), testhelper.Key(created.ID))
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.PapermillID), stored.WorkspaceID)
	assert.Nil(t, stored.ConnectionID)
	assert.False(t, stored.IsDefault)
}

// The first real sender of the Channel is its default: Olive has a Test inbox only, which is skipped.
func TestSiteFirstRealSenderBesideABuiltInOneIsTheDefault(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureProvidersExecutor(t)))
	olive := env.SiteActor(t, fixtures.OliveOwnerEmail)
	params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.OliveID)}
	form := fakeIntegrationAccountForm(gofakeit.New(1), testhelper.FixtureSendingProviderID, testhelper.SiteAccess(nil, map[string]string{"apiKey": "flow-key"}),
		firstSender(siteapi.SiteSenderValues{"from": "hello@example.com"}))

	account, err := olive.SiteConnectionsCreate(t.Context(), form, params)

	require.NoError(t, err)
	created, err := env.Unscoped.Integration.Query().Where(integration.ConnectionID(testhelper.Key(account.ID))).Only(t.Context())
	require.NoError(t, err)
	assert.True(t, created.IsDefault)
	inbox, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationOliveInboxID)
	require.NoError(t, err)
	assert.False(t, inbox.IsDefault)
}

// An account and its first sender are saved together: a refusal of either names its field path and
// saves nothing.
func TestSiteMadeUpAccountIsRefusedAtItsFieldPath(t *testing.T) {
	for name, tc := range map[string]struct {
		authorization siteapi.ConnectionAuthorizationInput
		from, field   string
	}{
		"no key":       {testhelper.SiteAccess(nil, nil), "hello@example.com", "authorization.secrets.apiKey"},
		"a blank From": {testhelper.SiteAccess(nil, map[string]string{"apiKey": "flow-key"}), "", "sender.config.values.from"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureProvidersExecutor(t)))
			olive := env.SiteActor(t, fixtures.OliveOwnerEmail)
			params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.OliveID)}
			form := fakeIntegrationAccountForm(gofakeit.New(1), testhelper.FixtureSendingProviderID, tc.authorization,
				firstSender(siteapi.SiteSenderValues{"from": tc.from}))

			_, err := olive.SiteConnectionsCreate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refusal.Fields, tc.field)
			accounts, err := scoped.New(env.DB, fixtures.OliveID).Connection().Query().IDs(t.Context())
			require.NoError(t, err)
			assert.Empty(t, accounts)
			senders, err := scoped.New(env.DB, fixtures.OliveID).Integration().Query().IDs(t.Context())
			require.NoError(t, err)
			assert.Equal(t, []int64{fixtures.IntegrationOliveInboxID}, senders)
		})
	}
}

func TestSiteAccountOfAOneSenderProviderTakesNoSecondOne(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureProvidersExecutor(t)))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := fakeIntegrationForm(gofakeit.New(1), testhelper.FixtureSendingProviderID, fixtures.ConnectionCourierFixtureInUseID)

	_, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusal.Fields, "config.connectionId")
	senders := integrationsOn(t, env, fixtures.ConnectionCourierFixtureInUseID)
	assert.Equal(t, []int64{fixtures.IntegrationCourierFixtureID}, senders)
}

// A sender the Provider finds wanting is saved and warned of, by a code and the property it is about.
func TestSiteMadeUpSenderIsWarnedOfByCodeAndProperty(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureProvidersExecutor(t)))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierFixtureID)}
	form := fakeIntegrationConfigForm(gofakeit.New(1), testhelper.FixtureSendingProviderID, fixtures.ConnectionCourierFixtureInUseID)
	form.Config.OneOf.SiteGenericConfigInput.Values["from"] = testhelper.FixtureUncheckedFrom

	changed, err := cora.SiteIntegrationsSaveCredentials(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, testhelper.FixtureUncheckedFrom, changed.Config.OneOf.SiteGenericConfig.Address)
	assert.Equal(t, []siteapi.SenderWarning{{Code: siteapi.SenderWarningCodeSettingNotFound, Property: "from"}}, changed.Warnings)
	stored := integrationConfig(t, env, fixtures.IntegrationCourierFixtureID)
	assert.Equal(t, testhelper.FixtureUncheckedFrom, stored.Values["from"])
}

func TestSiteMadeUpAccountIsChecked(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureProvidersExecutor(t)))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.CourierID), ConnectionID: eid(fixtures.ConnectionCourierFixtureID)}

	report, err := cora.SiteConnectionsCheck(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
	assert.Empty(t, report.Warnings)
}
