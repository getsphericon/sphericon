package external_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/integration"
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

// senderNames are the names of the Integrations, for a test that selects the senders it expects.
func senderNames(rows []externalapi.IntegrationResource) []string {
	return lo.Map(rows, func(row externalapi.IntegrationResource, _ int) string { return row.Name })
}

// externalAccount saves an account of an email Provider with its first sender, as /api takes one.
func externalAccount(t *testing.T, c *externalapi.Client, provider string, settings externalapi.ConnectionSettings) externalapi.EntityID {
	t.Helper()
	// test writes: create a Connection whose sender, dependency or identity is under test.
	res, err := c.ConnectionsCreate(t.Context(), &externalapi.CreateConnectionInput{
		Name: externalapi.Name(provider), ProviderID: provider, Authorization: settings,
		Sender: firstSenderOf(provider, externalapi.IntegrationChannelEmail, externalapi.SenderValues{"from": "first-sender@acme.test"}),
	}, externalapi.ConnectionsCreateParams{})
	require.NoError(t, err)
	return res.Response.ID
}

func smtpAccount(t *testing.T, c *externalapi.Client, provider string) externalapi.EntityID {
	t.Helper()
	settings := externalapi.ConnectionSettings{"port": "587", "username": "mailer", "password": smtpSecret}
	switch provider {
	case "mailgun":
		settings["region"] = "eu"
	case "postmark":
		settings["messageType"] = "broadcast"
	default:
		settings["host"] = "smtp.example.com"
	}
	return externalAccount(t, c, provider, settings)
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
		genericSender("smtp", id, "sender@acme.test"),
	)}
}

func sesAccount(t *testing.T, c *externalapi.Client, endpoint string) externalapi.EntityID {
	t.Helper()
	settings := externalapi.ConnectionSettings{"region": "eu-west-1", "accessKeyId": "fixture-access", "secretAccessKey": "fixture-secret"}
	if endpoint != "" {
		settings["endpoint"] = endpoint
	}
	return externalAccount(t, c, "ses", settings)
}

func sesSender(id externalapi.EntityID, extra ...string) externalapi.GenericConfigInput {
	return genericSender("ses", id, "sender@acme.test", extra...)
}

// updateParams addresses Integration id with the revision it has now.
func updateParams(ctx context.Context, t *testing.T, env *testhelper.TestEnv, id externalapi.EntityID) externalapi.IntegrationsUpdateParams {
	t.Helper()
	return externalapi.IntegrationsUpdateParams{IntegrationID: id, IfMatch: testhelper.ETag(env.IntegrationRevision(ctx, t, testhelper.Key(id)))}
}

func createSMTP(t *testing.T, c *externalapi.Client, name string, isDefault bool) *externalapi.IntegrationResource {
	t.Helper()
	// test writes: the Integration creation through /api is the operation under test: every caller asserts what it returns, the default it replaces or its audit entry
	created, err := c.IntegrationsCreate(t.Context(), &externalapi.CreateIntegrationInput{
		Name: externalapi.Name(name), IsDefault: externalapi.NewOptBool(isDefault), Config: smtpInput(smtpAccount(t, c, "smtp")),
	}, externalapi.IntegrationsCreateParams{})
	require.NoError(t, err)
	return &created.Response
}

