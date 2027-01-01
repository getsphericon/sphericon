package site_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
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

// optionsEnv is an Instance with a Vonage whose senders are chosen from a list that depends on a region.
func optionsEnv(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(senderOptionProvider{}.Provider()))
	return testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
}

func TestSiteConnectionsCatalogShowsWhatAFieldDependsOn(t *testing.T) {
	env := optionsEnv(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.AcmeID)}

	catalog, err := john.SiteConnectionsCatalog(t.Context(), params)

	require.NoError(t, err)
	require.Equal(t, []string{"vonage"}, providerCatalogIDs(catalog))
	assert.Contains(t, catalog[0].UseSchemas["smsSend"], `"dependsOn": ["region"]`)
}

func TestSiteConnectionsSenderOptionsFollowTheDependency(t *testing.T) {
	for region, want := range map[string][]siteapi.ConnectionOption{
		"east": {{Value: "EastShop", Label: "East shop"}},
		"west": {},
	} {
		t.Run(region, func(t *testing.T) {
			env := optionsEnv(t)
			owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
			params := siteapi.SiteConnectionsSenderOptionsParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(fixtures.ConnectionHarborVonageID)}
			form := senderLookup(siteapi.IntegrationChannelSMS, "from", siteapi.IntegrationOptionDependencies{"region": region})

			page, err := owner.SiteConnectionsSenderOptions(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, want, page.Options)
		})
	}
}

// senderLookup asks for the options of a field of a sender on the Channel.
func senderLookup(channel siteapi.IntegrationChannel, field string, dependencies siteapi.IntegrationOptionDependencies) *siteapi.ConnectionOptionsInput {
	return &siteapi.ConnectionOptionsInput{
		Channel: channel, Field: field, Dependencies: siteapi.NewOptIntegrationOptionDependencies(dependencies),
	}
}

// A dependency outside its list, one missing, and the looked-up field itself are refused.
func TestSiteConnectionsSenderOptionsChecksItsDependencies(t *testing.T) {
	for name, tc := range map[string]struct {
		dependencies siteapi.IntegrationOptionDependencies
		field        string
	}{
		"outside its list":    {siteapi.IntegrationOptionDependencies{"region": "north"}, "dependencies.region"},
		"missing":             {siteapi.IntegrationOptionDependencies{}, "dependencies.region"},
		"the looked-up field": {siteapi.IntegrationOptionDependencies{"region": "east", "from": "EastShop"}, "dependencies.from"},
	} {
		t.Run(name, func(t *testing.T) {
			env := optionsEnv(t)
			owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
			params := siteapi.SiteConnectionsSenderOptionsParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(fixtures.ConnectionHarborVonageID)}
			form := senderLookup(siteapi.IntegrationChannelSMS, "from", tc.dependencies)

			_, err := owner.SiteConnectionsSenderOptions(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{tc.field}, webhookRefusalFields(refusal.Fields))
		})
	}
}

func TestSiteIntegrationsCreateRefusesASelectionItsDependencyDoesNotOffer(t *testing.T) {
	env := optionsEnv(t)
	owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.HarborID)}
	form := fakeNewSenderForm(gofakeit.New(1), smsSender("vonage", eid(fixtures.ConnectionHarborVonageID), siteapi.SiteSenderValues{"region": "west", "from": "EastShop"}))

	_, err := owner.SiteIntegrationsCreate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"config.values.from"}, webhookRefusalFields(refusal.Fields))
}

func TestSiteIntegrationsCreateSavesTheValuesOfTheUseSchema(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewSenderForm(gofakeit.New(1), smsSender("vonage", eid(fixtures.ConnectionAcmeVonageID), siteapi.SiteSenderValues{"from": "Globex"}))

	sender, err := john.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteSenderValues{"from": "Globex"}, sender.Config.OneOf.SiteGenericConfig.Values)
	stored := storedSenderOf(t, env, testhelper.Key(sender.ID))
	assert.Equal(t, storedSender{fixtures.ConnectionAcmeVonageID, channels.SMS, true, map[string]string{"from": "Globex"}}, stored)
}

func TestSiteIntegrationsCreateIsRefusedByTheUseSchemaNamingTheField(t *testing.T) {
	for name, values := range map[string]siteapi.SiteSenderValues{"a value it does not take": {"from": "has!"}, "no value": {}} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewSenderForm(gofakeit.New(1), smsSender("vonage", eid(fixtures.ConnectionAcmeVonageID), values))

			_, err := john.SiteIntegrationsCreate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refusal.Fields, "config.values.from")
		})
	}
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

