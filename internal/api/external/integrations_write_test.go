package external_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"

	"github.com/getsphericon/sphericon/ent/integration"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const smtpSecret = "hunter2-smtp-secret"

// firstSenderOf is the first sender of the Provider on the Channel with the values.
func firstSenderOf(provider string, channel externalapi.IntegrationChannel, values externalapi.SenderValues) externalapi.OptFirstSenderInput {
	return externalapi.NewOptFirstSenderInput(externalapi.FirstSenderInput{
		Name: "First sender",
		Config: externalapi.FirstSenderConfigInput{OneOf: externalapi.NewFirstSenderGenericConfigFirstSenderConfigInputSum(
			externalapi.FirstSenderGenericConfig{
				Kind: externalapi.FirstSenderGenericConfigKindGeneric, ProviderID: provider, Channel: channel, Values: values,
			},
		)},
	})
}

// sendersOf lists the Integrations that send through the Connection.
func sendersOf(ctx context.Context, t *testing.T, c *externalapi.Client, connection externalapi.EntityID) []externalapi.IntegrationResource {
	t.Helper()
	list, err := c.IntegrationsList(ctx, externalapi.IntegrationsListParams{})
	require.NoError(t, err)
	return lo.Filter(list.Items, func(row externalapi.IntegrationResource, _ int) bool {
		cfg, ok := row.Config.OneOf.GetGenericConfig()
		return ok && cfg.ConnectionID.Or("") == connection
	})
}

// genericSender is a generic email sender of the Provider provider, sending through the Connection
// id with the from address and the extra values (name, value, ...) of the use schema.
func genericSender(provider string, id externalapi.EntityID, from string, extra ...string) externalapi.GenericConfigInput {
	values := externalapi.SenderValues{"from": from}
	for i := 0; i+1 < len(extra); i += 2 {
		values[extra[i]] = extra[i+1]
	}
	return externalapi.GenericConfigInput{
		Kind: externalapi.GenericConfigInputKindGeneric, ProviderID: provider, Channel: externalapi.IntegrationChannelEmail,
		ConnectionID: externalapi.NewOptEntityID(id), Values: values,
	}
}

func smtpInput(id externalapi.EntityID) externalapi.CreateIntegrationConfigInput {
	return externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewGenericConfigInputCreateIntegrationConfigInputSum(
		genericSender("smtp", id, "sender@mail.acme.com"),
	)}
}

func sesSender(id externalapi.EntityID, extra ...string) externalapi.GenericConfigInput {
	return genericSender("ses", id, "sender@acme.test", extra...)
}

// updateParams addresses Integration id with the revision it has now.
func updateParams(ctx context.Context, t *testing.T, env *testhelper.TestEnv, id externalapi.EntityID) externalapi.IntegrationsUpdateParams {
	t.Helper()
	return externalapi.IntegrationsUpdateParams{IntegrationID: id, IfMatch: testhelper.ETag(env.IntegrationRevision(ctx, t, testhelper.Key(id)))}
}

// createSender is the create body of a sender of the Integration config.
func createSender(name string, config externalapi.GenericConfigInput) *externalapi.CreateIntegrationInput {
	return &externalapi.CreateIntegrationInput{
		Name:   externalapi.Name(name),
		Config: externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewGenericConfigInputCreateIntegrationConfigInputSum(config)},
	}
}

func TestExternalIntegrationsCreateNeverReturnsSecrets(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, integrationAuditScopes...)
	login := entityIDString(fixtures.ConnectionAcmeSmtpLoginID)
	form := createSender(gofakeit.New(1).Company(), genericSender("smtp", login, "sender@mail.acme.com"))

	created, err := manager.IntegrationsCreate(t.Context(), form, externalapi.IntegrationsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, "smtp", created.Response.Provider, "a generic sender names its Provider")
	assert.Equal(t, externalapi.IntegrationChannelEmail, created.Response.Channel)
	assert.True(t, created.Response.Enabled)
	assert.False(t, created.Response.IsDefault)
	config, ok := created.Response.Config.OneOf.GetGenericConfig()
	require.True(t, ok)
	assert.Equal(t, externalapi.NewOptEntityID(login), config.ConnectionID)
	assert.Equal(t, "sender@mail.acme.com", config.Address)
	row := env.Unscoped.Integration.GetX(t.Context(), testhelper.Key(created.Response.ID))
	assert.NotContains(t, row.ConfigEncrypted, "sender@mail.acme.com", "the config is sealed at rest")
	body := testhelper.JSONOf(t, &created.Response)
	assert.NotContains(t, body, smtpSecret)
	assert.NotContains(t, body, row.ConfigEncrypted)
	assert.Equal(t, string(form.Name), row.Name)
}

func TestExternalIntegrationIsReadWithoutSecrets(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead)
	params := externalapi.IntegrationsGetParams{IntegrationID: entityIDString(fixtures.IntegrationAcmeSmtpLoginID)}

	read, err := reader.IntegrationsGet(t.Context(), params)

	require.NoError(t, err)
	row := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationAcmeSmtpLoginID)
	body := testhelper.JSONOf(t, &read.Response)
	assert.NotContains(t, body, smtpSecret)
	assert.NotContains(t, body, row.ConfigEncrypted)
}

