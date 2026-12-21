package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/integration"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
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

func smtpInput(t *testing.T, c *siteapi.Client, host, password string) siteapi.SiteCreateIntegrationConfigInput {
	t.Helper()
	return smtpInputAt(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "smtp", host, password)
}

func sesInput(t *testing.T, c *siteapi.Client, endpoint string) siteapi.SiteCreateIntegrationConfigInput {
	t.Helper()
	settings := siteapi.ConnectionSettings{"region": "eu-west-1", "accessKeyId": "fixture-key", "secretAccessKey": "fixture-secret"}
	if endpoint != "" {
		settings["endpoint"] = endpoint
	}
	id := siteEmailAccount(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "ses", settings)
	return emailSenderInput("ses", id, "noreply@acme.test")
}

func saveSMTPSettings(id siteapi.EntityID, from string) siteapi.SiteIntegrationConfigInput {
	return siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteIntegrationConfigInputSum(genericEmailSender("smtp", id, from))}
}

func saveEmailInput(input siteapi.SiteCreateIntegrationConfigInput) siteapi.SiteIntegrationConfigInput {
	return siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteIntegrationConfigInputSum(input.OneOf.SiteGenericConfigInput)}
}

func TestSiteIntegrationsCRUD(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}

	created, err := c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Name:   siteapi.NewOptName("Primary SMTP"),
		Config: smtpInput(t, c, "smtp.example.com", "s3cret-pass"),
	}, params)
	require.NoError(t, err)
	res := created
	assert.Equal(t, "smtp", res.Provider, "a generic sender names its Provider")
	assert.Equal(t, siteapi.IntegrationChannelEmail, res.Channel)
	assert.True(t, res.Enabled)

	smtpOut, ok := res.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	assert.Equal(t, "smtp", smtpOut.ProviderID)
	assert.NotEmpty(t, smtpOut.ConnectionID)
	assert.Equal(t, "noreply@acme.test", smtpOut.Address, "a sender is shown by the field its use schema names")

	// Stored config must be ciphertext, never the plaintext password.
	rowID := testhelper.Key(res.ID)
	row, err := env.Unscoped.Integration.Get(ctx, rowID)
	require.NoError(t, err)
	assert.NotEmpty(t, row.ConfigEncrypted)
	assert.NotContains(t, row.ConfigEncrypted, "s3cret-pass", "password is not stored in cleartext")
	assert.NotContains(t, row.ConfigEncrypted, "smtp.example.com", "config is encrypted, not cleartext")

	// Fetch the created integration back by id (selection by key).
	gotRes, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: res.ID})
	require.NoError(t, err)
	assert.Equal(t, res.ID, gotRes.ID)

	// Rename the sender, then edit where it sends from.
	updated, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{
		Name: siteapi.NewOptName("Renamed SMTP"),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: res.ID})
	require.NoError(t, err)
	assert.Equal(t, "Renamed SMTP", updated.Name)
	saved, err := saveCredentials(t, c, res.ID, new(saveSMTPSettings(smtpOut.ConnectionID.Value, "sender@example.com")))
	require.NoError(t, err)
	savedSMTP, ok := saved.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	assert.Equal(t, "sender@example.com", savedSMTP.Address)
	assert.Equal(t, "Renamed SMTP", saved.Name)

	// Delete takes it out of the list for good; the row is discarded, not removed (ADR 0049).
	deleteErr := deleteIntegration(t, c, testhelper.Key(res.ID))
	require.NoError(t, deleteErr)
	listed := listIntegrations(t, c)
	assert.NotContains(t, integrationIDs(listed), testhelper.Key(res.ID))
}

func TestSiteIntegrationsRejectsWrongProviderOnUpdate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	// Moving a sender to another Provider is rejected: the Provider is set when it is created.
	_, err := saveCredentials(t, c, testhelper.EID[siteapi.EntityID](fixtures.IntegrationAcmeGenericAID), new(saveEmailInput(smtpInput(t, c, "smtp.example.com", "pw"))))
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestSiteIntegrationsSingleDefaultPerChannel(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}

	created, err := c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Name:      siteapi.NewOptName("New default"),
		IsDefault: siteapi.NewOptBool(true),
		Config:    sesInput(t, c, ""),
	}, params)
	require.NoError(t, err)
	assert.True(t, created.IsDefault)

	// Creating a new default must have demoted the old one.
	gotFirst, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: testhelper.EID[siteapi.EntityID](fixtures.IntegrationAcmeDefaultID)})
	require.NoError(t, err)
	assert.False(t, gotFirst.IsDefault, "only one default per channel")

	// Exactly one row is default for the email channel.
	defaults, err := env.DB.Scoped(fixtures.AcmeID).Integration().Query().
		Where(integration.ChannelEQ(channels.Email), integration.IsDefault(true)).
		IDs(ctx)
	require.NoError(t, err)
	assert.Equal(t, []int64{testhelper.Key(created.ID)}, defaults)
}