func TestExternalIntegrationsWritesNeedTheWriteScope(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	reader := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead)
	id := entityIDString(fixtures.IntegrationAcmeSesID)

	_, err := reader.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{Name: "x", Config: smtpInput(entityIDString(999999))}, externalapi.IntegrationsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	_, err = reader.IntegrationsUpdate(ctx, &externalapi.UpdateIntegrationInput{Name: externalapi.NewOptName("x")}, updateParams(ctx, t, env, id))
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	err = reader.IntegrationsDelete(ctx, externalapi.IntegrationsDeleteParams{IntegrationID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	writer := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)
	_, err = writer.IntegrationsGet(ctx, externalapi.IntegrationsGetParams{IntegrationID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden, "write does not imply read")

	kept, err := env.DB.Scoped(fixtures.AcmeID).Integration().Query().Where(integration.ID(fixtures.IntegrationAcmeSesID)).Only(ctx)
	require.NoError(t, err, "a refused delete leaves the row")
	assert.Nil(t, kept.DiscardedAt, "a refused delete leaves the row")
}

func TestExternalIntegrationsCreateNeverReturnsSecrets(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)

	created := createSMTP(t, c, "Acme transactional", false)
	assert.Equal(t, "smtp", created.Provider, "a generic sender names its Provider")
	assert.Equal(t, externalapi.IntegrationChannelEmail, created.Channel)
	assert.True(t, created.Enabled)
	assert.False(t, created.IsDefault)
	smtp, ok := created.Config.OneOf.GetGenericConfig()
	require.True(t, ok)
	assert.NotEmpty(t, smtp.ConnectionID)
	assert.Equal(t, "sender@acme.test", smtp.Address)

	row, err := env.DB.Scoped(fixtures.AcmeID).Integration().Get(ctx, testhelper.Key(created.ID))
	require.NoError(t, err)
	assert.NotContains(t, row.ConfigEncrypted, smtpSecret, "the password is sealed at rest")

	get, err := c.IntegrationsGet(ctx, externalapi.IntegrationsGetParams{IntegrationID: created.ID})
	require.NoError(t, err)
	list, err := c.IntegrationsList(ctx, externalapi.IntegrationsListParams{})
	require.NoError(t, err)
	for name, v := range map[string]any{"create": created, "get": get, "list": list} {
		body, err := json.Marshal(v)
		require.NoError(t, err)
		assert.NotContains(t, string(body), smtpSecret, name)
		assert.NotContains(t, string(body), row.ConfigEncrypted, name)
	}
}

func TestExternalIntegrationsCreateValidates(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)
	ctx := t.Context()

	unnamed, err := c.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{Name: "  ", Config: smtpInput(smtpAccount(t, c, "smtp"))}, externalapi.IntegrationsCreateParams{})
	require.NoError(t, err)
	assert.Equal(t, "sender@acme.test", unnamed.Response.Name, "a blank name takes the address")

	_, err = c.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{Name: "no host", Config: smtpInput(entityIDString(999999))}, externalapi.IntegrationsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound, "a missing Connection cannot send")
}

func TestExternalIntegrationsNewDefaultReplacesTheOldOne(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)

	created := createSMTP(t, c, "New default", true)
	assert.True(t, created.IsDefault)

	old, err := c.IntegrationsGet(ctx, externalapi.IntegrationsGetParams{IntegrationID: entityIDString(fixtures.IntegrationAcmeDefaultID)})
	require.NoError(t, err)
	assert.False(t, old.Response.IsDefault, "one default per channel")
}

