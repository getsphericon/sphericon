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

func siteEmailAccount(t *testing.T, c *siteapi.Client, workspace siteapi.EntityId, provider string, settings siteapi.ConnectionSettings) siteapi.EntityId {
	t.Helper()
	// test writes: authorize the Connection used by the sender under test.
	row, err := c.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		Name: siteapi.Name(provider), ProviderId: provider, Authorization: settings,
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)
	return row.ID
}

func smtpInputAt(t *testing.T, c *siteapi.Client, workspace siteapi.EntityId, provider, host, password string) siteapi.SiteCreateIntegrationConfigInput {
	t.Helper()
	id := siteEmailAccount(t, c, workspace, provider, smtpAccountSettings(provider, host, password))
	return smtpSenderInput(id, "noreply@acme.test")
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

func smtpSenderInput(id siteapi.EntityId, from siteapi.EmailAddress) siteapi.SiteCreateIntegrationConfigInput {
	return siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteConnectedSmtpConfigInputSiteCreateIntegrationConfigInputSum(
		siteapi.SiteConnectedSmtpConfigInput{ConnectionId: id, From: from},
	)}
}

func smtpInput(t *testing.T, c *siteapi.Client, host, password string) siteapi.SiteCreateIntegrationConfigInput {
	t.Helper()
	return smtpInputAt(t, c, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), "smtp", host, password)
}

func sesInput(t *testing.T, c *siteapi.Client, endpoint string) siteapi.SiteCreateIntegrationConfigInput {
	t.Helper()
	settings := siteapi.ConnectionSettings{"region": "eu-west-1", "accessKeyId": "fixture-key", "secretAccessKey": "fixture-secret"}
	if endpoint != "" {
		settings["endpoint"] = endpoint
	}
	id := siteEmailAccount(t, c, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), "ses", settings)
	return siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteConnectedSesConfigInputSiteCreateIntegrationConfigInputSum(
		siteapi.SiteConnectedSesConfigInput{ConnectionId: id, From: "noreply@acme.test"},
	)}
}

func saveSMTPSettings(id siteapi.EntityId, from siteapi.EmailAddress) siteapi.SiteIntegrationConfigInput {
	return siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteConnectedSmtpConfigInputSiteIntegrationConfigInputSum(
		siteapi.SiteConnectedSmtpConfigInput{ConnectionId: id, From: from},
	)}
}

func saveEmailInput(input siteapi.SiteCreateIntegrationConfigInput) siteapi.SiteIntegrationConfigInput {
	return siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteConnectedSesConfigInputSiteIntegrationConfigInputSum(
		input.OneOf.SiteConnectedSesConfigInput,
	)}
}

func TestSiteIntegrationsSesEndpointRoundTrips(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}

	// SES integration targeting an SES-compatible endpoint (e.g. a self-hosted gateway), which
	// takes its Provider limit.
	created, err := c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Name:         siteapi.NewOptName("Custom SES"),
		MaxPerSecond: siteapi.NewOptNilMaxPerSecond(1),
		MaxPerDay:    siteapi.NewOptNilMaxPerDay(200),
		Config: siteapi.SiteCreateIntegrationConfigInput{
			OneOf: sesInput(t, c, "https://email.example.com").OneOf,
		},
	}, params)
	require.NoError(t, err)
	res := created

	// The sender reports a compatible endpoint without copying the account settings.
	sesOut, ok := res.Config.OneOf.GetSiteConnectedSesConfig()
	require.Truef(t, ok, "config is sesCompatible")
	assert.True(t, sesOut.Compatible)

	// An Amazon SES Connection uses the default endpoint.
	plain, err := c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Name:   siteapi.NewOptName("AWS"),
		Config: sesInput(t, c, ""),
	}, params)
	require.NoError(t, err)
	plainSes, ok := plain.Config.OneOf.GetSiteConnectedSesConfig()
	require.Truef(t, ok, "config is ses")
	assert.False(t, plainSes.Compatible)
}