func directoryEnv(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(directoryProvider{}.Provider()))
	return testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
}

// directoryForm is the form of a new account of the directory with its first sender.
func directoryForm(values siteapi.SiteSenderValues) *siteapi.SiteCreateConnectionInput {
	form := fakeNewSourceForm(gofakeit.New(1), directoryProviderID, testhelper.SiteAccess(nil, map[string]string{"passphrase": "directory-key"}))
	form.Sender = firstSenderOf(directoryProviderID, siteapi.IntegrationChannelEmail, values)
	return form
}

// The sender takes a mailbox the account offers, and keeps what the check warns of its settings.
func TestSiteConnectionsCreateTakesASenderTheDirectoryOffers(t *testing.T) {
	env := directoryEnv(t)
	alice := env.SiteActor(t, fixtures.AdminAliceEmail)
	params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := directoryForm(siteapi.SiteSenderValues{"territory": "north", "mailbox": "updates@example.com", "desk": "Visitor desk"})

	account, err := alice.SiteConnectionsCreate(t.Context(), form, params)

	require.NoError(t, err)
	senders := accountSenders(t, env, fixtures.AcmeID, testhelper.Key(account.ID))
	addresses := senderAddresses(senders)
	require.Equal(t, []string{"updates@example.com"}, addresses)
	assert.Equal(t, []connections.CheckWarning{{Code: connections.WarningSettingNotFound, Property: "desk"}}, senders[0].Warnings)
}

// A mailbox the territory does not offer, a field the schema asks of the territory, and a directory that does
// not answer.
func TestSiteConnectionsCreateRefusesASenderTheDirectoryDoesNotOffer(t *testing.T) {
	for name, tc := range map[string]struct {
		values siteapi.SiteSenderValues
		field  string
	}{
		"a stale mailbox": {siteapi.SiteSenderValues{"territory": "south", "mailbox": "news@example.com"}, "sender.config.values.mailbox"},
		"no desk":         {siteapi.SiteSenderValues{"territory": "north", "mailbox": "news@example.com"}, "sender.config.values.desk"},
	} {
		t.Run(name, func(t *testing.T) {
			env := directoryEnv(t)
			alice := env.SiteActor(t, fixtures.AdminAliceEmail)
			params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := directoryForm(tc.values)

			_, err := alice.SiteConnectionsCreate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refusal.Fields, tc.field)
		})
	}
}

func TestSiteConnectionsCreateSaysThatTheDirectoryDidNotAnswer(t *testing.T) {
	env := directoryEnv(t)
	alice := env.SiteActor(t, fixtures.AdminAliceEmail)
	params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := directoryForm(siteapi.SiteSenderValues{"territory": "offline", "mailbox": "news@example.com"})

	_, err := alice.SiteConnectionsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusServiceUnavailable)
}

func TestSiteConnectionsSenderOptionsSearchesPageByPage(t *testing.T) {
	for name, tc := range map[string]struct {
		territory, search, page string
		want                    []siteapi.ConnectionOption
		next                    string
	}{
		"the first page":      {"north", "letters", "", []siteapi.ConnectionOption{{Value: "news@example.com", Label: "News"}}, "next"},
		"the last page":       {"north", "letters", "next", []siteapi.ConnectionOption{{Value: "updates@example.com", Label: "Updates"}}, ""},
		"an empty dependency": {"south", "", "", []siteapi.ConnectionOption{}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			env := directoryEnv(t)
			owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
			params := siteapi.SiteConnectionsSenderOptionsParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(fixtures.ConnectionHarborDirectoryID)}
			form := senderLookup(siteapi.IntegrationChannelEmail, "mailbox", siteapi.IntegrationOptionDependencies{"territory": tc.territory})
			form.Search, form.PageToken = siteapi.NewOptString(tc.search), siteapi.NewOptString(tc.page)

			page, err := owner.SiteConnectionsSenderOptions(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, page.Options)
			assert.Equal(t, tc.next, page.NextPageToken)
		})
	}
}

func TestSiteConnectionsSenderOptionsSaysThatTheDirectoryDidNotAnswer(t *testing.T) {
	env := directoryEnv(t)
	owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteConnectionsSenderOptionsParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(fixtures.ConnectionHarborDirectoryID)}
	form := senderLookup(siteapi.IntegrationChannelEmail, "mailbox", siteapi.IntegrationOptionDependencies{"territory": "offline"})

	_, err := owner.SiteConnectionsSenderOptions(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusServiceUnavailable)
}
