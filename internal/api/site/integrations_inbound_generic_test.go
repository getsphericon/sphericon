package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The `generic` Inbound adapter (ADR 0254) through the Site API: chosen on an SMTP Integration with
// its signing secret and its declaration as typed settings, refused on the setting's own field,
// the secret rotating and retiring.

var (
	genericSecret     = testhelper.SigningSecret("generic-0123456789")
	genericSecretNext = testhelper.SigningSecret("generic-next-0123456789")
)

func genericInbound(secret string, reports ...siteapi.GenericReport) siteapi.OptNilSiteCreateInboundInput {
	if reports == nil {
		reports = []siteapi.GenericReport{}
	}
	return createWith(siteapi.NewSiteCreateGenericInboundInputSiteCreateInboundInputSum(siteapi.SiteCreateGenericInboundInput{
		Adapter: siteapi.SiteCreateGenericInboundInputAdapterGeneric, Secret: siteapi.NewSecret(secret), Reports: reports,
	}))
}

func genericInboundUpdate(secret string, reports ...siteapi.GenericReport) siteapi.OptNilSiteInboundInput {
	if reports == nil {
		reports = []siteapi.GenericReport{}
	}
	return updateWith(siteapi.NewSiteGenericInboundInputSiteInboundInputSum(siteapi.SiteGenericInboundInput{
		Adapter: siteapi.SiteGenericInboundInputAdapterGeneric, Secret: siteapi.KeptSecret(secret), Reports: reports,
	}))
}

func createSMTPWith(t *testing.T, c *siteapi.Client, in siteapi.OptNilSiteCreateInboundInput) (*siteapi.SiteIntegrationResource, error) { //nolint:gocritic // hugeParam: a generated union is passed whole, as the client takes it
	t.Helper()
	// test writes: the SMTP Integration create with an inbound adapter is the operation under test
	return c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("Relay"), Config: smtpInput("relay.example.com", "pw"), Inbound: in,
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
}

func genericOf(t *testing.T, row *siteapi.SiteIntegrationResource) siteapi.SiteGenericInbound {
	t.Helper()
	require.False(t, row.Inbound.Null, "the Integration names an inbound adapter")
	g, ok := row.Inbound.Value.OneOf.GetSiteGenericInbound()
	require.True(t, ok)
	return g
}

func TestSiteSMTPIntegrationTakesTheGenericAdapter(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := createSMTPWith(t, c, genericInbound(genericSecret, siteapi.GenericReportComplaint, siteapi.GenericReportDelivery))
	require.NoError(t, err)

	g := genericOf(t, created)
	assert.Equal(t, []siteapi.GenericReport{siteapi.GenericReportComplaint, siteapi.GenericReportDelivery}, g.Reports)
	assert.Equal(t, []siteapi.GenericSecret{siteapi.GenericSecretSecret}, g.SecretsSet, "the secret is set and never shown")
	assert.Empty(t, g.SecretsRetiring)
}

func TestSiteGenericAdapterDeclaresNothingWithAnEmptyList(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := createSMTPWith(t, c, genericInbound(genericSecret))
	require.NoError(t, err)

	got := genericOf(t, created)
	assert.Empty(t, got.Reports)
}

func TestSiteGenericAdapterRefusesAMissingOrBadSecretOnItsField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, missing := createSMTPWith(t, c, genericInbound("", siteapi.GenericReportComplaint))
	_, malformed := createSMTPWith(t, c, genericInbound("not-a-secret", siteapi.GenericReportComplaint))

	missingFields := refusedFields(t, missing)
	malformedFields := refusedFields(t, malformed)
	assert.Contains(t, missingFields, "/inbound/secret")
	assert.Contains(t, malformedFields, "/inbound/secret")
}

func TestSiteGenericAdapterRefusesARepeatedKindOnTheDeclaration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := createSMTPWith(t, c, genericInbound(genericSecret, siteapi.GenericReportComplaint, siteapi.GenericReportComplaint))

	fields := refusedFields(t, err)
	assert.Contains(t, fields, "/inbound/reports")
}

func TestSiteGenericSecretRotatesAndRetires(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	created, err := createSMTPWith(t, c, genericInbound(genericSecret, siteapi.GenericReportDelivery))
	require.NoError(t, err)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: created.ID}

	// test writes: the updates are the operations under test
	kept, err := c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{
		Inbound: genericInboundUpdate("", siteapi.GenericReportDelivery, siteapi.GenericReportComplaint),
	}, params)
	require.NoError(t, err)
	keptSide := genericOf(t, kept)
	assert.Equal(t, []siteapi.GenericSecret{siteapi.GenericSecretSecret}, keptSide.SecretsSet, "a blank secret keeps the stored one")
	assert.Empty(t, keptSide.SecretsRetiring)
	assert.Equal(t, []siteapi.GenericReport{siteapi.GenericReportDelivery, siteapi.GenericReportComplaint}, keptSide.Reports)

	rotated, err := c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{
		Inbound: genericInboundUpdate(genericSecretNext, siteapi.GenericReportDelivery),
	}, params)
	require.NoError(t, err)
	rotatedSide := genericOf(t, rotated)
	assert.Equal(t, []siteapi.GenericSecret{siteapi.GenericSecretSecret}, rotatedSide.SecretsRetiring)

	retired, err := c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{
		RetireSecrets: siteapi.NewOptBool(true),
	}, params)
	require.NoError(t, err)
	retiredSide := genericOf(t, retired)
	assert.Empty(t, retiredSide.SecretsRetiring)
	assert.Equal(t, []siteapi.GenericSecret{siteapi.GenericSecretSecret}, retiredSide.SecretsSet)
}

func TestSiteSESProviderTakesNoGenericAdapter(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: the create is the operation under test
	_, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("SES"), Config: sesInput("eu-west-1", "AKIA1234", "secret"),
		Inbound: genericInbound(genericSecret),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})

	fields := refusedFields(t, err)
	assert.Contains(t, fields, "/inbound/adapter")
}