func TestSiteIntegrationsCRUD(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}

	created, err := c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Name:   siteapi.NewOptName("Primary SMTP"),
		Config: smtpInput(t, c, "smtp.example.com", "s3cret-pass"),
	}, params)
	require.NoError(t, err)
	res := created
	assert.Equal(t, "smtp", res.Provider)
	assert.Equal(t, siteapi.IntegrationChannelEmail, res.Channel)
	assert.True(t, res.Enabled)

	smtpOut, ok := res.Config.OneOf.GetSiteConnectedSmtpConfig()
	require.True(t, ok)
	assert.NotEmpty(t, smtpOut.ConnectionId)

	// Stored config must be ciphertext, never the plaintext password.
	rowID := testhelper.Key(res.ID)
	row, err := env.Unscoped.Integration.Get(ctx, rowID)
	require.NoError(t, err)
	assert.NotEmpty(t, row.ConfigEncrypted)
	assert.NotContains(t, row.ConfigEncrypted, "s3cret-pass", "password is not stored in cleartext")
	assert.NotContains(t, row.ConfigEncrypted, "smtp.example.com", "config is encrypted, not cleartext")

	// Fetch the created integration back by id (selection by key).
	gotRes, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: res.ID})
	require.NoError(t, err)
	assert.Equal(t, res.ID, gotRes.ID)

	// Rename the sender, then edit where it sends from.
	updated, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{
		Name: siteapi.NewOptName("Renamed SMTP"),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: res.ID})
	require.NoError(t, err)
	assert.Equal(t, "Renamed SMTP", updated.Name)
	saved, err := saveCredentials(t, c, res.ID, new(siteapi.SiteIntegrationConfigInput{
		OneOf: siteapi.NewSiteConnectedSmtpConfigInputSiteIntegrationConfigInputSum(siteapi.SiteConnectedSmtpConfigInput{
			ConnectionId: smtpOut.ConnectionId, From: "sender@example.com",
		}),
	}))
	require.NoError(t, err)
	savedSMTP, ok := saved.Config.OneOf.GetSiteConnectedSmtpConfig()
	require.True(t, ok)
	assert.Equal(t, siteapi.EmailAddress("sender@example.com"), savedSMTP.From)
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

	// Swapping an SMTP relay's config to a different provider kind is rejected.
	_, err := saveCredentials(t, c, testhelper.EID[siteapi.EntityId](fixtures.IntegrationAcmeGenericAID), new(saveEmailInput(sesInput(t, c, ""))))
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestSiteIntegrationsSingleDefaultPerChannel(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}

	created, err := c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Name:      siteapi.NewOptName("New default"),
		IsDefault: siteapi.NewOptBool(true),
		Config:    sesInput(t, c, ""),
	}, params)
	require.NoError(t, err)
	assert.True(t, created.IsDefault)

	// Creating a new default must have demoted the old one.
	gotFirst, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](fixtures.IntegrationAcmeDefaultID)})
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
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](fixtures.IntegrationAcmeGenericAID)})
	require.NoError(t, err)
	assert.True(t, updated.IsDefault)

	gotFirst, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](fixtures.IntegrationAcmeDefaultID)})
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

	_, err := c.SiteIntegrationsList(t.Context(), siteapi.SiteIntegrationsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](999999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteIntegrationsWritesNeedAnOwnerOrAdmin(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := testhelper.EID[siteapi.EntityId](fixtures.IntegrationAcmeSmtpLoginID)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)

	_, err := member.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("Mine"), Config: smtpSenderInput(testhelper.EID[siteapi.EntityId](999999), "sender@example.com"),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	_, err = saveCredentials(t, member, id, new(saveSMTPSettings(id, "sender@example.com")))
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	err = member.SiteIntegrationsDelete(ctx, siteapi.SiteIntegrationsDeleteParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: id})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	// Reading stays open to a member, secrets redacted.
	_, err = member.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: id})
	require.NoError(t, err)

	// An admin manages them.
	_, err = env.SiteActor(t, fixtures.AdminAliceEmail).SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{
		Name: siteapi.NewOptName("Renamed"),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: id})
	require.NoError(t, err)
}

func TestSiteConnectionsRefuseAnInsecureSesEndpoint(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: an insecure endpoint must be refused at the Connection boundary.
	_, err := c.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		Name: "SES", ProviderId: "ses",
		Authorization: siteapi.ConnectionSettings{
			"region": "eu-west-1", "accessKeyId": "fixture-key", "secretAccessKey": "fixture-secret",
			"endpoint": "http://relay.example.com",
		},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/authorization/endpoint")
}

