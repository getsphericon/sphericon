package site_test

import (
	"context"
	"net/http"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type senderOptionProvider struct{}

func (senderOptionProvider) Manifest() *integrationv1.ProviderManifest {
	manifest := vonage.New(nil, "").Manifest()
	manifest.UseSchemasJson[integrationv1.Capability_CAPABILITY_SMS_SEND.String()] = `{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type": "object", "additionalProperties": false, "required": ["region", "from"],
		"properties": {
			"region": {"type": "string", "oneOf": [{"const": "east", "title": "East"}, {"const": "west", "title": "West"}]},
			"from": {"type": "string", "x-options": {"source": "senders", "dependsOn": ["region"]}}
		}
	}`
	return manifest
}

func (senderOptionProvider) ListOptions(_ context.Context, req *integrationv1.ListOptionsRequest) (*integrationv1.ListOptionsResponse, error) {
	if req.GetSource() != "senders" || req.GetCredentials()["apiKey"] != "fixture-key" ||
		req.GetCredentials()["apiSecret"] != "fixture-secret" || len(req.GetCredentials()) != 2 ||
		req.GetDependencies()["region"] != "east" || (req.GetSelectedValue() != "" && req.GetSelectedValue() != "EastShop") {
		return &integrationv1.ListOptionsResponse{}, nil
	}
	return &integrationv1.ListOptionsResponse{Options: []*integrationv1.ResourceOption{{Value: "EastShop", Label: "East shop"}}}, nil
}

func TestSiteSenderOptionsRejectsSelectionAfterDependencyChange(t *testing.T) {
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(senderOptionProvider{}))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	catalog, err := actor.SiteConnectionsCatalog(ctx, siteapi.SiteConnectionsCatalogParams{WorkspaceId: workspace})
	require.NoError(t, err)
	require.Equal(t, []string{"vonage"}, providerCatalogIDs(catalog))
	assert.Contains(t, catalog[0].UseSchemas["smsSend"], `"dependsOn": ["region"]`)
	// test writes: configure an account for the dependent sender setup.
	account, err := actor.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderId:    "vonage",
		Name:          "Options fixture",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
		Sender:        testhelper.FirstSenderOf(smsSender("vonage", "", siteapi.SiteSenderValues{"region": "east", "from": "EastShop"})),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)
	params := siteapi.SiteConnectionsSenderOptionsParams{WorkspaceId: workspace, ID: account.ID}
	east := siteapi.NewOptIntegrationOptionDependencies(siteapi.IntegrationOptionDependencies{"region": "east"})
	west := siteapi.NewOptIntegrationOptionDependencies(siteapi.IntegrationOptionDependencies{"region": "west"})
	page, err := actor.SiteConnectionsSenderOptions(ctx, &siteapi.ConnectionOptionsInput{Dependencies: east}, params)
	require.NoError(t, err)
	require.Equal(t, []siteapi.ConnectionOption{{Value: "EastShop", Label: "East shop"}}, page.Options)
	page, err = actor.SiteConnectionsSenderOptions(ctx, &siteapi.ConnectionOptionsInput{Dependencies: west}, params)
	require.NoError(t, err)
	require.Empty(t, page.Options)

	create := func(settings siteapi.SiteSenderValues) (*siteapi.SiteIntegrationResource, error) {
		return actor.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
			Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
				smsSender("vonage", account.ID, settings),
			)},
		}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
	}
	_, err = create(siteapi.SiteSenderValues{"region": "west", "from": "EastShop"})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"/config/values/from"}, webhookRefusalFields(problem.Errors))
	// the account was saved with the sender its dependency authorizes.
	senders := testhelper.SenderOfAccount(t.Context(), t, actor, workspace, account.ID)
	require.Equal(t, siteapi.SiteSenderValues{"region": "east", "from": "EastShop"}, senders.Config.OneOf.SiteGenericConfig.Values)
}

func TestSiteSenderOptionsLookupChecksItsDependencies(t *testing.T) {
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(senderOptionProvider{}))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	// test writes: configure an account for the dependent sender setup.
	account, err := actor.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderId: "vonage", Name: "Options fixture",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
		Sender:        testhelper.FirstSenderOf(smsSender("vonage", "", siteapi.SiteSenderValues{"region": "east", "from": "EastShop"})),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)
	params := siteapi.SiteConnectionsSenderOptionsParams{WorkspaceId: workspace, ID: account.ID}
	lookup := func(dependencies siteapi.IntegrationOptionDependencies) error {
		_, err := actor.SiteConnectionsSenderOptions(ctx, &siteapi.ConnectionOptionsInput{
			Dependencies: siteapi.NewOptIntegrationOptionDependencies(dependencies),
		}, params)
		return err
	}
	// A dependency outside its list, one missing, and the looked-up field itself are refused.
	testhelper.SiteRefusal(t, lookup(siteapi.IntegrationOptionDependencies{"region": "north"}), http.StatusBadRequest)
	testhelper.SiteRefusal(t, lookup(siteapi.IntegrationOptionDependencies{}), http.StatusBadRequest)
	looked := testhelper.SiteRefusal(t, lookup(siteapi.IntegrationOptionDependencies{"region": "east", "from": "EastShop"}), http.StatusBadRequest)
	assert.Equal(t, []string{"/dependencies/from"}, webhookRefusalFields(looked.Errors))
	require.NoError(t, lookup(siteapi.IntegrationOptionDependencies{"region": "east"}))
}

func TestSiteSenderIsRefusedByItsUseSchemaNamingTheField(t *testing.T) {
	env := testhelper.Setup(t)
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	// test writes: configure a Vonage account for its sender.
	account, err := actor.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderId: "vonage", Name: "Sender fixture",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
		Sender:        testhelper.FirstSenderOf(smsSender("vonage", "", siteapi.SiteSenderValues{"from": "Acme"})),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)
	create := func(settings siteapi.SiteSenderValues) (*siteapi.SiteIntegrationResource, error) {
		return actor.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
			Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
				smsSender("vonage", account.ID, settings),
			)},
		}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
	}
	// test writes: a sender the schema refuses, then one it takes.
	_, err = create(siteapi.SiteSenderValues{"from": "has!"})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/config/values/from")
	_, err = create(siteapi.SiteSenderValues{})
	problem = testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/config/values/from")
	sender, err := create(siteapi.SiteSenderValues{"from": "Globex"})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteSenderValues{"from": "Globex"}, sender.Config.OneOf.SiteGenericConfig.Values)
}
