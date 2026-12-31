package site_test

import (
	"context"
	"net/http"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type senderOptionProvider struct{}

func (p senderOptionProvider) Provider() providerexec.Provider {
	// An empty Registry answers what no test asks of it as unsupported.
	return providerexec.Provider{Manifest: p.Manifest(), Options: p, SMS: integrationexecutor.NewRegistry(), Callbacks: integrationexecutor.NewRegistry(), Connection: integrationexecutor.NewRegistry()}
}

func (senderOptionProvider) Manifest() *integrationv1.ProviderManifest {
	manifest := vonage.New(nil, "").Manifest
	manifest.UseSchemasJson[integrationv1.Capability_CAPABILITY_SMS_SEND.String()] = `{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type": "object", "additionalProperties": false, "required": ["region", "from"], "x-identity": ["from"],
		"properties": {
			"region": {"type": "string", "oneOf": [{"const": "east", "title": "East"}, {"const": "west", "title": "West"}]},
			"from": {"type": "string", "x-options": {"source": "senders", "dependsOn": ["region"]}}
		}
	}`
	return manifest
}

func (senderOptionProvider) ListOptions(_ context.Context, req *integrationv1.ListOptionsRequest) (*integrationv1.ListOptionsResponse, error) {
	if req.GetSource() != "senders" || req.GetAccount().GetCredentials().GetValues()["apiKey"] != "fixture-key" ||
		req.GetAccount().GetCredentials().GetValues()["apiSecret"] != "fixture-secret" || len(req.GetAccount().GetCredentials().GetValues()) != 2 ||
		req.GetDependencies()["region"] != "east" || (req.GetSelectedValue() != "" && req.GetSelectedValue() != "EastShop") {
		return &integrationv1.ListOptionsResponse{}, nil
	}
	return &integrationv1.ListOptionsResponse{Options: []*integrationv1.ResourceOption{{Value: "EastShop", Label: "East shop"}}}, nil
}

func TestSiteSenderOptionsRejectsSelectionAfterDependencyChange(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(senderOptionProvider{}.Provider()))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	catalog, err := actor.SiteConnectionsCatalog(ctx, siteapi.SiteConnectionsCatalogParams{WorkspaceID: workspace})
	require.NoError(t, err)
	require.Equal(t, []string{"vonage"}, providerCatalogIDs(catalog))
	assert.Contains(t, catalog[0].UseSchemas["smsSend"], `"dependsOn": ["region"]`)
	// test writes: configure an account for the dependent sender setup.
	account, err := actor.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderID:    "vonage",
		Name:          "Options fixture",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
		Sender:        firstSenderOf("vonage", siteapi.IntegrationChannelSMS, siteapi.SiteSenderValues{"region": "east", "from": "EastShop"}),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	params := siteapi.SiteConnectionsSenderOptionsParams{WorkspaceID: workspace, ConnectionID: account.ID}
	east := siteapi.NewOptIntegrationOptionDependencies(siteapi.IntegrationOptionDependencies{"region": "east"})
	west := siteapi.NewOptIntegrationOptionDependencies(siteapi.IntegrationOptionDependencies{"region": "west"})
	page, err := actor.SiteConnectionsSenderOptions(ctx, &siteapi.ConnectionOptionsInput{Channel: siteapi.IntegrationChannelSMS, Field: "from", Dependencies: east}, params)
	require.NoError(t, err)
	require.Equal(t, []siteapi.ConnectionOption{{Value: "EastShop", Label: "East shop"}}, page.Options)
	page, err = actor.SiteConnectionsSenderOptions(ctx, &siteapi.ConnectionOptionsInput{Channel: siteapi.IntegrationChannelSMS, Field: "from", Dependencies: west}, params)
	require.NoError(t, err)
	require.Empty(t, page.Options)

	create := func(settings siteapi.SiteSenderValues) (*siteapi.SiteIntegrationResource, error) {
		return actor.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
			Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
				smsSender("vonage", account.ID, settings),
			)},
		}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: workspace})
	}
	_, err = create(siteapi.SiteSenderValues{"region": "west", "from": "EastShop"})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"config.values.from"}, webhookRefusalFields(problem.Fields))
	// The account was saved with the sender its dependency authorizes.
	sender := senderOfAccount(t.Context(), t, actor, workspace, account.ID)
	require.Equal(t, siteapi.SiteSenderValues{"region": "east", "from": "EastShop"}, sender.Config.OneOf.SiteGenericConfig.Values)
}

