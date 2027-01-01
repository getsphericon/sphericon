package site_test

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteCatalogOffersTheSameBundledProvidersInBothExecutionModes(t *testing.T) {
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: acme()}
	embedded := testhelper.Setup(t, testhelper.WithConfig(func(cfg *config.Config) {
		cfg.ProviderExecution = config.ProviderExecution{Allowed: []string{"plivo", "segment"}}
	}))

	local, err := embedded.SiteActor(t, fixtures.OwnerJohnEmail).SiteConnectionsCatalog(t.Context(), params)
	require.NoError(t, err)
	available := func(entries []siteapi.SiteProviderCatalogEntry) []siteapi.SiteProviderCatalogEntry {
		return lo.Filter(entries, func(entry siteapi.SiteProviderCatalogEntry, _ int) bool {
			return entry.ProviderID == "plivo" || entry.ProviderID == "segment"
		})
	}
	require.Equal(t, []string{"plivo", "segment"}, providerCatalogIDs(available(local)))

	bundled, err := bundledcatalog.New(bundledcatalog.Options{})
	require.NoError(t, err)
	router, err := providerexecutor.New(integrationexecutor.NewRegistry(),
		map[string]providerexec.Executor{"service": integrationstest.Remote(t, bundled)},
		providerexecutor.Policy{
			Now:                time.Now,
			Allowed:            []string{"plivo", "segment"},
			Routes:             map[string]string{"plivo": "service", "segment": "service"},
			CachePath:          filepath.Join(t.TempDir(), "catalog.json"),
			CheckCompatibility: connections.CheckManifest,
		})
	require.NoError(t, err)
	remote := testhelper.Setup(t, testhelper.WithProviderExecutor(router))
	executedRemotely, err := remote.SiteActor(t, fixtures.OwnerJohnEmail).SiteConnectionsCatalog(t.Context(), params)
	require.NoError(t, err)
	assert.Equal(t, available(local), available(executedRemotely))
	twilio, found := lo.Find(local, func(entry siteapi.SiteProviderCatalogEntry) bool {
		return entry.ProviderID == "twilio"
	})
	require.True(t, found, "a restricted provider remains visible for inspection")
	assert.Equal(t, siteapi.ProviderSetupRestricted, twilio.Setup)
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
		{
			ProviderId: "vonage", DisplayName: "Remote Vonage", SettingsVersion: 1, SettingsVersionsRead: []uint32{1},
			DocumentationUrl:     "javascript:alert(1)",
			IconUrl:              "data:image/svg+xml,<svg></svg>",
			LogoPng:              []byte("<svg></svg>"),
			Capabilities:         []integrationv1.Capability{integrationv1.Capability_CAPABILITY_SMS_SEND, 100},
			RequiredCapabilities: []integrationv1.Capability{100},
		},
	})
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(remote))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	catalog, err := actor.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: workspaceID})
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

	_, err = actor.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		ProviderID:    "vonage",
		Name:          "Should not connect",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
		Sender:        smsFirstSender("vonage"),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspaceID})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestSiteCatalogOffersWorkflowGuidesToAMember(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.InitechMemberMaxEmail)
	catalog, err := member.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID),
	})
	require.NoError(t, err)
	entries := lo.SliceToMap(catalog, func(entry siteapi.SiteProviderCatalogEntry) (string, siteapi.SiteProviderCatalogEntry) {
		return entry.ProviderID, entry
	})
	for _, want := range []struct {
		id, name, action string
	}{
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

func TestSiteDataProviderCatalogDescribesIndependentSetupSections(t *testing.T) {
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
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			registry := integrationexecutor.NewRegistry()
			for _, manifest := range []*integrationv1.ProviderManifest{multi, incompatible, guide, forwarded} {
				require.NoError(t, registry.Register(catalogDataProvider{manifest: manifest}.Provider()))
			}
			executor := accountCapabilityExecutor(t, registry, mode == "grpc")
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor), testhelper.WithConfig(func(cfg *config.Config) {
				cfg.ProviderOAuthApps = config.ProviderOAuthApps{"fixture-data": {ClientID: "fixture-client", ClientSecret: "fixture-secret"}}
			}))
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			catalog, err := owner.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: acme()})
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

			// test writes: start OAuth for a discovered account and reject an incompatible setup.
			request := &siteapi.SiteStartConnectionOAuthInput{
				ProviderID: offered.ProviderID, Name: "Main",
				Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"tenant": "MainTenant"}),
			}
			oauthParams := siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceID: acme()}
			_, err = owner.SiteConnectionsCreateOAuthAttempt(t.Context(), request, oauthParams)
			problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.ElementsMatch(t, []string{"authorization.zone", "authorization.secret"}, webhookRefusalFields(problem.Fields))
			request.Authorization.Value["zone"], request.Authorization.Value["secret"] = "north", "example-credential"
			redirect, err := owner.SiteConnectionsCreateOAuthAttempt(t.Context(), request, oauthParams)
			require.NoError(t, err)
			assert.Equal(t, "https://example.com/authorize?account=MainTenant", redirect.AuthorizationURL)
			request.Authorization.Value["tenant"] = "not a tenant"
			_, err = owner.SiteConnectionsCreateOAuthAttempt(t.Context(), request, oauthParams)
			problem = testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{"authorization.tenant"}, webhookRefusalFields(problem.Fields))
			request.Authorization.Value["tenant"] = "main"
			request.ProviderID = refused.ProviderID
			_, err = owner.SiteConnectionsCreateOAuthAttempt(t.Context(), request, oauthParams)
			testhelper.SiteRefusal(t, err, http.StatusServiceUnavailable)

			member := env.SiteActor(t, fixtures.InitechMemberMaxEmail)
			workspaceID := testhelper.EID[siteapi.EntityID](fixtures.InitechID)
			memberCatalog, err := member.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: workspaceID})
			require.NoError(t, err)
			require.Equal(t, []string{"fixture-data", "fixture-feed", "fixture-guide", "incompatible-data"}, providerCatalogIDs(memberCatalog))
			assert.Equal(t, offered.SetupSections, memberCatalog[0].SetupSections)
			assert.Equal(t, instruction.SetupSections, memberCatalog[2].SetupSections)
			assert.False(t, memberCatalog[0].CanAuthorizeAccount.Or(false))
			assert.False(t, memberCatalog[1].CanAddEventSourceInput.Or(false))
		})
	}
}

