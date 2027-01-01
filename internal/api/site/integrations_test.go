package site_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/smtp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// emailFirstSender is the first sender of an account of the email Provider: an account of a sending
// Provider is never saved alone.
func emailFirstSender(provider string) siteapi.OptFirstSenderInput {
	return siteapi.NewOptFirstSenderInput(siteapi.FirstSenderInput{
		Config: siteapi.FirstSenderConfigInput{OneOf: siteapi.NewFirstSenderGenericConfigFirstSenderConfigInputSum(
			siteapi.FirstSenderGenericConfig{
				Kind: siteapi.FirstSenderGenericConfigKindGeneric, ProviderID: provider,
				Channel: siteapi.IntegrationChannelEmail, Values: siteapi.SiteSenderValues{"from": "first-sender@acme.test"},
			},
		)},
	})
}

// siteEmailAccount saves an account of an email Provider with its first sender, as the Site API
// takes one.
func siteEmailAccount(t *testing.T, c *siteapi.Client, workspace siteapi.EntityID, provider string, settings siteapi.ConnectionSettings) siteapi.EntityID {
	t.Helper()
	// test writes: authorize the Connection used by the sender under test.
	row, err := c.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		Name: siteapi.Name(provider), ProviderID: provider, Authorization: settings, Sender: emailFirstSender(provider),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	return row.ID
}

func smtpInputAt(t *testing.T, c *siteapi.Client, workspace siteapi.EntityID, provider, host, password string) siteapi.SiteCreateIntegrationConfigInput {
	t.Helper()
	id := siteEmailAccount(t, c, workspace, provider, smtpAccountSettings(provider, host, password))
	return emailSenderInput(provider, id, "noreply@acme.test")
}

// smtpAccountSettings names the relay as the provider's own form does: only plain SMTP takes a host.
func smtpAccountSettings(provider, host, password string) siteapi.ConnectionSettings {
	settings := siteapi.ConnectionSettings{"port": "587", "username": "mailer", "password": password}
	switch provider {
	case "mailgun":
		settings["region"] = "eu"
	case "postmark":
		settings["messageType"] = "broadcast"
	default:
		settings["host"] = host
	}
	return settings
}

// genericEmailSender is a generic email sender of the Provider provider, sending through the
// Connection id with the from address and the extra values (name, value, ...) of the use schema.
func genericEmailSender(provider string, id siteapi.EntityID, from string, extra ...string) siteapi.SiteGenericConfigInput {
	values := siteapi.SiteSenderValues{"from": from}
	for i := 0; i+1 < len(extra); i += 2 {
		values[extra[i]] = extra[i+1]
	}
	return siteapi.SiteGenericConfigInput{
		Kind: siteapi.SiteGenericConfigInputKindGeneric, ProviderID: provider, Channel: siteapi.IntegrationChannelEmail,
		ConnectionID: siteapi.NewOptEntityID(id), Values: values,
	}
}

func emailSenderInput(provider string, id siteapi.EntityID, from string, extra ...string) siteapi.SiteCreateIntegrationConfigInput {
	return siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
		genericEmailSender(provider, id, from, extra...),
	)}
}

func smtpSenderInput(id siteapi.EntityID, from string) siteapi.SiteCreateIntegrationConfigInput {
	return emailSenderInput("smtp", id, from)
}

func sesInput(t *testing.T, c *siteapi.Client, endpoint string) siteapi.SiteCreateIntegrationConfigInput {
	t.Helper()
	settings := siteapi.ConnectionSettings{"region": "eu-west-1", "accessKeyId": "fixture-key", "secretAccessKey": "fixture-secret"}
	if endpoint != "" {
		settings["endpoint"] = endpoint
	}
	id := siteEmailAccount(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "ses", settings)
	return emailSenderInput("ses", id, "noreply@mail.acme.com")
}

func saveSMTPSettings(id siteapi.EntityID, from string) siteapi.SiteIntegrationConfigInput {
	return siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteIntegrationConfigInputSum(genericEmailSender("smtp", id, from))}
}

// smsFirstSender is the first sender of an account of the SMS Provider: an account of a sending
// Provider is never saved alone.
func smsFirstSender(provider string) siteapi.OptFirstSenderInput {
	return smsFirstSenderFrom(provider, "FirstSender")
}

// smsFirstSenderFrom is the first sender of an account of the SMS Provider, sending from from.
func smsFirstSenderFrom(provider, from string) siteapi.OptFirstSenderInput {
	return siteapi.NewOptFirstSenderInput(siteapi.FirstSenderInput{
		Config: siteapi.FirstSenderConfigInput{OneOf: siteapi.NewFirstSenderGenericConfigFirstSenderConfigInputSum(
			siteapi.FirstSenderGenericConfig{
				Kind: siteapi.FirstSenderGenericConfigKindGeneric, ProviderID: provider,
				Channel: siteapi.IntegrationChannelSMS, Values: siteapi.SiteSenderValues{"from": from},
			},
		)},
	})
}