func TestSiteSenderOptionsLookupChecksItsDependencies(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(senderOptionProvider{}.Provider()))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	// test writes: configure an account for the dependent sender setup.
	account, err := actor.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderID: "vonage", Name: "Options fixture",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
		Sender:        firstSenderOf("vonage", siteapi.IntegrationChannelSMS, siteapi.SiteSenderValues{"region": "east", "from": "EastShop"}),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	params := siteapi.SiteConnectionsSenderOptionsParams{WorkspaceID: workspace, ConnectionID: account.ID}
	lookup := func(dependencies siteapi.IntegrationOptionDependencies) error {
		_, err := actor.SiteConnectionsSenderOptions(ctx, &siteapi.ConnectionOptionsInput{
			Channel: siteapi.IntegrationChannelSMS, Field: "from",
			Dependencies: siteapi.NewOptIntegrationOptionDependencies(dependencies),
		}, params)
		return err
	}
	// A dependency outside its list, one missing, and the looked-up field itself are refused.
	testhelper.SiteRefusal(t, lookup(siteapi.IntegrationOptionDependencies{"region": "north"}), http.StatusBadRequest)
	testhelper.SiteRefusal(t, lookup(siteapi.IntegrationOptionDependencies{}), http.StatusBadRequest)
	looked := testhelper.SiteRefusal(t, lookup(siteapi.IntegrationOptionDependencies{"region": "east", "from": "EastShop"}), http.StatusBadRequest)
	assert.Equal(t, []string{"dependencies.from"}, webhookRefusalFields(looked.Fields))
	require.NoError(t, lookup(siteapi.IntegrationOptionDependencies{"region": "east"}))
}

func TestSiteSenderIsRefusedByItsUseSchemaNamingTheField(t *testing.T) {
	env := testhelper.Setup(t)
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	// test writes: configure a Vonage account for its sender.
	account, err := actor.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderID: "vonage", Name: "Sender fixture",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
		Sender:        smsFirstSender("vonage"),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	create := func(settings siteapi.SiteSenderValues) (*siteapi.SiteIntegrationResource, error) {
		return actor.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
			Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
				smsSender("vonage", account.ID, settings),
			)},
		}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: workspace})
	}
	// test writes: a sender the schema refuses, then one it takes.
	_, err = create(siteapi.SiteSenderValues{"from": "has!"})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(problem.Fields), "config.values.from")
	_, err = create(siteapi.SiteSenderValues{})
	problem = testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(problem.Fields), "config.values.from")
	sender, err := create(siteapi.SiteSenderValues{"from": "Globex"})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteSenderValues{"from": "Globex"}, sender.Config.OneOf.SiteGenericConfig.Values)
}

const directoryProviderID = "fixture-directory"

type directoryProvider struct{}

func (p directoryProvider) Provider() providerexec.Provider {
	// An empty Registry answers what no test asks of it as unsupported.
	return providerexec.Provider{Manifest: p.Manifest(), Connection: p, Options: p, Email: integrationexecutor.NewRegistry()}
}

func (directoryProvider) Manifest() *integrationv1.ProviderManifest {
	return &integrationv1.ProviderManifest{
		ProviderId: directoryProviderID, DisplayName: "Directory Mail", SettingsVersion: 1, SettingsVersionsRead: []uint32{1},
		Maturity:     integrationv1.Maturity_MATURITY_STABLE,
		Capabilities: []integrationv1.Capability{integrationv1.Capability_CAPABILITY_EMAIL_SEND},
		AccountSchemaJson: `{
			"type":"object","additionalProperties":false,"required":["passphrase"],
			"properties":{"passphrase":{"type":"string","title":"Directory key","writeOnly":true}}
		}`,
		UseSchemasJson: map[string]string{integrationv1.Capability_CAPABILITY_EMAIL_SEND.String(): `{
			"type":"object","additionalProperties":false,"required":["territory","mailbox"],"x-identity":["mailbox"],"x-checked":["desk"],
			"properties":{
				"territory":{"type":"string","title":"Territory","enum":["north","south","offline"]},
				"mailbox":{"type":"string","title":"Directory mailbox","x-options":{"source":"directory","dependsOn":["territory"]}},
				"desk":{"type":"string","title":"Desk label"}
			},
			"if":{"required":["territory"],"properties":{"territory":{"const":"north"}}},
			"then":{"required":["desk"]}
		}`},
	}
}

func (directoryProvider) ListOptions(_ context.Context, req *integrationv1.ListOptionsRequest) (*integrationv1.ListOptionsResponse, error) {
	if req.GetSource() != "directory" || req.GetAccount().GetCredentials().GetValues()["passphrase"] != "directory-key" || len(req.GetDependencies()) != 1 {
		return &integrationv1.ListOptionsResponse{}, nil
	}
	if req.GetSelectedValue() != "" && (req.GetSearch() != "" || req.GetPageToken() != "") {
		return &integrationv1.ListOptionsResponse{}, nil
	}
	switch req.GetDependencies()["territory"] {
	case "south":
		if req.GetSelectedValue() != "" {
			return &integrationv1.ListOptionsResponse{Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_PERMISSION_DENIED}}, nil
		}
	case "offline":
		return &integrationv1.ListOptionsResponse{Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE}}, nil
	case "north":
		const first, second = "news@example.com", "updates@example.com"
		switch {
		case req.GetSelectedValue() == first:
			return &integrationv1.ListOptionsResponse{Options: []*integrationv1.ResourceOption{{Value: first, Label: "News"}}}, nil
		case req.GetSelectedValue() == second || req.GetSelectedValue() == "" && req.GetPageToken() == "next" && req.GetSearch() == "letters":
			return &integrationv1.ListOptionsResponse{Options: []*integrationv1.ResourceOption{{Value: second, Label: "Updates"}}}, nil
		case req.GetSelectedValue() == "" && req.GetPageToken() == "" && req.GetSearch() == "letters":
			return &integrationv1.ListOptionsResponse{Options: []*integrationv1.ResourceOption{{Value: first, Label: "News"}}, NextPageToken: "next"}, nil
		}
	}
	return &integrationv1.ListOptionsResponse{}, nil
}