func TestSiteProviderLogoFromRemoteCatalog(t *testing.T) {
	manifest := vonage.New(nil, "").Manifest
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(remoteCatalog(t, []*integrationv1.ProviderManifest{manifest})))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	catalog, err := actor.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	require.Equal(t, []string{"vonage"}, providerCatalogIDs(catalog))
	require.NotEmpty(t, catalog[0].LogoHash)
	params := siteapi.SiteConnectionsLogoParams{WorkspaceID: workspaceID, Hash: catalog[0].LogoHash}
	result, err := actor.SiteConnectionsLogo(t.Context(), params)
	require.NoError(t, err)
	logo, ok := result.(*siteapi.SiteConnectionsLogoOKHeaders)
	require.True(t, ok)
	data, err := io.ReadAll(logo.Response.Data)
	require.NoError(t, err)
	require.Equal(t, manifest.GetLogoPng(), data)
	require.Equal(t, `"`+params.Hash+`"`, logo.ETag)
	require.Contains(t, logo.CacheControl, "private")
	params.IfNoneMatch = siteapi.NewOptString("W/" + logo.ETag)
	cached, err := actor.SiteConnectionsLogo(t.Context(), params)
	require.NoError(t, err)
	require.IsType(t, &siteapi.SiteConnectionsLogoNotModified{}, cached)
	params.Hash = "missing"
	_, err = actor.SiteConnectionsLogo(t.Context(), params)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteProviderCatalogIgnoresUnknownOptionalCapabilities(t *testing.T) {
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
	remote := remoteCatalog(t, []*integrationv1.ProviderManifest{manifest})
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(remote))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	catalog, err := actor.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	require.Equal(t, []string{"vonage"}, providerCatalogIDs(catalog))
	assert.Equal(t, []siteapi.ProviderCapability{siteapi.ProviderCapabilitySMSSend}, catalog[0].Capabilities)
	assert.Equal(t, siteapi.NewOptProviderSetup(siteapi.ProviderSetupEventSource), catalog[0].EventSourceSetup)
	assert.Equal(t, siteapi.ProviderSetupAccountSchema, catalog[0].Setup)
	assert.Contains(t, catalog[0].AccountSchema, `"region"`)
	assert.NotContains(t, catalog[0].AccountSchema, "private-default")
	assert.Contains(t, catalog[0].AccountSchema, `"default":""`)
	assert.Contains(t, catalog[0].UseSchemas["smsSend"], `"from"`)

	createParams := siteapi.SiteConnectionsCreateParams{WorkspaceID: workspaceID}
	input := siteapi.SiteCreateConnectionInput{
		ProviderID:    "vonage",
		Name:          "Optional capability account",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret", "region": "other"},
		Sender:        smsFirstSender("vonage"),
	}
	_, err = actor.SiteConnectionsCreate(t.Context(), &input, createParams)
	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"authorization.region"}, webhookRefusalFields(refusal.Fields))
	assert.NotContains(t, testhelper.SiteMessage(refusal), "other")

	input.Authorization["region"] = "eu"
	input.Authorization["apiSecret"] = "Bad Secret 1"
	_, err = actor.SiteConnectionsCreate(t.Context(), &input, createParams)
	refusal = testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"authorization.apiSecret"}, webhookRefusalFields(refusal.Fields))
	input.Authorization["apiSecret"] = "fixture-secret"

	input.Authorization["optional"] = "nonempty"
	_, err = actor.SiteConnectionsCreate(t.Context(), &input, createParams)
	refusal = testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"authorization.optional"}, webhookRefusalFields(refusal.Fields))
	input.Authorization["optional"] = ""
	input.Authorization["alias"] = "😀"

	// test writes: configure an account with the additional field and update it while keeping its secrets.
	input.Authorization["region"] = "eu"
	account, err := actor.SiteConnectionsCreate(t.Context(), &input, createParams)
	require.NoError(t, err)
	assert.Equal(t, "vonage", account.ProviderID)
	update := siteapi.SiteUpdateConnectionInput{
		Name:          "Moved account",
		Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"region": "us", "apiKey": ""}),
	}
	updated, err := actor.SiteConnectionsUpdate(t.Context(), &update, siteapi.SiteConnectionsUpdateParams{WorkspaceID: workspaceID, ConnectionID: account.ID})
	require.NoError(t, err)
	assert.Equal(t, update.Name, updated.Name)
}

