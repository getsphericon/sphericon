package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/integration"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

func smtpInput(host, password string) siteapi.SiteCreateIntegrationConfigInput {
	return siteapi.SiteCreateIntegrationConfigInput{
		OneOf: siteapi.NewSiteSmtpConfigInputSiteCreateIntegrationConfigInputSum(siteapi.SiteSmtpConfigInput{
			Kind:     siteapi.SiteSmtpConfigInputKindSMTP,
			Host:     host,
			Port:     587,
			Username: "mailer",
			Password: password,
			From:     "noreply@acme.test",
		}),
	}
}

func sesInput(region, accessKey, secret string) siteapi.SiteCreateIntegrationConfigInput {
	return siteapi.SiteCreateIntegrationConfigInput{
		OneOf: siteapi.NewSiteCreateSesConfigInputSiteCreateIntegrationConfigInputSum(siteapi.SiteCreateSesConfigInput{
			Kind:            siteapi.SiteCreateSesConfigInputKindSes,
			Region:          region,
			AccessKeyId:     siteapi.NewSecret(accessKey),
			SecretAccessKey: siteapi.NewSecret(secret),
			From:            "noreply@acme.test",
		}),
	}
}

// saveSMTPInput and saveSesInput are the configs a save of the credentials writes, whose blank
// secret keeps the stored one.
func saveSMTPInput(host, password string) siteapi.SiteIntegrationConfigInput {
	return siteapi.SiteIntegrationConfigInput{
		OneOf: siteapi.NewSiteSmtpConfigInputSiteIntegrationConfigInputSum(siteapi.SiteSmtpConfigInput{
			Kind:     siteapi.SiteSmtpConfigInputKindSMTP,
			Host:     host,
			Port:     587,
			Username: "mailer",
			Password: password,
			From:     "noreply@acme.test",
		}),
	}
}

func saveSesInput(region, accessKey, secret string) siteapi.SiteIntegrationConfigInput {
	return siteapi.SiteIntegrationConfigInput{
		OneOf: siteapi.NewSiteSesConfigInputSiteIntegrationConfigInputSum(siteapi.SiteSesConfigInput{
			Kind:            siteapi.SiteSesConfigInputKindSes,
			Region:          region,
			AccessKeyId:     siteapi.KeptSecret(accessKey),
			SecretAccessKey: siteapi.KeptSecret(secret),
			From:            "noreply@acme.test",
		}),
	}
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
			OneOf: compatibleInput("https://email.example.com").OneOf,
		},
	}, params)
	require.NoError(t, err)
	res := created

	// The endpoint is not a secret, so it round-trips on read.
	sesOut, ok := res.Config.OneOf.GetSiteSesCompatibleConfig()
	require.Truef(t, ok, "config is sesCompatible")
	assert.Equal(t, "https://email.example.com", sesOut.Endpoint)

	// An Amazon SES integration reads back as ses, which has no endpoint.
	plain, err := c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Name:   siteapi.NewOptName("AWS"),
		Config: sesInput("eu-west-1", "AKIA5678", "secret"),
	}, params)
	require.NoError(t, err)
	plainSes, ok := plain.Config.OneOf.GetSiteSesConfig()
	require.Truef(t, ok, "config is ses")
	assert.Equal(t, "eu-west-1", plainSes.Region)
}

func TestSiteIntegrationsCRUD(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}

	created, err := c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Name:   siteapi.NewOptName("Primary SMTP"),
		Config: smtpInput("smtp.example.com", "s3cret-pass"),
	}, params)
	require.NoError(t, err)
	res := created
	assert.Equal(t, siteapi.IntegrationProviderSMTP, res.Provider)
	assert.Equal(t, siteapi.IntegrationChannelEmail, res.Channel)
	assert.True(t, res.Enabled)

	// The returned config is the redacted SMTP variant: host is present, and the
	// type itself has no password field, so the secret cannot leak.
	smtpOut, ok := res.Config.OneOf.GetSiteSmtpConfig()
	require.Truef(t, ok, "config is smtp")
	assert.Equal(t, "smtp.example.com", smtpOut.Host)
	assert.Equal(t, "mailer", smtpOut.Username)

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

	// Rename it, then re-supply its credentials.
	updated, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{
		Name: siteapi.NewOptName("Renamed SMTP"),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: res.ID})
	require.NoError(t, err)
	assert.Equal(t, "Renamed SMTP", updated.Name)
	saved, err := saveCredentials(t, c, res.ID, new(saveSMTPInput("smtp2.example.com", "new-pass")))
	require.NoError(t, err)
	savedSMTP, ok := saved.Config.OneOf.GetSiteSmtpConfig()
	require.True(t, ok)
	assert.Equal(t, "smtp2.example.com", savedSMTP.Host)
	assert.Equal(t, "Renamed SMTP", saved.Name, "saving credentials leaves the rest")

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
	_, err := saveCredentials(t, c, testhelper.EID[siteapi.EntityId](fixtures.IntegrationAcmeGenericAID), new(saveSesInput("eu-west-1", "AKIA", "secret")))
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
		Config:    sesInput("eu-west-1", "AKIA1234", "secret"),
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
		Name: siteapi.NewOptName("Mine"), Config: smtpInput("attacker.example", "pw"),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	_, err = saveCredentials(t, member, id, new(saveSMTPInput("attacker.example", "")))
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

func TestSiteIntegrationsBlankSecretIsKeptOnlyForTheSameDestination(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// The relay logs in to smtp.example.com:587 as mailer with a stored password.
	id := testhelper.EID[siteapi.EntityId](fixtures.IntegrationAcmeSmtpLoginID)

	// Same host, port and username: the blank password keeps the stored one.
	_, err := saveCredentials(t, c, id, new(saveSMTPInput("smtp.example.com", "")))
	require.NoError(t, err)

	// A new host with a blank password is refused rather than sent the stored secret.
	_, err = saveCredentials(t, c, id, new(saveSMTPInput("attacker.example", "")))
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	// Supplying the password again is how a destination changes.
	_, err = saveCredentials(t, c, id, new(saveSMTPInput("smtp2.example.com", "new-pass")))
	require.NoError(t, err)
}

func TestSiteIntegrationsSesBlankSecretFollowsRegionAndKey(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	created, err := c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("AWS"), Config: sesInput("eu-west-1", "AKIA1234", "secret"),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	id := created.ID

	_, err = saveCredentials(t, c, id, new(saveSesInput("eu-west-1", "AKIA1234", "")))
	require.NoError(t, err)

	for name, cfg := range map[string]siteapi.SiteIntegrationConfigInput{
		"new key id": saveSesInput("eu-west-1", "AKIA9999", ""),
		"new region": saveSesInput("us-east-1", "AKIA1234", ""),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := saveCredentials(t, c, id, &cfg)
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		})
	}
}

func TestSiteIntegrationsRefuseABlankOrInsecureSesEndpoint(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	for _, endpoint := range []string{"http://169.254.169.254", ""} {
		_, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
			Name:   siteapi.NewOptName("Bad"),
			Config: compatibleInput(endpoint),
		}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
		problem := problemOf(t, err)
		assert.Contains(t, problem, "/config/endpoint", "endpoint %q", endpoint)
	}
}