// integrationConfig is the settings of a sender as they are stored, opened.
func integrationConfig(t *testing.T, env *testhelper.TestEnv, id int64) messaging.GenericSenderConfig {
	t.Helper()
	row, err := env.Unscoped.Integration.Get(t.Context(), id)
	require.NoError(t, err)
	config, err := secrets.OpenJSON[messaging.GenericSenderConfig](env.Cipher, row.ConfigEncrypted)
	require.NoError(t, err)
	return config
}

// integrationsOn are the ids of the kept senders of the Connection.
func integrationsOn(t *testing.T, env *testhelper.TestEnv, connectionID int64) []int64 {
	t.Helper()
	ids, err := env.Unscoped.Integration.Query().Where(integration.ConnectionID(connectionID), integration.DiscardedAtIsNil()).Order(integration.ByID()).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// courierEmailDefaults are the ids of Courier's default email senders.
func courierEmailDefaults(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	ids, err := env.DB.Scoped(fixtures.CourierID).Integration().Query().Where(integration.ChannelEQ(channels.Email), integration.IsDefault(true)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

func TestSiteIntegrationsCreate(t *testing.T) {
	env := testhelper.Setup(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := fakeIntegrationForm(gofakeit.New(1), "smtp", fixtures.ConnectionCourierSmtpID)

	created, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, string(form.Name.Value), created.Name)
	assert.Equal(t, "smtp", created.Provider, "a generic sender names its Provider")
	assert.Equal(t, siteapi.IntegrationChannelEmail, created.Channel)
	assert.True(t, created.Enabled)
	assert.False(t, created.IsDefault, "Courier's email already has its default")
	config := created.Config.OneOf.SiteGenericConfig
	from := form.Config.OneOf.SiteGenericConfigInput.Values["from"]
	assert.Equal(t, siteapi.NewOptEntityID(eid(fixtures.ConnectionCourierSmtpID)), config.ConnectionID)
	assert.Equal(t, from, config.Address, "a sender is shown by the field its use schema names")
	stored, err := env.Unscoped.Integration.Get(t.Context(), testhelper.Key(created.ID))
	require.NoError(t, err)
	assert.NotContains(t, stored.ConfigEncrypted, from, "the settings are encrypted")
	assert.Equal(t, int64(fixtures.CourierID), stored.WorkspaceID)
	assert.Equal(t, new(int64(fixtures.ConnectionCourierSmtpID)), stored.ConnectionID)
	assert.Equal(t, channels.Email, stored.Channel)
	assert.Equal(t, string(form.Name.Value), stored.Name)
}

// An account of each relay Provider takes a sender, which may read the callbacks its Provider's
// manifest lists: a plain relay's several, and a named service's own.
func TestSiteIntegrationsCreateOnARelayOffersItsCallbacks(t *testing.T) {
	relay := lo.Map(smtp.New(smtp.Connection{}, false).Manifest.GetInboundAdapters(), func(a *integrationv1.InboundAdapter, _ int) string { return a.GetName() })
	for provider, tc := range map[string]struct {
		connectionID int64
		adapters     []string
	}{
		"smtp":     {fixtures.ConnectionCourierSmtpID, relay},
		"mailgun":  {fixtures.ConnectionCourierMailgunID, []string{"mailgun"}},
		"postmark": {fixtures.ConnectionCourierPostmarkID, []string{"postmark"}},
		"ses":      {fixtures.ConnectionCourierSesID, []string{"sns", "eventPublishing"}},
	} {
		t.Run(provider, func(t *testing.T) {
			env := testhelper.Setup(t)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
			form := fakeIntegrationForm(gofakeit.New(1), provider, tc.connectionID)

			created, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.NewOptEntityID(eid(tc.connectionID)), created.Config.OneOf.SiteGenericConfig.ConnectionID)
			assert.True(t, created.Inbound.Null, "a sender is saved without an adapter, to be chosen later (ADR 0232)")
			offered := lo.Map(created.InboundAdapters, func(a siteapi.SiteProviderInboundAdapter, _ int) string { return a.Name })
			assert.ElementsMatch(t, tc.adapters, offered)
			schemaless := lo.Filter(created.InboundAdapters, func(a siteapi.SiteProviderInboundAdapter, _ int) bool { return a.SecretSchema == "" })
			assert.Empty(t, schemaless, "each adapter says what secrets it takes")
			stored, err := env.Unscoped.Integration.Get(t.Context(), testhelper.Key(created.ID))
			require.NoError(t, err)
			assert.Equal(t, new(tc.connectionID), stored.ConnectionID)
		})
	}
}

func TestSiteIntegrationsCreateKeepsTheOptionalSettingsOfItsProvider(t *testing.T) {
	env := testhelper.Setup(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := &siteapi.SiteCreateIntegrationInput{
		Config: emailSenderInput("ses", eid(fixtures.ConnectionCourierSesID), "news@mail.courier.test", "configurationSet", "newsletter"),
	}

	created, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteSenderValues{"from": "news@mail.courier.test", "configurationSet": "newsletter"}, created.Config.OneOf.SiteGenericConfig.Values)
	stored := integrationConfig(t, env, testhelper.Key(created.ID))
	assert.Equal(t, map[string]string{"from": "news@mail.courier.test", "configurationSet": "newsletter"}, stored.Values)
}

func TestSiteIntegrationsCreateRefusesTheConnectionOfAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	pam := env.SiteActor(t, fixtures.PapermillOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.PapermillID)}
	form := fakeIntegrationForm(gofakeit.New(1), "mailgun", fixtures.ConnectionCourierMailgunID)

	_, err := pam.SiteIntegrationsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	senders := integrationsOn(t, env, fixtures.ConnectionCourierMailgunID)
	assert.Empty(t, senders)
}

