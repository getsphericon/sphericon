package site_test

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// accountDatabase is a Data source that relisted turns into a database that only takes data.
func accountDatabase() providerexec.Provider {
	feed := integrationstest.AccountFeed{}
	manifest := feed.Manifest()
	manifest.ProviderId, manifest.DisplayName = "fixture-database", "Example Database"
	manifest.DataSource = &integrationv1.DataSourceDefinition{}
	return providerexec.Provider{Manifest: manifest, Connection: feed, Options: feed}
}

// oauthPlatform is an Ad platform under another id.
func oauthPlatform(id string) providerexec.Provider {
	provider := (&integrationstest.AdPlatform{}).Provider()
	provider.Manifest.ProviderId = id
	return provider
}

// oauthDatabase is accountDatabase for a Provider that a Member authorizes on its site.
func oauthDatabase(id string) providerexec.Provider {
	platform := &integrationstest.AdPlatform{}
	manifest := platform.Manifest()
	manifest.ProviderId, manifest.DisplayName = id, "Example OAuth Database"
	manifest.AdAudiences, manifest.AdSpend, manifest.DataSource = nil, nil, &integrationv1.DataSourceDefinition{}
	return providerexec.Provider{Manifest: manifest, Connection: platform, OAuth: platform}
}

// sendingFeed is a Data source that relisted lets send email too.
func sendingFeed() providerexec.Provider {
	feed := integrationstest.AccountFeed{}
	provider := feed.Provider()
	provider.Manifest.ProviderId, provider.Manifest.DisplayName = "fixture-sending-feed", "Example Sending Feed"
	return provider
}

// relisted lists what a Registry does not register: a Provider with an account schema or OAuth and
// no role at all, which stands for one whose only Capability is of a kind the app does not know yet,
// and a Data source that sends, without the adapters of a sender.
type relisted struct{ *integrationexecutor.Registry }

func (r relisted) ListProviders(ctx context.Context) ([]*integrationv1.ProviderManifest, error) {
	manifests, err := r.Registry.ListProviders(ctx)
	for _, manifest := range manifests {
		switch manifest.GetProviderId() {
		case "fixture-database", "fixture-oauth-database", "fixture-connected-database":
			manifest.DataSource = nil
		case "fixture-sending-feed":
			manifest.Capabilities = []integrationv1.Capability{integrationv1.Capability_CAPABILITY_EMAIL_SEND}
		}
	}
	return manifests, err
}

// kindsEnv is an Instance with a Provider of every kind of account, and those of more. An account is
// connected and checked by what its Provider's manifest says of the account, whatever the Provider does with
// it (ADR 0422).
func kindsEnv(t *testing.T, more ...providerexec.Provider) *testhelper.TestEnv {
	t.Helper()
	registry := integrationexecutor.NewRegistry()
	kinds := append([]providerexec.Provider{
		integrationstest.AccountFeed{}.Provider(), integrationstest.AccountFeed{AccountFree: true}.Provider(),
		oauthPlatform(integrationstest.AdPlatformID), accountDatabase(), oauthDatabase("fixture-oauth-database"), sendingFeed(),
	}, more...)
	for i := range kinds {
		require.NoError(t, registry.Register(kinds[i]))
	}
	oauthApp := config.ProviderOAuthApp{ClientID: "fixture-app", ClientSecret: "fixture-app-secret"}
	return testhelper.Setup(t, testhelper.WithProviderExecutor(relisted{registry}), testhelper.WithConfig(func(cfg *config.Config) {
		cfg.ProviderOAuthApps = config.ProviderOAuthApps{
			providers.ID(integrationstest.AdPlatformID): oauthApp, "fixture-oauth-database": oauthApp,
			"fixture-connected-ads": oauthApp, "fixture-connected-database": oauthApp,
		}
	}))
}

// keyedKinds are the Providers of kindsEnv whose account is a key.
var keyedKinds = map[string]string{
	"a Data source": "fixture-account-feed", "an account schema and no role": "fixture-database", "a Data source that sends": "fixture-sending-feed",
}

// The catalog offers an account to authorize, or a Connection with no account.
func TestSiteConnectionsCatalogOffersEveryKindOfAccount(t *testing.T) {
	env := kindsEnv(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.AcmeID)}

	catalog, err := john.SiteConnectionsCatalog(t.Context(), params)

	require.NoError(t, err)
	type offer struct{ authorizes, creates bool }
	offers := lo.SliceToMap(catalog, func(entry siteapi.SiteProviderCatalogEntry) (string, offer) {
		return entry.ProviderID, offer{authorizes: entry.CanAuthorizeAccount.Or(false), creates: entry.CanCreateConnection.Or(false)}
	})
	assert.Equal(t, map[string]offer{
		"fixture-account-feed":        {authorizes: true},
		integrationstest.AdPlatformID: {authorizes: true},
		"fixture-database":            {authorizes: true},
		"fixture-oauth-database":      {authorizes: true},
		"fixture-manual-feed":         {creates: true},
		"fixture-sending-feed":        {authorizes: true},
	}, offers)
}

// A sending account is set up with its first sender, so the catalog offers neither.
func TestSiteConnectionsCatalogOffersNoAccountOfAProviderThatSends(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(newVerdictExecutor(t)))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.AcmeID)}

	catalog, err := john.SiteConnectionsCatalog(t.Context(), params)

	require.NoError(t, err)
	require.Equal(t, []string{"vonage"}, providerCatalogIDs(catalog))
	assert.False(t, catalog[0].CanAuthorizeAccount.Or(false))
	assert.False(t, catalog[0].CanCreateConnection.Or(false))
}

