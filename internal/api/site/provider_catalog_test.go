package site_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	bundledcatalog "github.com/getsphericon/integrations/catalog"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Providers an Instance allows are the same whether the adapters run in the server or behind a
// remote executor.
func TestSiteCatalogOffersTheSameBundledProvidersInBothExecutionModes(t *testing.T) {
	allowed := []string{"plivo", "segment"}
	for mode, execution := range map[string]func(*testing.T) testhelper.Option{
		"embedded": func(*testing.T) testhelper.Option {
			return testhelper.WithConfig(func(cfg *config.Config) { cfg.ProviderExecution = config.ProviderExecution{Allowed: allowed} })
		},
		"remote": func(t *testing.T) testhelper.Option {
			t.Helper()
			bundled, err := bundledcatalog.New(bundledcatalog.Options{})
			require.NoError(t, err)
			router, err := providerexecutor.New(integrationexecutor.NewRegistry(),
				map[string]providerexec.Executor{"service": integrationstest.Remote(t, bundled)},
				providerexecutor.Policy{
					Now: time.Now, Allowed: allowed, Routes: map[string]string{"plivo": "service", "segment": "service"},
					CachePath: filepath.Join(t.TempDir(), "catalog.json"), CheckCompatibility: connections.CheckManifest,
				})
			require.NoError(t, err)
			return testhelper.WithProviderExecutor(router)
		},
	} {
		t.Run(mode, func(t *testing.T) {
			env := testhelper.Setup(t, execution(t))
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: acme()}

			catalog, err := john.SiteConnectionsCatalog(t.Context(), params)

			require.NoError(t, err)
			entries := lo.KeyBy(catalog, func(entry siteapi.SiteProviderCatalogEntry) string { return entry.ProviderID })
			plivo, segment := entries["plivo"], entries["segment"]
			assert.Equal(t, siteapi.ProviderSetupAccountSchema, plivo.Setup)
			assert.Equal(t, []siteapi.ProviderCapability{siteapi.ProviderCapabilitySMSSend, siteapi.ProviderCapabilityDeliveryCallbacks}, plivo.Capabilities)
			assert.Contains(t, plivo.AccountSchema, `"authToken"`)
			assert.Contains(t, plivo.UseSchemas["smsSend"], `"from"`)
			assert.NotEmpty(t, plivo.LogoHash)
			assert.Equal(t, siteapi.NewOptProviderSetup(siteapi.ProviderSetupEventSource), segment.EventSourceSetup)
			assert.NotEmpty(t, segment.LogoHash)
		})
	}
}

// A Provider the Instance does not allow stays visible for inspection.
func TestSiteCatalogShowsARestrictedProvider(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(cfg *config.Config) {
		cfg.ProviderExecution = config.ProviderExecution{Allowed: []string{"plivo", "segment"}}
	}))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: acme()}

	catalog, err := john.SiteConnectionsCatalog(t.Context(), params)

	require.NoError(t, err)
	entries := lo.KeyBy(catalog, func(entry siteapi.SiteProviderCatalogEntry) string { return entry.ProviderID })
	assert.Equal(t, siteapi.ProviderSetupRestricted, entries["twilio"].Setup)
}

// upgradedVonage is a manifest that requires a Capability this version of the app does not know.
func upgradedVonage() *integrationv1.ProviderManifest {
	return &integrationv1.ProviderManifest{
		ProviderId: "vonage", DisplayName: "Remote Vonage", SettingsVersion: 1, SettingsVersionsRead: []uint32{1},
		DocumentationUrl:     "javascript:alert(1)",
		IconUrl:              "data:image/svg+xml,<svg></svg>",
		LogoPng:              []byte("<svg></svg>"),
		Capabilities:         []integrationv1.Capability{integrationv1.Capability_CAPABILITY_SMS_SEND, 100},
		RequiredCapabilities: []integrationv1.Capability{100},
	}
}

