package site_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/vonage"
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

// oauthDatabase is accountDatabase for a Provider that a Member authorizes on its site.
func oauthDatabase() providerexec.Provider {
	platform := &integrationstest.AdPlatform{}
	manifest := platform.Manifest()
	manifest.ProviderId, manifest.DisplayName = "fixture-oauth-database", "Example OAuth Database"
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
		case "fixture-database", "fixture-oauth-database":
			manifest.DataSource = nil
		case "fixture-sending-feed":
			manifest.Capabilities = []integrationv1.Capability{integrationv1.Capability_CAPABILITY_EMAIL_SEND}
		}
	}
	return manifests, err
}

// An account is connected and checked by what its Provider's manifest says of the account, whatever
// the Provider does with it (ADR 0422).
func TestSiteConnectsAndChecksEveryKindOfAccount(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(integrationstest.AccountFeed{}.Provider()))
	require.NoError(t, registry.Register(integrationstest.AccountFeed{AccountFree: true}.Provider()))
	require.NoError(t, registry.Register((&integrationstest.AdPlatform{}).Provider()))
	require.NoError(t, registry.Register(accountDatabase()))
	require.NoError(t, registry.Register(oauthDatabase()))
	require.NoError(t, registry.Register(sendingFeed()))
	require.NoError(t, registry.Register(vonage.New(&http.Client{Transport: connectionCheckTransport(func(*http.Request) (*http.Response, error) {
		response := httptest.NewRecorder()
		response.WriteHeader(http.StatusUnauthorized)
		return response.Result(), nil
	})}, "")))
	oauthApp := config.ProviderOAuthApp{ClientID: "fixture-app", ClientSecret: "fixture-app-secret"}
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(relisted{registry}), testhelper.WithConfig(func(cfg *config.Config) {
		cfg.ProviderOAuthApps = config.ProviderOAuthApps{providers.ID(integrationstest.AdPlatformID): oauthApp, "fixture-oauth-database": oauthApp}
	}))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := acme()
	catalog, err := owner.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: workspace})
	require.NoError(t, err)
	entries := lo.KeyBy(catalog, func(entry siteapi.SiteProviderCatalogEntry) string { return entry.ProviderID })

	create := func(t *testing.T, provider string, authorization siteapi.ConnectionSettings) siteapi.EntityID {
		t.Helper()
		// test writes: connecting an account is what the test checks
		row, err := owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
			ProviderID: provider, Name: siteapi.Name(provider), Authorization: authorization,
		}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
		require.NoError(t, err)
		return row.ID
	}
	keys := func(provider string) func(*testing.T) siteapi.EntityID {
		return func(t *testing.T) siteapi.EntityID {
			t.Helper()
			// The account is checked as it is connected: a key the Provider rejects saves nothing.
			_, err := owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
				ProviderID: provider, Name: siteapi.Name(provider),
				Authorization: siteapi.ConnectionSettings{"team": "example-team", "apiKey": "wrong-key"},
			}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			// The options of a setting of the account are listed for the account being connected.
			page, err := owner.SiteConnectionsPreviewAccountOptions(t.Context(), &siteapi.PreviewAccountOptionsInput{
				ProviderID:    provider,
				Authorization: siteapi.ConnectionSettings{"team": "example-team", "apiKey": "fixture-key"},
				Lookup: siteapi.AccountOptionsLookup{
					Field:        "region",
					Dependencies: siteapi.NewOptIntegrationOptionDependencies(siteapi.IntegrationOptionDependencies{"team": "example-team"}),
				},
			}, siteapi.SiteConnectionsPreviewAccountOptionsParams{WorkspaceID: workspace})
			require.NoError(t, err)
			assert.Equal(t, []siteapi.ConnectionOption{{Value: "north", Label: "North"}}, page.Options)
			return create(t, provider, siteapi.ConnectionSettings{"team": "example-team", "apiKey": "fixture-key"})
		}
	}
	authorized := func(provider string) func(*testing.T) siteapi.EntityID {
		return func(t *testing.T) siteapi.EntityID {
			t.Helper()
			// test writes: connecting an account is what the test checks
			start, err := owner.SiteConnectionsCreateOAuthAttempt(t.Context(), &siteapi.SiteStartConnectionOAuthInput{
				ProviderID: provider, Name: provider,
				Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"login": integrationstest.AdPlatformAccount}),
			}, siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceID: workspace})
			require.NoError(t, err)
			authorization, err := url.Parse(start.AuthorizationURL)
			require.NoError(t, err)
			query := url.Values{"code": {"fixture-code"}, "state": {authorization.Query().Get("state")}}
			// test writes: the completion saves the account
			row, err := owner.SiteConnectionsCreateOAuthAttemptCompletion(t.Context(),
				&siteapi.SiteCompleteConnectionOAuthInput{CallbackQuery: query.Encode()},
				siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: workspace})
			require.NoError(t, err)
			return row.ID
		}
	}

	available := siteapi.ConnectionCheckStateAvailable
	unsupported := i18n.T(i18n.ErrorsProviderSetupUnsupported, nil)
	for _, tt := range []struct {
		name     string
		provider string
		// authorizes and creates are what the catalog offers: an account to authorize, or a
		// Connection with no account.
		authorizes, creates bool
		connect             func(*testing.T) siteapi.EntityID
		canCheck            bool
		// access is what the check answers, and refusal why none is made.
		access  siteapi.ConnectionCheckState
		refusal string
	}{
		{"a Data source", "fixture-account-feed", true, false, keys("fixture-account-feed"), true, available, ""},
		{"an Ad platform", integrationstest.AdPlatformID, true, false, authorized(integrationstest.AdPlatformID), true, available, ""},
		{"an account schema and no role", "fixture-database", true, false, keys("fixture-database"), true, available, ""},
		{"OAuth and no role", "fixture-oauth-database", true, false, authorized("fixture-oauth-database"), true, available, ""},
		{"no account", "fixture-manual-feed", false, true, func(t *testing.T) siteapi.EntityID {
			t.Helper()
			return create(t, "fixture-manual-feed", siteapi.ConnectionSettings{})
		}, false, "", unsupported},
		{"a Data source that sends", "fixture-sending-feed", true, false, keys("fixture-sending-feed"), true, available, ""},
		// A sending account is set up with its first sender, so the catalog offers neither. The stub of
		// Vonage rejects every key, which is an answer of the check all the same.
		{"a Provider that sends", "vonage", false, false, func(*testing.T) siteapi.EntityID {
			return testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeVonageID)
		}, true, siteapi.ConnectionCheckStateUnavailable, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			entry, listed := entries[tt.provider]
			require.True(t, listed)
			assert.Equal(t, tt.authorizes, entry.CanAuthorizeAccount.Or(false))
			assert.Equal(t, tt.creates, entry.CanCreateConnection.Or(false))

			id := tt.connect(t)

			read, err := owner.SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceID: workspace, ConnectionID: id})
			require.NoError(t, err)
			assert.Equal(t, tt.canCheck, read.CanCheck)
			// test writes: a check that finds a fault records it.
			report, err := owner.SiteConnectionsCheck(t.Context(), siteapi.SiteConnectionsCheckParams{WorkspaceID: workspace, ConnectionID: id})
			refusal := refusalMessage(t, err)
			assert.Equal(t, tt.refusal, refusal)
			answered := lo.FromPtr(report)
			assert.Equal(t, tt.access, answered.Access)
		})
	}
}