func TestSiteIntegrationsUsesSESConnection(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	other := env.SiteActor(t, fixtures.OwnerJaneEmail)
	acme := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	globex := testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
	connection, err := owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		Name: "SES account", ProviderId: "ses",
		Authorization: siteapi.ConnectionSettings{
			"region": "eu-west-1", "accessKeyId": "fixture-access", "secretAccessKey": t.Name(),
			"endpoint": "https://ses.example.com",
		},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: acme})
	require.NoError(t, err)

	input := &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{
			OneOf: siteapi.NewSiteConnectedSesConfigInputSiteCreateIntegrationConfigInputSum(siteapi.SiteConnectedSesConfigInput{
				Kind: siteapi.SiteConnectedSesConfigInputKindConnectedSes, ConnectionId: connection.ID,
				From: "news@acme.test", ConfigurationSet: "newsletter",
			}),
		},
		MaxPerSecond: siteapi.NewOptNilMaxPerSecond(1),
		MaxPerDay:    siteapi.NewOptNilMaxPerDay(100),
	}
	_, err = other.SiteIntegrationsCreate(t.Context(), input, siteapi.SiteIntegrationsCreateParams{WorkspaceId: globex})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	created, err := owner.SiteIntegrationsCreate(t.Context(), input, siteapi.SiteIntegrationsCreateParams{WorkspaceId: acme})
	require.NoError(t, err)
	sender, ok := created.Config.OneOf.GetSiteConnectedSesConfig()
	require.True(t, ok)
	assert.Equal(t, connection.ID, sender.ConnectionId)
	assert.Equal(t, siteapi.SiteSesConfigurationSet("newsletter"), sender.ConfigurationSet)
	assert.True(t, sender.Compatible)
}

func TestSiteIntegrationsUsesSMTPConnections(t *testing.T) {
	for provider, adapters := range map[string][]string{
		"smtp": {"sns", "eventPublishing", "postmark", "mailgun"}, "mailgun": {"mailgun"}, "postmark": {"postmark"},
	} {
		t.Run(provider, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			other := env.SiteActor(t, fixtures.OwnerJaneEmail)
			acme := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
			globex := testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
			catalog, err := owner.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceId: acme})
			require.NoError(t, err)
			entry, ok := lo.Find(catalog, func(entry siteapi.SiteProviderCatalogEntry) bool {
				return entry.ProviderId == provider
			})
			require.True(t, ok)
			assert.NotEmpty(t, entry.AccountSchema)
			connection, err := owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
				Name: siteapi.Name(provider), ProviderId: provider,
				Authorization: smtpAccountSettings(provider, "smtp.example.com", t.Name()),
			}, siteapi.SiteConnectionsCreateParams{WorkspaceId: acme})
			require.NoError(t, err)
			input := &siteapi.SiteCreateIntegrationInput{
				Config: siteapi.SiteCreateIntegrationConfigInput{
					OneOf: siteapi.NewSiteConnectedSmtpConfigInputSiteCreateIntegrationConfigInputSum(siteapi.SiteConnectedSmtpConfigInput{
						Kind: siteapi.SiteConnectedSmtpConfigInputKindConnectedSmtp, ConnectionId: connection.ID,
						From: "news@acme.test",
					}),
				},
			}
			_, err = other.SiteIntegrationsCreate(t.Context(), input, siteapi.SiteIntegrationsCreateParams{WorkspaceId: globex})
			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			created, err := owner.SiteIntegrationsCreate(t.Context(), input, siteapi.SiteIntegrationsCreateParams{WorkspaceId: acme})
			require.NoError(t, err)
			sender, ok := created.Config.OneOf.GetSiteConnectedSmtpConfig()
			require.True(t, ok)
			assert.Equal(t, connection.ID, sender.ConnectionId)
			assert.ElementsMatch(t, adapters, lo.Map(created.InboundAdapters, func(a siteapi.SiteProviderInboundAdapter, _ int) string { return a.Name }))
		})
	}
}