func TestSiteProviderCatalogUsesRemoteManifests(t *testing.T) {
	remote := remoteCatalog(t, []*integrationv1.ProviderManifest{
		{
			ProviderId: "fixture-sms", DisplayName: "Fixture SMS", SettingsVersion: 1, SettingsVersionsRead: []uint32{1},
			DocumentationUrl:  "https://getsphericon.com/docs/integrations/fixture-sms/",
			SetupInstructions: "Use <strong>your own API key</strong>.",
			AccountNoun:       "workspace", AccountNounPlural: "workspaces",
			Maturity:     integrationv1.Maturity_MATURITY_BETA,
			Categories:   []*integrationv1.Category{{Id: "messaging", Title: "Messaging"}, {Id: "telephony", Title: "Telephony"}},
			Capabilities: []integrationv1.Capability{integrationv1.Capability_CAPABILITY_SMS_SEND, 100},
		},
		upgradedVonage(),
	})
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(remote))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: acme()}

	catalog, err := john.SiteConnectionsCatalog(t.Context(), params)

	require.NoError(t, err)
	require.Equal(t, []string{"fixture-sms", "vonage"}, providerCatalogIDs(catalog))
	assert.Equal(t, siteapi.SiteProviderCatalogEntry{
		ProviderID: "fixture-sms", DisplayName: "Fixture SMS", DocumentationURL: "https://getsphericon.com/docs/integrations/fixture-sms",
		SetupInstructions: siteapi.NewOptString("Use <strong>your own API key</strong>."),
		Maturity:          siteapi.NewOptProviderMaturity(siteapi.ProviderMaturityBeta), Categories: []siteapi.ProviderCategory{{ID: "messaging", Title: "Messaging"}, {ID: "telephony", Title: "Telephony"}}, Capabilities: []siteapi.ProviderCapability{siteapi.ProviderCapabilitySMSSend},
		Setup:      siteapi.ProviderSetupUnsupportedProvider,
		UseSchemas: siteapi.SiteProviderCatalogEntryUseSchemas{}, SendersPerAccount: siteapi.ProviderSendersPerAccountMany, SendingChannels: []siteapi.IntegrationChannel{}, Sends: true,
		AccountNoun: "workspace", AccountNounPlural: "workspaces", InboundAdapters: []siteapi.SiteProviderInboundAdapter{},
		SetupKind:     siteapi.ProviderSetupKindUnsupported,
		SetupSteps:    []siteapi.ProviderSetupStep{},
		SetupSections: []siteapi.SiteProviderSetupSection{},
	}, catalog[0])
	assert.Equal(t, "Remote Vonage", catalog[1].DisplayName)
	assert.Equal(t, siteapi.ProviderSetupUpgradeRequired, catalog[1].Setup)
	assert.Empty(t, catalog[1].LogoHash)
	assert.Empty(t, catalog[1].DocumentationURL)
	assert.False(t, catalog[1].IconURL.Set)
	assert.False(t, catalog[1].SetupInstructions.Set)
}

func TestSiteConnectionsCreateRefusesAProviderThatNeedsAnUpgrade(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(remoteCatalog(t, []*integrationv1.ProviderManifest{upgradedVonage()})))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := fakeIntegrationAccountForm(gofakeit.New(1), "vonage", testhelper.SiteAccess(nil, map[string]string{"apiKey": "fixture-key", "apiSecret": "fixture-secret"}), smsFirstSender("vonage"))

	_, err := cora.SiteConnectionsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	saved := connectionNamed(t, env, form.Name)
	assert.False(t, saved)
}

// connectionNamed says whether Courier has a Connection of the name.
func connectionNamed(t *testing.T, env *testhelper.TestEnv, name siteapi.Name) bool {
	t.Helper()
	saved, err := scoped.New(env.DB, fixtures.CourierID).Connection().Query().Where(connection.Name(string(name))).Exist(t.Context())
	require.NoError(t, err)
	return saved
}

func TestSiteCatalogOffersWorkflowGuidesToAMember(t *testing.T) {
	env := testhelper.Setup(t)
	maxim := env.SiteActor(t, fixtures.InitechMemberMaxEmail)
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.InitechID)}

	catalog, err := maxim.SiteConnectionsCatalog(t.Context(), params)

	require.NoError(t, err)
	entries := lo.SliceToMap(catalog, func(entry siteapi.SiteProviderCatalogEntry) (string, siteapi.SiteProviderCatalogEntry) {
		return entry.ProviderID, entry
	})
	for _, want := range []struct{ id, name, action string }{
		{id: "zapier", name: "Zapier", action: "Webhooks by Zapier"},
		{id: "n8n", name: "n8n", action: "HTTP Request node"},
		{id: "make", name: "Make", action: "Make a request"},
	} {
		entry, found := entries[want.id]
		require.True(t, found, "%s should be discoverable", want.name)
		assert.Equal(t, want.name, entry.DisplayName)
		assert.Equal(t, siteapi.ProviderSetupGuideOnly, entry.Setup)
		assert.True(t, entry.DataSource.IsSet())
		assert.Empty(t, entry.Capabilities)
		assert.False(t, entry.CanAuthorizeAccount.Or(false))
		assert.False(t, entry.CanAddEventSourceInput.Or(false))
		require.NotEmpty(t, entry.SetupSections)
		assert.Contains(t, entry.SetupSections[0].Body, want.action)
	}
}

type catalogDataProvider struct {
	manifest *integrationv1.ProviderManifest
}

func (p catalogDataProvider) Provider() providerexec.Provider {
	provider := providerexec.Provider{Manifest: p.manifest, Connection: p}
	switch p.manifest.GetDataSource().GetReceiveEvents().GetMode() {
	case integrationv1.EventReceptionMode_EVENT_RECEPTION_MODE_DIRECT:
		provider.Callbacks, provider.Topics, provider.OAuth = p, p, p
	case integrationv1.EventReceptionMode_EVENT_RECEPTION_MODE_FORWARDED:
		provider.EventSource = p
	case integrationv1.EventReceptionMode_EVENT_RECEPTION_MODE_UNSPECIFIED:
	}
	return provider
}

func (catalogDataProvider) NormalizeEventSource(context.Context, *integrationv1.NormalizeEventSourceRequest) (*integrationv1.NormalizeEventSourceResponse, error) {
	return &integrationv1.NormalizeEventSourceResponse{}, nil
}