func TestExternalIntegrationsCreateNamesABlankNameAfterTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)
	form := createSender("  ", genericSender("smtp", entityIDString(fixtures.ConnectionAcmeSmtpID), "sender@mail.acme.com"))

	unnamed, err := manager.IntegrationsCreate(t.Context(), form, externalapi.IntegrationsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, "sender@mail.acme.com", unnamed.Response.Name)
	stored := env.Unscoped.Integration.GetX(t.Context(), testhelper.Key(unnamed.Response.ID))
	assert.Equal(t, "sender@mail.acme.com", stored.Name)
}

// A missing Connection cannot send.
func TestExternalIntegrationsCreateRefusesAMissingConnection(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)
	form := createSender("no host", genericSender("smtp", entityIDString(999999), "sender@mail.acme.com"))

	_, err := manager.IntegrationsCreate(t.Context(), form, externalapi.IntegrationsCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	stored := env.Unscoped.Integration.Query().Where(integration.WorkspaceID(fixtures.AcmeID), integration.Name("no host")).IDsX(t.Context())
	assert.Empty(t, stored)
}

// One default per channel.
func TestExternalIntegrationsNewDefaultReplacesTheOldOne(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, integrationAuditScopes...)
	form := createSender("New default", genericSender("smtp", entityIDString(fixtures.ConnectionAcmeSmtpID), "sender@mail.acme.com"))
	form.IsDefault = externalapi.NewOptBool(true)

	created, err := manager.IntegrationsCreate(t.Context(), form, externalapi.IntegrationsCreateParams{})

	require.NoError(t, err)
	assert.True(t, created.Response.IsDefault)
	old := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationAcmeDefaultID)
	assert.False(t, old.IsDefault)
	stored := env.Unscoped.Integration.GetX(t.Context(), testhelper.Key(created.Response.ID))
	assert.True(t, stored.IsDefault)
}

// The relay logs in to smtp.example.com:587 as mailer with smtpSecret.
func TestExternalIntegrationsUpdateKeepsCredentialsAndRedacts(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, integrationAuditScopes...)
	form := &externalapi.UpdateIntegrationInput{Name: externalapi.NewOptName("Renamed"), Enabled: externalapi.NewOptBool(false)}
	params := updateParams(t.Context(), t, env, entityIDString(fixtures.IntegrationAcmeSmtpLoginID))
	before := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationAcmeSmtpLoginID)

	updated, err := manager.IntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Renamed", updated.Response.Name)
	assert.False(t, updated.Response.Enabled)
	after := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationAcmeSmtpLoginID)
	assert.Equal(t, before.ConfigEncrypted, after.ConfigEncrypted, "omitting config keeps the credentials")
	assert.Equal(t, "Renamed", after.Name)
	assert.False(t, after.Enabled)
	body := testhelper.JSONOf(t, &updated.Response)
	assert.NotContains(t, body, smtpSecret)
}

// A Connection of another provider kind cannot replace the relay's settings.
func TestExternalIntegrationsUpdateRefusesAnotherProvidersConnection(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, integrationAuditScopes...)
	form := &externalapi.UpdateIntegrationInput{Config: externalapi.NewOptIntegrationConfigInput(externalapi.IntegrationConfigInput{
		OneOf: externalapi.NewGenericConfigInputIntegrationConfigInputSum(sesSender(entityIDString(fixtures.ConnectionAcmeSesID))),
	})}
	params := updateParams(t.Context(), t, env, entityIDString(fixtures.IntegrationAcmeSmtpLoginID))
	before := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationAcmeSmtpLoginID)

	_, err := manager.IntegrationsUpdate(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	after := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationAcmeSmtpLoginID)
	assert.Equal(t, before.ConfigEncrypted, after.ConfigEncrypted)
	assert.Equal(t, before.ConnectionID, after.ConnectionID)
}

// /api and MCP refuse a move to a paused Connection as they refuse a creation on one.
func TestExternalIntegrationsUpdateRefusesAMoveToAPausedConnection(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.HarborID, apitokens.ScopeIntegrationsWrite))
	form := &externalapi.UpdateIntegrationInput{Config: externalapi.NewOptIntegrationConfigInput(externalapi.IntegrationConfigInput{
		OneOf: externalapi.NewGenericConfigInputIntegrationConfigInputSum(
			genericSender("smtp", entityIDString(fixtures.ConnectionHarborPausedRelayID), "news@codebasics.dev")),
	})}
	params := updateParams(t.Context(), t, env, entityIDString(fixtures.IntegrationHarborNewsID))
	before := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationHarborNewsID)

	_, err := manager.IntegrationsUpdate(t.Context(), form, params)

	problem := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Contains(t, problem.Detail.Or(""), "paused")
	after := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationHarborNewsID)
	assert.Equal(t, before.ConnectionID, after.ConnectionID)
}