// A Channel has one default: the new one takes the place of the old one.
func TestSiteIntegrationsCreateOfADefaultDemotesTheOldOne(t *testing.T) {
	env := testhelper.Setup(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := fakeIntegrationForm(gofakeit.New(1), "ses", fixtures.ConnectionCourierSesID)
	form.IsDefault = siteapi.NewOptBool(true)

	created, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, created.IsDefault)
	defaults := courierEmailDefaults(t, env)
	assert.Equal(t, []int64{testhelper.Key(created.ID)}, defaults)
}

func TestSiteIntegrationsUpdatePromotesADefaultAndDemotesTheOldOne(t *testing.T) {
	env := testhelper.Setup(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierSesID)}
	form := &siteapi.SiteUpdateIntegrationInput{IsDefault: siteapi.NewOptBool(true)}

	updated, err := cora.SiteIntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, updated.IsDefault)
	defaults := courierEmailDefaults(t, env)
	assert.Equal(t, []int64{fixtures.IntegrationCourierSesID}, defaults)
}

func TestAnAdminRenamesAnIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	adam := env.SiteActor(t, fixtures.CourierAdminEmail)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierSesID)}
	form := &siteapi.SiteUpdateIntegrationInput{Name: siteapi.NewOptName("Renamed")}

	updated, err := adam.SiteIntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Renamed", updated.Name)
	assert.Equal(t, "ses@mail.courier.test", updated.Config.OneOf.SiteGenericConfig.Address)
	stored, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierSesID)
	require.NoError(t, err)
	assert.Equal(t, "Renamed", stored.Name)
}

func TestSiteIntegrationsUpdateDisablesASender(t *testing.T) {
	env := testhelper.Setup(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierSesID)}
	form := &siteapi.SiteUpdateIntegrationInput{Enabled: siteapi.NewOptBool(false), IsDefault: siteapi.NewOptBool(false)}

	updated, err := cora.SiteIntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.False(t, updated.Enabled)
	assert.False(t, updated.IsDefault)
	stored, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierSesID)
	require.NoError(t, err)
	assert.False(t, stored.Enabled)
	assert.False(t, stored.IsDefault)
}

func TestSiteIntegrationsUpdateRefusesABlankName(t *testing.T) {
	env := testhelper.Setup(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierSesID)}
	form := &siteapi.SiteUpdateIntegrationInput{Name: siteapi.NewOptName(" ")}

	_, err := cora.SiteIntegrationsUpdate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusal.Fields, "name")
	stored, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierSesID)
	require.NoError(t, err)
	assert.Equal(t, fixtures.IntegrationCourierSesName, stored.Name)
}

func TestSiteIntegrationsSaveCredentialsMovesWhereASenderSendsFrom(t *testing.T) {
	env := testhelper.Setup(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierDefaultID)}
	form := fakeIntegrationConfigForm(gofakeit.New(1), "smtp", fixtures.ConnectionCourierSmtpID)

	saved, err := cora.SiteIntegrationsSaveCredentials(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.Config.OneOf.SiteGenericConfigInput.Values["from"], saved.Config.OneOf.SiteGenericConfig.Address)
	assert.Equal(t, fixtures.IntegrationCourierDefaultName, saved.Name)
	stored := integrationConfig(t, env, fixtures.IntegrationCourierDefaultID)
	assert.Equal(t, map[string]string(form.Config.OneOf.SiteGenericConfigInput.Values), stored.Values)
}