func (catalogDataProvider) VerifyCallback(context.Context, *integrationv1.VerifyCallbackRequest) (*integrationv1.VerifyCallbackResponse, error) {
	return &integrationv1.VerifyCallbackResponse{}, nil
}

func (catalogDataProvider) SetTopicSubscription(context.Context, *integrationv1.TopicSubscriptionRequest) (*integrationv1.TopicSubscriptionResponse, error) {
	return &integrationv1.TopicSubscriptionResponse{}, nil
}

func (catalogDataProvider) OAuth(ctx context.Context, req *integrationv1.OAuthRequest) (*integrationv1.OAuthResponse, error) {
	if settings := req.GetAccount().GetOauthClient().GetSettings(); settings["zone"] != "north" || settings["secret"] != "example-credential" {
		return &integrationv1.OAuthResponse{Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS}}, nil
	}
	return (&catalogExecutor{}).OAuth(ctx, req)
}

func (catalogDataProvider) CheckConnection(context.Context, *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	return &integrationv1.CheckConnectionResponse{Access: integrationv1.CheckState_CHECK_STATE_AVAILABLE}, nil
}

// dataProviders are four made-up data Providers in both execution modes: one with an account and topics,
// one that forwards its events, a guide, and one this version of the app cannot run.
func dataProviders(t *testing.T, mode string) *testhelper.TestEnv {
	t.Helper()
	multi := &integrationv1.ProviderManifest{
		ProviderId: "fixture-data", DisplayName: "Fixture Data", SettingsVersion: 1, SettingsVersionsRead: []uint32{1},
		DocumentationUrl: "https://getsphericon.com/docs/integrations/fixture-data/", Description: "Ticket events",
		DataSource: &integrationv1.DataSourceDefinition{
			ReceiveEvents:      &integrationv1.EventReception{Mode: integrationv1.EventReceptionMode_EVENT_RECEPTION_MODE_DIRECT},
			SubscriptionTopics: []*integrationv1.SubscriptionTopic{{Id: "ticket-closed", DisplayName: "Ticket closed"}},
		},
		Oauth:             &integrationv1.OAuthSetup{},
		AccountSchemaJson: `{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","additionalProperties":false,"required":["tenant","zone","secret"],"x-identity":["tenant"],"properties":{"tenant":{"type":"string","title":"Tenant name","pattern":"^[A-Za-z]+$"},"zone":{"type":"string","title":"Zone"},"secret":{"type":"string","title":"Secret","writeOnly":true}}}`,
		SetupSections:     []*integrationv1.SetupSection{{Title: "Add a destination", Body: "Choose a tenant and add the destination."}},
	}
	forwarded := &integrationv1.ProviderManifest{
		ProviderId: "fixture-feed", DisplayName: "Fixture Feed", SettingsVersion: 1, SettingsVersionsRead: []uint32{1},
		DataSource: &integrationv1.DataSourceDefinition{ReceiveEvents: &integrationv1.EventReception{
			Mode: integrationv1.EventReceptionMode_EVENT_RECEPTION_MODE_FORWARDED,
		}},
	}
	incompatible := proto.CloneOf(multi)
	incompatible.ProviderId = "incompatible-data"
	incompatible.RequiredCapabilities = []integrationv1.Capability{100}
	guide := &integrationv1.ProviderManifest{
		ProviderId: "fixture-guide", DisplayName: "Fixture Guide",
		SettingsVersion: 1, SettingsVersionsRead: []uint32{1}, DataSource: &integrationv1.DataSourceDefinition{},
		SetupSections: []*integrationv1.SetupSection{{Title: "Forward an event", Body: "Send the JSON body from your workflow."}},
	}
	registry := integrationexecutor.NewRegistry()
	for _, manifest := range []*integrationv1.ProviderManifest{multi, incompatible, guide, forwarded} {
		require.NoError(t, registry.Register(catalogDataProvider{manifest: manifest}.Provider()))
	}
	executor := accountCapabilityExecutor(t, registry, mode == "grpc")
	return testhelper.Setup(t, testhelper.WithProviderExecutor(executor), testhelper.WithConfig(func(cfg *config.Config) {
		cfg.ProviderOAuthApps = config.ProviderOAuthApps{"fixture-data": {ClientID: "fixture-client", ClientSecret: "fixture-secret"}}
	}))
}