// Another Workspace's Integration is invisible and untouchable through this token.
func TestExternalIntegrationsAreWorkspaceIsolated(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, integrationAuditScopes...)
	globex := entityIDString(fixtures.IntegrationGlobexID)
	for name, request := range map[string]func(context.Context) error{
		"a read": func(ctx context.Context) error {
			_, err := manager.IntegrationsGet(ctx, externalapi.IntegrationsGetParams{IntegrationID: globex})
			return err
		},
		"an edit": func(ctx context.Context) error {
			_, err := manager.IntegrationsUpdate(ctx, &externalapi.UpdateIntegrationInput{Name: externalapi.NewOptName("hijacked")}, updateParams(ctx, t, env, globex))
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := request(t.Context())

			testhelper.ExternalRefusal(t, err, http.StatusNotFound)
			row := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationGlobexID)
			assert.Equal(t, fixtures.IntegrationGlobexName, row.Name)
		})
	}
}

// The API creates the same Connection-backed SES sender as the frontend.
func TestExternalIntegrationsUseAnSESConnection(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, integrationAuditScopes...)
	account := entityIDString(fixtures.ConnectionAcmeSesID)
	form := createSender("Newsletter", genericSender("ses", account, "newsletter@example.com", "configurationSet", "newsletter"))

	route, err := manager.IntegrationsCreate(t.Context(), form, externalapi.IntegrationsCreateParams{})

	require.NoError(t, err)
	sender, ok := route.Response.Config.OneOf.GetGenericConfig()
	require.True(t, ok)
	assert.Equal(t, externalapi.NewOptEntityID(account), sender.ConnectionID)
	assert.Equal(t, "newsletter", sender.Values["configurationSet"])
	assert.Equal(t, "newsletter@example.com", sender.Address)
	stored := env.Unscoped.Integration.GetX(t.Context(), testhelper.Key(route.Response.ID))
	assert.Equal(t, int64(fixtures.ConnectionAcmeSesID), lo.FromPtr(stored.ConnectionID))
}

// An unknown SES configuration set saves with a warning on the answer.
func TestExternalIntegrationsSESConfigurationSet(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, integrationAuditScopes...)
	env.SES.SetConfigurationSetMissing(true)
	form := createSender("SES marketing", sesSender(entityIDString(fixtures.ConnectionAcmeSesID), "configurationSet", "marketing"))

	created, err := manager.IntegrationsCreate(t.Context(), form, externalapi.IntegrationsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, "marketing", created.Response.Config.OneOf.GenericConfig.Values["configurationSet"])
	assert.Equal(t, []externalapi.SenderWarning{{Code: externalapi.SenderWarningCodeSettingNotFound, Property: "configurationSet"}}, created.Response.Warnings)
	stored := env.Unscoped.Integration.GetX(t.Context(), testhelper.Key(created.Response.ID))
	assert.Equal(t, form.Name, externalapi.Name(stored.Name))
}

// The warning is there on later reads.
func TestExternalIntegrationsSESConfigurationSetWarningIsKept(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SesSetMissingID, apitokens.ScopeIntegrationsRead))
	params := externalapi.IntegrationsGetParams{IntegrationID: entityIDString(fixtures.IntegrationSesSetMissingID)}

	got, err := reader.IntegrationsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, "marketing", got.Response.Config.OneOf.GenericConfig.Values["configurationSet"])
	assert.Equal(t, []externalapi.SenderWarning{{Code: externalapi.SenderWarningCodeSettingNotFound, Property: "configurationSet"}}, got.Response.Warnings)
}

// An authorized endpoint belongs to this Connection and cannot change in place.
func TestExternalSESConnectionRefusesAChangeOfEndpoint(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SesSetMissingID, apitokens.ScopeIntegrationsWrite))
	form := &externalapi.UpdateConnectionInput{
		Name: "Endpoint account", Authorization: externalapi.NewOptConnectionSettings(externalapi.ConnectionSettings{"endpoint": "https://other.example.com"}),
	}
	params := externalapi.ConnectionsUpdateParams{ConnectionID: entityIDString(fixtures.ConnectionSesSetMissingEndpointID), IfMatch: testhelper.ETag(1)}
	before := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionSesSetMissingEndpointID)

	_, err := manager.ConnectionsUpdate(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	after := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionSesSetMissingEndpointID)
	assert.Equal(t, before.AuthorizationEncrypted, after.AuthorizationEncrypted)
}

func TestExternalConnectionCreateRequiresAProviderID(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalVia(t, env.ScopedBearer(t, apitokens.Scopes...), externalapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		delete(body, "providerId")
	})))

	_, err := c.ConnectionsCreate(t.Context(), &externalapi.CreateConnectionInput{
		Name: "No provider", ProviderID: "vonage",
		Authorization: externalapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
		Sender:        firstSenderOf("vonage", externalapi.IntegrationChannelSMS, externalapi.SenderValues{"from": "Acme"}),
	}, externalapi.ConnectionsCreateParams{})

	problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(problem.Errors), testhelper.FieldPointer("providerId"))
}