func TestSiteIntegrationsPromoteViaUpdate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	// Promote a relay to default via update; this must demote the old default in the
	// same transaction (see promote path in SiteIntegrationsUpdate).
	updated, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{
		IsDefault: siteapi.NewOptBool(true),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: testhelper.EID[siteapi.EntityID](fixtures.IntegrationAcmeGenericAID)})
	require.NoError(t, err)
	assert.True(t, updated.IsDefault)

	gotFirst, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: testhelper.EID[siteapi.EntityID](fixtures.IntegrationAcmeDefaultID)})
	require.NoError(t, err)
	assert.False(t, gotFirst.IsDefault, "promoting a relay demotes the old default")

	defaults, err := env.DB.Scoped(fixtures.AcmeID).Integration().Query().
		Where(integration.ChannelEQ(channels.Email), integration.IsDefault(true)).
		IDs(ctx)
	require.NoError(t, err)
	assert.Equal(t, []int64{int64(fixtures.IntegrationAcmeGenericAID)}, defaults)
}

func TestSiteIntegrationsScopedToWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteIntegrationsList(t.Context(), siteapi.SiteIntegrationsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](999999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteIntegrationsWritesNeedAnOwnerOrAdmin(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := testhelper.EID[siteapi.EntityID](fixtures.IntegrationAcmeSmtpLoginID)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)

	_, err := member.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("Mine"), Config: smtpSenderInput(testhelper.EID[siteapi.EntityID](999999), "sender@example.com"),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	_, err = saveCredentials(t, member, id, new(saveSMTPSettings(id, "sender@example.com")))
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	err = member.SiteIntegrationsDelete(ctx, siteapi.SiteIntegrationsDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: id})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	// Reading stays open to a member, secrets redacted.
	_, err = member.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: id})
	require.NoError(t, err)

	// An admin manages them.
	_, err = env.SiteActor(t, fixtures.AdminAliceEmail).SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{
		Name: siteapi.NewOptName("Renamed"),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: id})
	require.NoError(t, err)
}

func TestSiteConnectionsRefuseAnInsecureSesEndpoint(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: an insecure endpoint must be refused at the Connection boundary.
	_, err := c.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		Name: "SES", ProviderID: "ses",
		Authorization: siteapi.ConnectionSettings{
			"region": "eu-west-1", "accessKeyId": "fixture-key", "secretAccessKey": "fixture-secret",
			"endpoint": "http://relay.example.com",
		},
		Sender: emailFirstSender("ses"),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/authorization/endpoint")
}

func TestSiteIntegrationsUsesSESConnection(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	other := env.SiteActor(t, fixtures.OwnerJaneEmail)
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	globex := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)
	connection, err := owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		Name: "SES account", ProviderID: "ses",
		Authorization: siteapi.ConnectionSettings{
			"region": "eu-west-1", "accessKeyId": "fixture-access", "secretAccessKey": t.Name(),
			"endpoint": "https://ses.example.com",
		},
		Sender: emailFirstSender("ses"),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme})
	require.NoError(t, err)

	input := &siteapi.SiteCreateIntegrationInput{
		Config:       emailSenderInput("ses", connection.ID, "news@acme.test", "configurationSet", "newsletter"),
		MaxPerSecond: siteapi.NewOptNilMaxPerSecond(1),
		MaxPerDay:    siteapi.NewOptNilMaxPerDay(100),
	}
	_, err = other.SiteIntegrationsCreate(t.Context(), input, siteapi.SiteIntegrationsCreateParams{WorkspaceID: globex})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	created, err := owner.SiteIntegrationsCreate(t.Context(), input, siteapi.SiteIntegrationsCreateParams{WorkspaceID: acme})
	require.NoError(t, err)
	sender, ok := created.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	assert.Equal(t, siteapi.NewOptEntityID(connection.ID), sender.ConnectionID)
	assert.Equal(t, "newsletter", sender.Values["configurationSet"])
}

func TestSiteIntegrationsUsesSMTPConnections(t *testing.T) {
	for provider, adapters := range map[string][]string{
		"smtp": {"sns", "eventPublishing", "postmark", "mailgun"}, "mailgun": {"mailgun"}, "postmark": {"postmark"},
	} {
		t.Run(provider, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			other := env.SiteActor(t, fixtures.OwnerJaneEmail)
			acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
			globex := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)
			catalog, err := owner.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: acme})
			require.NoError(t, err)
			entry, ok := lo.Find(catalog, func(entry siteapi.SiteProviderCatalogEntry) bool {
				return entry.ProviderID == provider
			})
			require.True(t, ok)
			assert.NotEmpty(t, entry.AccountSchema)
			connection, err := owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
				Name: siteapi.Name(provider), ProviderID: provider,
				Authorization: smtpAccountSettings(provider, "smtp.example.com", t.Name()), Sender: emailFirstSender(provider),
			}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme})
			require.NoError(t, err)
			input := &siteapi.SiteCreateIntegrationInput{Config: emailSenderInput(provider, connection.ID, "news@acme.test")}
			_, err = other.SiteIntegrationsCreate(t.Context(), input, siteapi.SiteIntegrationsCreateParams{WorkspaceID: globex})
			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			created, err := owner.SiteIntegrationsCreate(t.Context(), input, siteapi.SiteIntegrationsCreateParams{WorkspaceID: acme})
			require.NoError(t, err)
			sender, ok := created.Config.OneOf.GetSiteGenericConfig()
			require.True(t, ok)
			assert.Equal(t, siteapi.NewOptEntityID(connection.ID), sender.ConnectionID)
			assert.ElementsMatch(t, adapters, lo.Map(created.InboundAdapters, func(a siteapi.SiteProviderInboundAdapter, _ int) string { return a.Name }))
		})
	}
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