func TestSiteDataProviderCatalogDescribesIndependentSetupSections(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			env := dataProviders(t, mode)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.CourierID)}

			catalog, err := cora.SiteConnectionsCatalog(t.Context(), params)

			require.NoError(t, err)
			require.Equal(t, []string{"fixture-data", "fixture-feed", "fixture-guide", "incompatible-data"}, providerCatalogIDs(catalog))
			offered, feed, instruction, refused := catalog[0], catalog[1], catalog[2], catalog[3]
			assert.Equal(t, "Fixture Data", offered.DisplayName)
			assert.Equal(t, "https://getsphericon.com/docs/integrations/fixture-data", offered.DocumentationURL)
			assert.Equal(t, []siteapi.SiteProviderSetupSection{{Title: "Add a destination", Body: "Choose a tenant and add the destination."}}, offered.SetupSections)
			assert.Equal(t, siteapi.ProviderSetupOAuth, offered.Setup)
			assert.Equal(t, siteapi.NewOptProviderSetup(siteapi.ProviderSetupEventSource), feed.EventSourceSetup)
			assert.Equal(t, []siteapi.SiteSubscriptionTopic{{ID: "ticket-closed", DisplayName: "Ticket closed"}}, offered.DataSource.Value.SubscriptionTopics)
			assert.True(t, offered.CanAuthorizeAccount.Or(false))
			assert.False(t, offered.CanAddEventSourceInput.Or(false))
			assert.True(t, feed.CanAddEventSourceInput.Or(false))
			assert.Empty(t, instruction.DataSource.Value.SubscriptionTopics)
			assert.Equal(t, siteapi.ProviderSetupGuideOnly, instruction.Setup)
			assert.Equal(t, []siteapi.SiteProviderSetupSection{{Title: "Forward an event", Body: "Send the JSON body from your workflow."}}, instruction.SetupSections)
			assert.False(t, instruction.CanAuthorizeAccount.Or(false))
			assert.False(t, instruction.CanAddEventSourceInput.Or(false))
			assert.Equal(t, siteapi.ProviderSetupUpgradeRequired, refused.Setup)
			assert.NotEmpty(t, refused.DataSource.Value.SubscriptionTopics)
			assert.False(t, refused.CanAddEventSourceInput.Or(false))
		})
	}
}

// A Member reads the same instructions and cannot connect anything.
func TestSiteDataProviderCatalogOffersAMemberNoSetup(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			env := dataProviders(t, mode)
			milo := env.SiteActor(t, fixtures.CourierMemberEmail)
			params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.CourierID)}

			catalog, err := milo.SiteConnectionsCatalog(t.Context(), params)

			require.NoError(t, err)
			require.Equal(t, []string{"fixture-data", "fixture-feed", "fixture-guide", "incompatible-data"}, providerCatalogIDs(catalog))
			assert.Equal(t, []siteapi.SiteProviderSetupSection{{Title: "Add a destination", Body: "Choose a tenant and add the destination."}}, catalog[0].SetupSections)
			assert.Equal(t, []siteapi.SiteProviderSetupSection{{Title: "Forward an event", Body: "Send the JSON body from your workflow."}}, catalog[2].SetupSections)
			assert.False(t, catalog[0].CanAuthorizeAccount.Or(false))
			assert.False(t, catalog[1].CanAddEventSourceInput.Or(false))
		})
	}
}

// dataProviderOAuthForm starts the OAuth of an account of the made-up data Provider.
func dataProviderOAuthForm(faker *gofakeit.Faker) *siteapi.SiteStartConnectionOAuthInput {
	return &siteapi.SiteStartConnectionOAuthInput{
		ProviderID: "fixture-data", Name: faker.Company(),
		Authorization: siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(map[string]string{"tenant": "MainTenant", "zone": "north"}, map[string]string{"secret": "example-credential"})),
	}
}

func TestSiteDataProviderOAuthStartsAtTheAccount(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			env := dataProviders(t, mode)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceID: eid(fixtures.CourierID)}
			form := dataProviderOAuthForm(gofakeit.New(1))

			redirect, err := cora.SiteConnectionsCreateOAuthAttempt(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, "https://example.com/authorize?account=MainTenant", redirect.AuthorizationURL)
		})
	}
}

// The settings OAuth starts from are checked by the account's schema.
func TestSiteDataProviderOAuthRefusesSettingsAtTheirFields(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		for name, tc := range map[string]struct {
			settings siteapi.ConnectionAuthorizationInput
			fields   []string
		}{
			"no zone and no secret": {testhelper.SiteAccess(map[string]string{"tenant": "MainTenant"}, nil), []string{"authorization.values.zone", "authorization.secrets.secret"}},
			"a tenant with a space": {testhelper.SiteAccess(map[string]string{"tenant": "not a tenant", "zone": "north"}, map[string]string{"secret": "example-credential"}), []string{"authorization.values.tenant"}},
		} {
			t.Run(mode+"/"+name, func(t *testing.T) {
				env := dataProviders(t, mode)
				cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
				params := siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceID: eid(fixtures.CourierID)}
				form := dataProviderOAuthForm(gofakeit.New(1))
				form.Authorization = siteapi.NewOptConnectionAuthorizationInput(tc.settings)

				_, err := cora.SiteConnectionsCreateOAuthAttempt(t.Context(), form, params)

				refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
				fields := webhookRefusalFields(refusal.Fields)
				assert.ElementsMatch(t, tc.fields, fields)
			})
		}
	}
}

func TestSiteDataProviderOAuthRefusesAnIncompatibleProvider(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			env := dataProviders(t, mode)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceID: eid(fixtures.CourierID)}
			form := dataProviderOAuthForm(gofakeit.New(1))
			form.ProviderID = "incompatible-data"

			_, err := cora.SiteConnectionsCreateOAuthAttempt(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusServiceUnavailable)
		})
	}
}