// The Provider of a sender is set when it is created, and its Connection is one of its own Workspace.
func TestSiteIntegrationsSaveCredentialsRefusesAnotherAccount(t *testing.T) {
	for name, tc := range map[string]struct {
		provider     string
		connectionID int64
		status       int
	}{
		"of another Provider":  {"smtp", fixtures.ConnectionCourierSmtpID, http.StatusBadRequest},
		"of another Workspace": {"ses", fixtures.ConnectionPapermillSesID, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierSesID)}
			form := fakeIntegrationConfigForm(gofakeit.New(1), tc.provider, tc.connectionID)

			_, err := cora.SiteIntegrationsSaveCredentials(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, tc.status)
			senders := integrationsOn(t, env, fixtures.ConnectionCourierSesID)
			assert.Contains(t, senders, int64(fixtures.IntegrationCourierSesID))
			config := integrationConfig(t, env, fixtures.IntegrationCourierSesID)
			assert.Equal(t, "ses", string(config.ProviderID))
			assert.Equal(t, map[string]string{"from": "ses@mail.courier.test"}, config.Values)
		})
	}
}

// Writing an Integration is for an owner or an admin.
func TestAMemberCannotChangeAnIntegration(t *testing.T) {
	workspace, sender := eid(fixtures.CourierID), eid(fixtures.IntegrationCourierSesID)
	for name, change := range map[string]func(context.Context, *siteapi.Client) error{
		"create": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteIntegrationsCreate(ctx, fakeIntegrationForm(gofakeit.New(1), "mailgun", fixtures.ConnectionCourierMailgunID), siteapi.SiteIntegrationsCreateParams{WorkspaceID: workspace})
			return err
		},
		"rename": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Name: siteapi.NewOptName("Mine")}, siteapi.SiteIntegrationsUpdateParams{WorkspaceID: workspace, IntegrationID: sender})
			return err
		},
		"save the settings": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteIntegrationsSaveCredentials(ctx, fakeIntegrationConfigForm(gofakeit.New(1), "ses", fixtures.ConnectionCourierSesID), siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: workspace, IntegrationID: sender})
			return err
		},
		"delete": func(ctx context.Context, c *siteapi.Client) error {
			return c.SiteIntegrationsDelete(ctx, siteapi.SiteIntegrationsDeleteParams{WorkspaceID: workspace, IntegrationID: sender})
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			milo := env.SiteActor(t, fixtures.CourierMemberEmail)

			err := change(t.Context(), milo)

			testhelper.SiteRefusal(t, err, http.StatusForbidden)
			added := integrationsOn(t, env, fixtures.ConnectionCourierMailgunID)
			assert.Empty(t, added)
			stored, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierSesID)
			require.NoError(t, err)
			assert.Equal(t, fixtures.IntegrationCourierSesName, stored.Name)
			assert.Nil(t, stored.DiscardedAt)
			config := integrationConfig(t, env, fixtures.IntegrationCourierSesID)
			assert.Equal(t, map[string]string{"from": "ses@mail.courier.test"}, config.Values)
		})
	}
}

// Reading stays open to a member, and only who may save the settings is shown them to edit.
func TestTheSettingsToEditAreShownToWhoMaySaveThem(t *testing.T) {
	for email, editable := range map[string]bool{fixtures.CourierAdminEmail: true, fixtures.CourierMemberEmail: false} {
		t.Run(email, func(t *testing.T) {
			env := testhelper.Setup(t)
			reader := env.SiteActor(t, email)
			params := siteapi.SiteIntegrationsGetParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierSesID)}

			sender, err := reader.SiteIntegrationsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, editable, sender.EditableSettings.IsSet())
		})
	}
}

func TestSiteConnectionsRefuseAnInsecureSesEndpoint(t *testing.T) {
	env := testhelper.Setup(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	authorization := siteapi.ConnectionSettings{
		"region": "eu-west-1", "accessKeyId": "fixture-key", "secretAccessKey": "fixture-secret", "endpoint": "http://relay.example.com",
	}
	form := fakeIntegrationAccountForm(gofakeit.New(1), "ses", authorization, emailFirstSender("ses"))

	_, err := cora.SiteConnectionsCreate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusal.Fields, "authorization.endpoint")
	saved, err := env.DB.Scoped(fixtures.CourierID).Connection().Query().Where(connection.Name(string(form.Name))).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, saved)
}