func TestSiteConnectionIsRefusedAsAWholeAndByFormatWithoutAField(t *testing.T) {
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
	remote := remoteCatalog(t, []*integrationv1.ProviderManifest{manifest})
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(remote))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	create := func(authorization siteapi.ConnectionSettings) (*siteapi.ConnectionResource, error) {
		return actor.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
			ProviderID: "vonage", Name: "Whole refusal", Authorization: authorization, Sender: smsFirstSender("vonage"),
		}, siteapi.SiteConnectionsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	}
	// A rule of the whole schema that names no property refuses the settings as a whole.
	_, err := create(siteapi.ConnectionSettings{"apiKey": "reserved", "apiSecret": "fixture-secret"})
	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"authorization"}, webhookRefusalFields(refusal.Fields))
	// The server asserts `format`, as the frontend does, and words the field by its title.
	_, err = create(siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret", "contact": "not-an-address"})
	refusal = testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"authorization.contact"}, webhookRefusalFields(refusal.Fields))
	assert.Equal(t, "Contact email must be a valid email", map[string]string(refusal.Fields)["authorization.contact"])
	assert.NotContains(t, testhelper.SiteMessage(refusal), "not-an-address")
	// test writes: settings the schema takes.
	_, err = create(siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret", "contact": "ops@example.com"})
	require.NoError(t, err)
}

func TestSiteProviderCatalogRejectsSchemasTheAppCannotTake(t *testing.T) {
	const draft = `"$schema":"https://json-schema.org/draft/2020-12/schema",`
	withSchema := func(id, schema string) *integrationv1.ProviderManifest {
		manifest := proto.CloneOf(vonage.New(nil, "").Manifest)
		manifest.ProviderId, manifest.AccountSchemaJson = id, schema
		return manifest
	}
	remote := remoteCatalog(t, []*integrationv1.ProviderManifest{
		withSchema("does-not-compile", `{`+draft+`"type":"object","properties":{"a":{"type":"string","pattern":"("}}}`),
		withSchema("not-a-string", `{`+draft+`"type":"object","properties":{"a":{"type":"integer"}}}`),
		withSchema("fine", `{`+draft+`"type":"object","required":["a"],"properties":{"a":{"type":"string","oneOf":[{"const":"x","title":"X"}]}}}`),
	})
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(remote))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	catalog, err := actor.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	setups := lo.SliceToMap(catalog, func(entry siteapi.SiteProviderCatalogEntry) (string, siteapi.ProviderSetup) {
		return entry.ProviderID, entry.Setup
	})
	assert.Equal(t, siteapi.ProviderSetupUnsupportedProvider, setups["does-not-compile"])
	assert.Equal(t, siteapi.ProviderSetupUnsupportedProvider, setups["not-a-string"])
	assert.NotEqual(t, siteapi.ProviderSetupUnsupportedProvider, setups["fine"])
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
	fine.ProviderId, fine.AccountSchemaJson = "fine", `{`+draft+`"type":"object","properties":{"a":{"type":"string"}}}`
	manifests = append(manifests, fine)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(remoteCatalog(t, manifests)))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	catalog, err := actor.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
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
	_, present := entries["fine"].Unsupported.Get()
	assert.False(t, present)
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