// vonageLogoHash is the address of the logo of the vonage manifest: the hash of its bytes.
func vonageLogoHash() string {
	sum := sha256.Sum256(vonage.New(nil, "").Manifest.GetLogoPng())
	return hex.EncodeToString(sum[:])
}

func TestSiteProviderLogoIsAddressedByItsHash(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(remoteCatalog(t, []*integrationv1.ProviderManifest{vonage.New(nil, "").Manifest})))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: acme()}

	catalog, err := john.SiteConnectionsCatalog(t.Context(), params)

	require.NoError(t, err)
	require.Equal(t, []string{"vonage"}, providerCatalogIDs(catalog))
	assert.Equal(t, vonageLogoHash(), catalog[0].LogoHash)
}

func TestSiteProviderLogoFromRemoteCatalog(t *testing.T) {
	manifest := vonage.New(nil, "").Manifest
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(remoteCatalog(t, []*integrationv1.ProviderManifest{manifest})))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsLogoParams{WorkspaceID: acme(), Hash: vonageLogoHash()}

	result, err := john.SiteConnectionsLogo(t.Context(), params)

	require.NoError(t, err)
	logo, ok := result.(*siteapi.SiteConnectionsLogoOKHeaders)
	require.True(t, ok)
	data, err := io.ReadAll(logo.Response.Data)
	require.NoError(t, err)
	assert.Equal(t, manifest.GetLogoPng(), data)
	assert.Equal(t, `"`+params.Hash+`"`, logo.ETag)
	assert.Contains(t, logo.CacheControl, "private")
}

func TestSiteProviderLogoTheBrowserHasIsNotSentAgain(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(remoteCatalog(t, []*integrationv1.ProviderManifest{vonage.New(nil, "").Manifest})))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsLogoParams{WorkspaceID: acme(), Hash: vonageLogoHash(), IfNoneMatch: siteapi.NewOptString(`W/"` + vonageLogoHash() + `"`)}

	cached, err := john.SiteConnectionsLogo(t.Context(), params)

	require.NoError(t, err)
	assert.IsType(t, &siteapi.SiteConnectionsLogoNotModified{}, cached)
}

// regionalVonage is a manifest of another version of an adapter the app knows: a Capability the app does
// not know, which it does not require, and an account schema of its own.
func regionalVonage() *integrationv1.ProviderManifest {
	manifest := vonage.New(nil, "").Manifest
	manifest.Capabilities = []integrationv1.Capability{
		integrationv1.Capability_CAPABILITY_SMS_SEND,
		100,
	}
	manifest.DataSource = &integrationv1.DataSourceDefinition{ReceiveEvents: &integrationv1.EventReception{Mode: integrationv1.EventReceptionMode_EVENT_RECEPTION_MODE_FORWARDED}}
	manifest.AccountSchemaJson = `{
		"$schema":"https://json-schema.org/draft/2020-12/schema",
		"type":"object","additionalProperties":false,"x-identity":["apiKey"],"required":["apiKey","apiSecret","region"],
		"properties":{
			"apiKey":{"type":"string","writeOnly":true,"minLength":1,"default":"private-default"},
			"apiSecret":{"type":"string","writeOnly":true,"minLength":1,"pattern":"^[a-z-]+$"},
			"region":{"type":"string","oneOf":[{"const":"eu","title":"Europe"},{"const":"us","title":"United States"}]},
			"optional":{"type":"string","maxLength":0,"default":""},
			"alias":{"type":"string","maxLength":1,"examples":["😀"]}
		}
	}`
	return manifest
}

func TestSiteProviderCatalogIgnoresUnknownOptionalCapabilities(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(remoteCatalog(t, []*integrationv1.ProviderManifest{regionalVonage()})))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: acme()}

	catalog, err := john.SiteConnectionsCatalog(t.Context(), params)

	require.NoError(t, err)
	require.Equal(t, []string{"vonage"}, providerCatalogIDs(catalog))
	assert.Equal(t, []siteapi.ProviderCapability{siteapi.ProviderCapabilitySMSSend}, catalog[0].Capabilities)
	assert.Equal(t, siteapi.NewOptProviderSetup(siteapi.ProviderSetupEventSource), catalog[0].EventSourceSetup)
	assert.Equal(t, siteapi.ProviderSetupAccountSchema, catalog[0].Setup)
	assert.Contains(t, catalog[0].AccountSchema, `"region"`)
	assert.NotContains(t, catalog[0].AccountSchema, "private-default")
	assert.Contains(t, catalog[0].AccountSchema, `"default":""`)
	assert.Contains(t, catalog[0].UseSchemas["smsSend"], `"from"`)
}