func (directoryProvider) CheckConnection(_ context.Context, req *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	report := &integrationv1.CheckConnectionResponse{
		Access: integrationv1.CheckState_CHECK_STATE_AVAILABLE,
		Features: []*integrationv1.FeatureCheck{{
			Capability:   integrationv1.Capability_CAPABILITY_EMAIL_SEND,
			Availability: integrationv1.CheckState_CHECK_STATE_AVAILABLE,
		}},
	}
	if req.GetUseSettings()["desk"] == "Visitor desk" {
		report.Warnings = []*integrationv1.CheckWarning{{
			Code: integrationv1.CheckWarningCode_CHECK_WARNING_CODE_SETTING_NOT_FOUND, Property: "desk",
		}}
	}
	return report, nil
}

func TestSiteDirectorySenderUsesSchemaAndExactAccountOptions(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(directoryProvider{}.Provider()))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
	actor := env.SiteActor(t, fixtures.AdminAliceEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	create := func(values siteapi.SiteSenderValues) (*siteapi.ConnectionResource, error) {
		return actor.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
			ProviderID: directoryProviderID, Name: "Directory account",
			Authorization: siteapi.ConnectionSettings{"passphrase": "directory-key"},
			Sender:        firstSenderOf(directoryProviderID, siteapi.IntegrationChannelEmail, values),
		}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	}
	// test writes: try a stale mailbox and configure a Connection with an offered identity.
	_, err := create(siteapi.SiteSenderValues{"territory": "south", "mailbox": "news@example.com"})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(problem.Fields), "sender.config.values.mailbox")

	_, err = create(siteapi.SiteSenderValues{"territory": "north", "mailbox": "news@example.com"})
	problem = testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(problem.Fields), "sender.config.values.desk")

	account, err := create(siteapi.SiteSenderValues{"territory": "north", "mailbox": "updates@example.com", "desk": "Visitor desk"})
	require.NoError(t, err)
	sender := senderOfAccount(ctx, t, actor, workspace, account.ID)
	assert.Equal(t, "updates@example.com", sender.Config.OneOf.SiteGenericConfig.Address)
	assert.Equal(t, []siteapi.SenderWarning{{Code: siteapi.SenderWarningCodeSettingNotFound, Property: "desk"}}, sender.Warnings)

	lookup := func(territory, search, cursor string) (*siteapi.ConnectionOptionsPage, error) {
		return actor.SiteConnectionsSenderOptions(ctx, &siteapi.ConnectionOptionsInput{
			Channel: siteapi.IntegrationChannelEmail, Field: "mailbox",
			Dependencies: siteapi.NewOptIntegrationOptionDependencies(siteapi.IntegrationOptionDependencies{"territory": territory}),
			Search:       siteapi.NewOptString(search), PageToken: siteapi.NewOptString(cursor),
		}, siteapi.SiteConnectionsSenderOptionsParams{WorkspaceID: workspace, ConnectionID: account.ID})
	}
	page, err := lookup("north", "letters", "")
	require.NoError(t, err)
	assert.Equal(t, []siteapi.ConnectionOption{{Value: "news@example.com", Label: "News"}}, page.Options)
	require.Equal(t, "next", page.NextPageToken)
	page, err = lookup("north", "letters", page.NextPageToken)
	require.NoError(t, err)
	assert.Equal(t, []siteapi.ConnectionOption{{Value: "updates@example.com", Label: "Updates"}}, page.Options)
	assert.Empty(t, page.NextPageToken)

	page, err = lookup("south", "", "")
	require.NoError(t, err)
	assert.Empty(t, page.Options)
	_, err = lookup("offline", "", "")
	testhelper.SiteRefusal(t, err, http.StatusServiceUnavailable)

	_, err = create(siteapi.SiteSenderValues{"territory": "offline", "mailbox": "news@example.com"})
	testhelper.SiteRefusal(t, err, http.StatusServiceUnavailable)
	saved := senderOfAccount(ctx, t, actor, workspace, account.ID)
	assert.Equal(t, "updates@example.com", saved.Config.OneOf.SiteGenericConfig.Address)
}