func TestExternalIntegrationsUpdateKeepsCredentialsAndRedacts(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	// The relay logs in to smtp.example.com:587 as mailer with smtpSecret.
	id := entityIDString(fixtures.IntegrationAcmeSmtpLoginID)
	scoped := env.DB.Scoped(fixtures.AcmeID)
	before, err := scoped.Integration().Get(ctx, fixtures.IntegrationAcmeSmtpLoginID)
	require.NoError(t, err)

	res, err := c.IntegrationsUpdate(ctx, &externalapi.UpdateIntegrationInput{Name: externalapi.NewOptName("Renamed"), Enabled: externalapi.NewOptBool(false),
		MaxPerSecond: externalapi.NewOptNilMaxPerSecond(externalapi.MaxPerSecond(5)),
	}, updateParams(ctx, t, env, id))
	require.NoError(t, err)
	assert.Equal(t, "Renamed", res.Response.Name)
	assert.False(t, res.Response.Enabled)
	assert.Equal(t, int32(5), res.Response.MaxPerSecond.Value)
	after, err := scoped.Integration().Get(ctx, before.ID)
	require.NoError(t, err)
	assert.Equal(t, before.ConfigEncrypted, after.ConfigEncrypted, "omitting config keeps the credentials")

	body := testhelper.JSONOf(t, &res.Response)
	assert.NotContains(t, body, smtpSecret)

	sesCfg := externalapi.IntegrationConfigInput{OneOf: externalapi.NewGenericConfigInputIntegrationConfigInputSum(
		sesSender(sesAccount(t, c, "")),
	)}
	// test writes: a Connection of another provider kind cannot replace the relay's settings.
	_, err = c.IntegrationsUpdate(ctx, &externalapi.UpdateIntegrationInput{Config: externalapi.NewOptIntegrationConfigInput(sesCfg)},
		updateParams(ctx, t, env, id))
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

// Another Workspace's Integration is invisible and untouchable through this token.
func TestExternalIntegrationsAreWorkspaceIsolated(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	globex := entityIDString(fixtures.IntegrationGlobexID)

	_, err := c.IntegrationsGet(ctx, externalapi.IntegrationsGetParams{IntegrationID: globex})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	_, err = c.IntegrationsUpdate(ctx, &externalapi.UpdateIntegrationInput{Name: externalapi.NewOptName("hijacked")}, updateParams(ctx, t, env, globex))
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	err = c.IntegrationsDelete(ctx, externalapi.IntegrationsDeleteParams{IntegrationID: globex})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	row, err := env.Unscoped.Integration.Get(ctx, fixtures.IntegrationGlobexID)
	require.NoError(t, err)
	assert.Equal(t, fixtures.IntegrationGlobexName, row.Name)
}

func TestExternalIntegrationsUseAnSESConnection(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	ctx := t.Context()
	// test writes: authorize an SES-compatible Connection and attach it to a sender.
	account := sesAccount(t, c, "https://ses.example.com")
	// test writes: the API can create and read the same Connection-backed sender as the console.
	route, err := c.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{
		Name: "Newsletter",
		Config: externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewGenericConfigInputCreateIntegrationConfigInputSum(
			genericSender("ses", account, "newsletter@example.com", "configurationSet", "newsletter"),
		)},
		MaxPerSecond: externalapi.NewOptNilMaxPerSecond(1),
		MaxPerDay:    externalapi.NewOptNilMaxPerDay(100),
	}, externalapi.IntegrationsCreateParams{})
	require.NoError(t, err)
	sender, ok := route.Response.Config.OneOf.GetGenericConfig()
	require.True(t, ok)
	assert.Equal(t, externalapi.NewOptEntityID(account), sender.ConnectionID)
	assert.Equal(t, "newsletter", sender.Values["configurationSet"])
	assert.Equal(t, "newsletter@example.com", sender.Address)
}

// An unknown SES configuration set saves with a warning on the answer and on later reads.
func TestExternalIntegrationsSESConfigurationSet(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	env.SES.SetConfigurationSetMissing(true)

	marketing := sesSender(sesAccount(t, c, ""), "configurationSet", "marketing")
	created, err := c.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{
		Name:   externalapi.Name("SES marketing"),
		Config: externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewGenericConfigInputCreateIntegrationConfigInputSum(marketing)},
	}, externalapi.IntegrationsCreateParams{})
	require.NoError(t, err)
	assert.Equal(t, "marketing", created.Response.Config.OneOf.GenericConfig.Values["configurationSet"])
	assert.Equal(t, []externalapi.SenderWarning{{Code: externalapi.SenderWarningCodeSettingNotFound, Property: "configurationSet"}}, created.Response.Warnings)

	got, err := c.IntegrationsGet(ctx, externalapi.IntegrationsGetParams{IntegrationID: created.Response.ID})
	require.NoError(t, err)
	assert.Equal(t, "marketing", got.Response.Config.OneOf.GenericConfig.Values["configurationSet"])
	assert.Equal(t, created.Response.Warnings, got.Response.Warnings)
}

func TestExternalSESConnectionRefusesAChangeOfEndpoint(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	id := sesAccount(t, c, "https://email.example.com")
	// test writes: an authorized endpoint belongs to this Connection and cannot change in place.
	_, err := c.ConnectionsUpdate(t.Context(), &externalapi.UpdateConnectionInput{
		Name: "SES", Authorization: externalapi.NewOptConnectionSettings(externalapi.ConnectionSettings{"endpoint": "https://other.example.com"}),
	}, externalapi.ConnectionsUpdateParams{ConnectionID: id})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)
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