// The account's settings are checked by the schema of the manifest: a choice, a pattern, a length, and
// which fields are secrets. The refusal names the field where it was sent and does not repeat the value.
func TestSiteConnectionsCreateRefusesSettingsTheSchemaDoesNotTake(t *testing.T) {
	for name, tc := range map[string]struct {
		settings     siteapi.ConnectionAuthorizationInput
		field, value string
	}{
		"none of the choices": {
			testhelper.SiteAccess(map[string]string{"region": "other"}, map[string]string{"apiKey": "fixture-key", "apiSecret": "fixture-secret"}),
			"authorization.values.region", "other",
		},
		"against the pattern": {
			testhelper.SiteAccess(map[string]string{"region": "eu"}, map[string]string{"apiKey": "fixture-key", "apiSecret": "Bad Secret 1"}),
			"authorization.secrets.apiSecret", "Bad Secret 1",
		},
		"over the length": {
			testhelper.SiteAccess(map[string]string{"region": "eu", "optional": "nonempty"}, map[string]string{"apiKey": "fixture-key", "apiSecret": "fixture-secret"}),
			"authorization.values.optional", "nonempty",
		},
		"a secret among the plain values": {
			testhelper.SiteAccess(map[string]string{"region": "eu", "apiSecret": "misplaced-secret"}, map[string]string{"apiKey": "fixture-key"}),
			"authorization.values.apiSecret", "misplaced-secret",
		},
		"a plain value among the secrets": {
			testhelper.SiteAccess(nil, map[string]string{"region": "misplaced-region", "apiKey": "fixture-key", "apiSecret": "fixture-secret"}),
			"authorization.secrets.region", "misplaced-region",
		},
		"a secret the schema does not name": {
			testhelper.SiteAccess(map[string]string{"region": "eu"}, map[string]string{"apiKey": "fixture-key", "apiSecret": "fixture-secret", "apiSecrett": "unnamed-secret"}),
			"authorization.secrets.apiSecrett", "unnamed-secret",
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(remoteCatalog(t, []*integrationv1.ProviderManifest{regionalVonage()})))
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
			form := fakeIntegrationAccountForm(gofakeit.New(1), "vonage", tc.settings, smsFirstSender("vonage"))

			_, err := cora.SiteConnectionsCreate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			fields := webhookRefusalFields(refusal.Fields)
			assert.Equal(t, []string{tc.field}, fields)
			message := testhelper.SiteMessage(refusal)
			assert.NotContains(t, message, tc.value)
			saved := connectionNamed(t, env, form.Name)
			assert.False(t, saved)
		})
	}
}

// courierAccount is the stored settings of Courier's Connection.
func courierAccount(t *testing.T, env *testhelper.TestEnv, connectionID int64) map[string]string {
	t.Helper()
	stored, err := env.Unscoped.Connection.Get(t.Context(), connectionID)
	require.NoError(t, err)
	raw, err := env.Cipher.Decrypt(stored.AuthorizationEncrypted)
	require.NoError(t, err)
	var settings map[string]string
	require.NoError(t, json.Unmarshal(raw, &settings))
	return settings
}

// A value of one character is one whatever its bytes.
func TestSiteConnectionsCreateStoresTheSettingsOfTheSchema(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(remoteCatalog(t, []*integrationv1.ProviderManifest{regionalVonage()})))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := fakeIntegrationAccountForm(gofakeit.New(1), "vonage",
		testhelper.SiteAccess(map[string]string{"region": "eu", "optional": "", "alias": "😀"}, map[string]string{"apiKey": "fixture-key", "apiSecret": "fixture-secret"}), smsFirstSender("vonage"))

	account, err := cora.SiteConnectionsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "vonage", account.ProviderID)
	stored := courierAccount(t, env, testhelper.Key(account.ID))
	assert.Equal(t, "eu", stored["region"])
	assert.Equal(t, "😀", stored["alias"])
}

// An update that leaves a secret out or blank keeps the saved one.
func TestSiteConnectionsUpdateKeepsTheSecretsItDoesNotName(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(remoteCatalog(t, []*integrationv1.ProviderManifest{regionalVonage()})))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.CourierID), ConnectionID: eid(fixtures.ConnectionCourierVonageID)}
	form := &siteapi.SiteUpdateConnectionInput{
		Name:          "Moved account",
		Authorization: siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(map[string]string{"region": "us"}, map[string]string{"apiKey": ""})),
	}

	updated, err := cora.SiteConnectionsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Name("Moved account"), updated.Name)
	stored := courierAccount(t, env, fixtures.ConnectionCourierVonageID)
	assert.Equal(t, map[string]string{"apiKey": "courier-vonage", "apiSecret": "courier-vonage-secret", "region": "us"}, stored)
	account, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionCourierVonageID)
	require.NoError(t, err)
	assert.Equal(t, "Moved account", account.Name)
}