func TestSiteConnectionsCreateConnectsAnAccountByItsKey(t *testing.T) {
	for name, provider := range keyedKinds {
		t.Run(name, func(t *testing.T) {
			env := kindsEnv(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewSourceForm(gofakeit.New(1), provider, testhelper.SiteAccess(map[string]string{"team": "example-team"}, map[string]string{"apiKey": "fixture-key"}))

			account, err := john.SiteConnectionsCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, provider, account.ProviderID)
			assert.True(t, account.CanCheck)
			stored := storedAccountOf(t, env, testhelper.Key(account.ID))
			assert.Equal(t, storedAccount{string(form.Name), provider, map[string]string{"team": "example-team", "apiKey": "fixture-key"}}, stored)
		})
	}
}

// The account is checked as it is connected: a key the Provider rejects saves nothing.
func TestSiteConnectionsCreateRefusesAKeyItsProviderRejects(t *testing.T) {
	for name, provider := range keyedKinds {
		t.Run(name, func(t *testing.T) {
			env := kindsEnv(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewSourceForm(gofakeit.New(1), provider, testhelper.SiteAccess(map[string]string{"team": "example-team"}, map[string]string{"apiKey": "wrong-key"}))

			_, err := john.SiteConnectionsCreate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			saved := accountsNamed(t, env, fixtures.AcmeID, string(form.Name))
			assert.Empty(t, saved)
		})
	}
}

func TestSiteConnectionsCreateConnectsAProviderWithNoAccount(t *testing.T) {
	env := kindsEnv(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewSourceForm(gofakeit.New(1), "fixture-manual-feed", testhelper.SiteAccess(nil, nil))

	account, err := john.SiteConnectionsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.False(t, account.CanCheck)
	stored := env.Unscoped.Connection.GetX(t.Context(), testhelper.Key(account.ID))
	assert.Equal(t, string(form.Name), stored.Name)
	assert.Equal(t, "fixture-manual-feed", string(stored.ProviderID))
}

// The options of a setting of the account are listed for the account being connected.
func TestSiteConnectionsPreviewAccountOptions(t *testing.T) {
	for name, provider := range keyedKinds {
		t.Run(name, func(t *testing.T) {
			env := kindsEnv(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteConnectionsPreviewAccountOptionsParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := &siteapi.PreviewAccountOptionsInput{
				ProviderID:    provider,
				Authorization: testhelper.SiteAccess(map[string]string{"team": "example-team"}, map[string]string{"apiKey": "fixture-key"}),
				Lookup: siteapi.AccountOptionsLookup{
					Field:        "region",
					Dependencies: siteapi.NewOptIntegrationOptionDependencies(siteapi.IntegrationOptionDependencies{"team": "example-team"}),
				},
			}

			page, err := john.SiteConnectionsPreviewAccountOptions(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, []siteapi.ConnectionOption{{Value: "north", Label: "North"}}, page.Options)
		})
	}
}

func TestSiteConnectionsOAuthCompletionConnectsAnAuthorizedAccount(t *testing.T) {
	for name, tc := range map[string]struct{ provider, state string }{
		"an Ad platform":    {integrationstest.AdPlatformID, "harbor-ads-state"},
		"OAuth and no role": {"fixture-oauth-database", "harbor-database-state"},
	} {
		t.Run(name, func(t *testing.T) {
			env := kindsEnv(t)
			owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
			params := siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: eid(fixtures.HarborID)}
			form := &siteapi.SiteCompleteConnectionOAuthInput{CallbackQuery: url.Values{"code": {"fixture-code"}, "state": {tc.state}}.Encode()}

			account, err := owner.SiteConnectionsCreateOAuthAttemptCompletion(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.provider, account.ProviderID)
			assert.True(t, account.CanCheck)
			stored := env.Unscoped.Connection.GetX(t.Context(), testhelper.Key(account.ID))
			assert.Equal(t, int64(fixtures.HarborID), stored.WorkspaceID)
			assert.Equal(t, tc.provider, string(stored.ProviderID))
			assert.NotEmpty(t, stored.AuthorizationEncrypted)
		})
	}
}

func TestSiteConnectionsCheckChecksEveryKindOfAccount(t *testing.T) {
	for name, account := range map[string]int64{
		"a Data source":                  fixtures.ConnectionHarborFeedID,
		"an account schema and no role":  fixtures.ConnectionHarborDatabaseID,
		"a Data source that sends":       fixtures.ConnectionHarborSendingFeedID,
		"an authorized Ad platform":      fixtures.ConnectionHarborAdsID,
		"an authorized account, no role": fixtures.ConnectionHarborAuthorizedDatabaseID,
	} {
		t.Run(name, func(t *testing.T) {
			env := kindsEnv(t, oauthPlatform("fixture-connected-ads"), oauthDatabase("fixture-connected-database"))
			owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
			params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(account)}

			report, err := owner.SiteConnectionsCheck(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
		})
	}
}

func TestSiteConnectionsCheckRefusesAProviderWithNoAccount(t *testing.T) {
	env := kindsEnv(t)
	owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(fixtures.ConnectionHarborManualFeedID)}

	_, err := owner.SiteConnectionsCheck(t.Context(), params)

	message := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusBadRequest))
	assert.Equal(t, i18n.T(i18n.ErrorsProviderSetupUnsupported, nil), message)
}