// A field in the wrong map is refused whatever its value, and a blank one in the right map does not hide
// it: an edit never says that it saved an authorization it dropped.
func TestSiteConnectionsUpdateRefusesAFieldInTheWrongMap(t *testing.T) {
	for name, tc := range map[string]struct {
		authorization siteapi.ConnectionAuthorizationInput
		field         string
	}{
		"a secret among the values, blank among the secrets": {
			testhelper.SiteAccess(map[string]string{"apiKey": "misplaced"}, map[string]string{"apiKey": ""}), "authorization.values.apiKey",
		},
		"a blank secret among the values": {testhelper.SiteAccess(map[string]string{"apiKey": ""}, nil), "authorization.values.apiKey"},
		"a blank value among the secrets": {testhelper.SiteAccess(nil, map[string]string{"region": ""}), "authorization.secrets.region"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(remoteCatalog(t, []*integrationv1.ProviderManifest{regionalVonage()})))
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.CourierID), ConnectionID: eid(fixtures.ConnectionCourierVonageID)}
			form := &siteapi.SiteUpdateConnectionInput{Name: "Moved account", Authorization: siteapi.NewOptConnectionAuthorizationInput(tc.authorization)}

			_, err := cora.SiteConnectionsUpdate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{tc.field}, webhookRefusalFields(refusal.Fields))
			account, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionCourierVonageID)
			require.NoError(t, err)
			assert.NotEqual(t, "Moved account", account.Name)
		})
	}
}

// An edit whose fields are all blank changes the name alone.
func TestSiteConnectionsUpdateWithABlankAuthorizationKeepsIt(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(remoteCatalog(t, []*integrationv1.ProviderManifest{regionalVonage()})))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.CourierID), ConnectionID: eid(fixtures.ConnectionCourierVonageID)}
	form := &siteapi.SiteUpdateConnectionInput{
		Name:          "Moved account",
		Authorization: siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(map[string]string{"region": ""}, map[string]string{"apiKey": ""})),
	}

	updated, err := cora.SiteConnectionsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Name("Moved account"), updated.Name)
	stored := courierAccount(t, env, fixtures.ConnectionCourierVonageID)
	assert.Equal(t, map[string]string{"apiKey": "courier-vonage", "apiSecret": "courier-vonage-secret"}, stored)
}

// strictVonage is a manifest whose schema has a rule of the whole object and a format.
func strictVonage() *integrationv1.ProviderManifest {
	manifest := vonage.New(nil, "").Manifest
	manifest.AccountSchemaJson = `{
		"$schema":"https://json-schema.org/draft/2020-12/schema",
		"type":"object","additionalProperties":false,"x-identity":["apiKey"],"required":["apiKey","apiSecret"],
		"not":{"required":["apiKey"],"properties":{"apiKey":{"const":"reserved"}}},
		"properties":{
			"apiKey":{"type":"string","writeOnly":true},
			"apiSecret":{"type":"string","writeOnly":true},
			"contact":{"type":"string","title":"Contact email","format":"email"}
		}
	}`
	return manifest
}

func TestSiteConnectionIsRefusedAsAWholeAndByFormat(t *testing.T) {
	for name, tc := range map[string]struct {
		settings siteapi.ConnectionAuthorizationInput
		field    string
		message  string
	}{
		// A rule of the whole schema that names no property refuses the settings as a whole.
		"as a whole": {testhelper.SiteAccess(nil, map[string]string{"apiKey": "reserved", "apiSecret": "fixture-secret"}), "authorization.values", "These settings do not fit together: check each against the Provider's instructions"},
		// The server asserts `format`, as the frontend does, and words the field by its title.
		"by format": {
			testhelper.SiteAccess(map[string]string{"contact": "not-an-address"}, map[string]string{"apiKey": "fixture-key", "apiSecret": "fixture-secret"}),
			"authorization.values.contact", "Contact email must be a valid email",
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(remoteCatalog(t, []*integrationv1.ProviderManifest{strictVonage()})))
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
			form := fakeIntegrationAccountForm(gofakeit.New(1), "vonage", tc.settings, smsFirstSender("vonage"))

			_, err := cora.SiteConnectionsCreate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, map[string]string{tc.field: tc.message}, map[string]string(refusal.Fields))
			saved := connectionNamed(t, env, form.Name)
			assert.False(t, saved)
		})
	}
}

func TestSiteConnectionIsTakenWhenItsSettingsMeetTheFormat(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(remoteCatalog(t, []*integrationv1.ProviderManifest{strictVonage()})))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := fakeIntegrationAccountForm(gofakeit.New(1), "vonage",
		testhelper.SiteAccess(map[string]string{"contact": "ops@example.com"}, map[string]string{"apiKey": "fixture-key", "apiSecret": "fixture-secret"}), smsFirstSender("vonage"))

	account, err := cora.SiteConnectionsCreate(t.Context(), form, params)

	require.NoError(t, err)
	stored := courierAccount(t, env, testhelper.Key(account.ID))
	assert.Equal(t, "ops@example.com", stored["contact"])
}

func TestSiteProviderCatalogSaysWhyASchemaCannotBeTaken(t *testing.T) {
	const draft = `"$schema":"https://json-schema.org/draft/2020-12/schema",`
	cases := []struct {
		id       string
		schema   string
		problem  siteapi.ProviderSchemaProblem
		property string
	}{
		{"does-not-compile", `{` + draft + `"type":"object","properties":{"a":{"type":"string","pattern":"("}}}`, siteapi.ProviderSchemaProblemDoesNotCompile, ""},
		{"too-large", `{` + draft + `"description":"` + strings.Repeat("x", 33<<10) + `","type":"object","properties":{"a":{"type":"string"}}}`, siteapi.ProviderSchemaProblemTooLarge, ""},
		{"root-not-object", `{` + draft + `"type":"object"}`, siteapi.ProviderSchemaProblemRootNotObject, ""},
		{"root-not-closed", `{` + draft + `"type":"object","additionalProperties":true,"properties":{"a":{"type":"string"}}}`, siteapi.ProviderSchemaProblemRootNotClosed, ""},
		{"not-a-string", `{` + draft + `"type":"object","properties":{"a":{"type":"integer"}}}`, siteapi.ProviderSchemaProblemPropertyNotString, "a"},
		{"odd-name", `{` + draft + `"type":"object","properties":{"bad-name":{"type":"string"}}}`, siteapi.ProviderSchemaProblemPropertyNameNotPlain, "bad-name"},
		{"ghost-required", `{` + draft + `"type":"object","required":["ghost"],"properties":{"a":{"type":"string"}}}`, siteapi.ProviderSchemaProblemRequiredNotDeclared, "ghost"},
	}
	manifests := make([]*integrationv1.ProviderManifest, 0, len(cases)+1)
	for _, c := range cases {
		manifest := proto.CloneOf(vonage.New(nil, "").Manifest)
		manifest.ProviderId, manifest.AccountSchemaJson = c.id, c.schema
		manifests = append(manifests, manifest)
	}
	fine := proto.CloneOf(vonage.New(nil, "").Manifest)
	fine.ProviderId, fine.AccountSchemaJson = "fine", `{`+draft+`"type":"object","required":["a"],"properties":{"a":{"type":"string","oneOf":[{"const":"x","title":"X"}]}}}`
	manifests = append(manifests, fine)
	secretTopic := proto.CloneOf(fine)
	secretTopic.ProviderId = "secret-topic"
	secretTopic.DataSource = &integrationv1.DataSourceDefinition{SubscriptionTopics: []*integrationv1.SubscriptionTopic{{
		Id: "ticket-closed", DisplayName: "Ticket closed",
		ParametersSchemaJson: `{` + draft + `"type":"object","properties":{"key":{"type":"string","writeOnly":true}}}`,
	}}}
	manifests = append(manifests, secretTopic)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(remoteCatalog(t, manifests)))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: acme()}

	catalog, err := john.SiteConnectionsCatalog(t.Context(), params)

	require.NoError(t, err)
	entries := lo.SliceToMap(catalog, func(entry siteapi.SiteProviderCatalogEntry) (string, siteapi.SiteProviderCatalogEntry) {
		return entry.ProviderID, entry
	})
	for _, c := range cases {
		entry := entries[c.id]
		assert.Equal(t, siteapi.ProviderSetupUnsupportedProvider, entry.Setup, c.id)
		reason, present := entry.Unsupported.Get()
		require.True(t, present, c.id)
		assert.Equal(t, c.problem, reason.Problem, c.id)
		assert.Equal(t, c.property, reason.Property.Or(""), c.id)
	}
	// The contract carries a topic's parameters as plain values, so none may be a secret.
	assert.Equal(t, siteapi.ProviderSetupUnsupportedProvider, entries["secret-topic"].Setup)
	assert.Equal(t, "key", entries["secret-topic"].Unsupported.Value.Property.Or(""))
	assert.Equal(t, siteapi.ProviderSetupAccountSchema, entries["fine"].Setup)
	assert.False(t, entries["fine"].Unsupported.IsSet())
}

func providerCatalogIDs(catalog []siteapi.SiteProviderCatalogEntry) []string {
	ids := make([]string, 0, len(catalog))
	for i := range catalog {
		ids = append(ids, catalog[i].ProviderID)
	}
	return ids
}

type catalogExecutor struct {
	integrationexecutor.Registry

	providers []*integrationv1.ProviderManifest
}

func (e *catalogExecutor) CheckConnection(context.Context, *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	return &integrationv1.CheckConnectionResponse{Access: integrationv1.CheckState_CHECK_STATE_AVAILABLE, AccountId: "fixture-account"}, nil
}

func (e *catalogExecutor) OAuth(_ context.Context, req *integrationv1.OAuthRequest) (*integrationv1.OAuthResponse, error) {
	return &integrationv1.OAuthResponse{
		AuthorizationUrl: applink.At("https://example.com/authorize").With(url.Values{"account": {req.GetAccount().GetId()}}).String(),
	}, nil
}

func (e *catalogExecutor) ListProviders(context.Context) ([]*integrationv1.ProviderManifest, error) {
	return e.providers, nil
}

func remoteCatalog(t *testing.T, manifests []*integrationv1.ProviderManifest) providerexec.Executor {
	t.Helper()
	listener := bufconn.Listen(64 * 1024)
	server := grpc.NewServer()
	integrationexecutor.RegisterServer(server, &catalogExecutor{providers: manifests})
	serveErr := make(chan error, 1)
	go func() {
		serveErr <- server.Serve(listener)
	}()
	t.Cleanup(func() {
		server.Stop()
		assert.NoError(t, <-serveErr)
	})
	conn, err := grpc.NewClient("passthrough:///fixture-executor",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, conn.Close()) })
	return integrationexecutor.NewRemote(conn)
}
