package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteIntegrationsProviderLimitRoundTrips(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	// Unlimited by default: both limits read back as null.
	def, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), IntegrationId: testhelper.EID[siteapi.EntityId](1)})
	require.NoError(t, err)
	assert.True(t, def.MaxPerSecond.Null)
	assert.True(t, def.MaxPerDay.Null)

	upd := siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), IntegrationId: def.ID}
	updated, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{
		MaxPerSecond: siteapi.NewOptNilMaxPerSecond(14),
		MaxPerDay:    siteapi.NewOptNilMaxPerDay(50000),
	}, upd)
	require.NoError(t, err)
	res := updated
	assert.Equal(t, int32(14), res.MaxPerSecond.Or(0))
	assert.Equal(t, int32(50000), res.MaxPerDay.Or(0))

	// Omitting a limit keeps it; null clears it.
	partial, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{
		MaxPerDay: siteapi.OptNilMaxPerDay{Set: true, Null: true},
	}, upd)
	require.NoError(t, err)
	partialRes := partial
	assert.Equal(t, int32(14), partialRes.MaxPerSecond.Or(0), "omitted: unchanged")
	assert.True(t, partialRes.MaxPerDay.Null, "null: cleared")

	// Create accepts the limits too.
	created, err := c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("Limited SMTP"), Config: smtpInput(t, c, "smtp.example.com", "pw"),
		MaxPerSecond: siteapi.NewOptNilMaxPerSecond(2),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	assert.Equal(t, int32(2), created.MaxPerSecond.Or(0))
}

// The contract bounds a limit to 1..10 000 per second and 1..100 000 000 per day:
// the server refuses anything outside it and changes nothing.
func TestSiteIntegrationsProviderLimitIsBounded(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	upd := siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), IntegrationId: testhelper.EID[siteapi.EntityId](1)}

	for name, in := range map[string]*siteapi.SiteUpdateIntegrationInput{
		"zero per second":   {MaxPerSecond: siteapi.NewOptNilMaxPerSecond(0)},
		"negative per day":  {MaxPerDay: siteapi.NewOptNilMaxPerDay(-5)},
		"too fast":          {MaxPerSecond: siteapi.NewOptNilMaxPerSecond(10001)},
		"too many in a day": {MaxPerDay: siteapi.NewOptNilMaxPerDay(100000001)},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := c.SiteIntegrationsUpdate(ctx, in, upd)
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		})
	}

	got, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), IntegrationId: testhelper.EID[siteapi.EntityId](1)})
	require.NoError(t, err)
	assert.True(t, got.MaxPerSecond.Null, "a rejected update changed nothing")

	_, err = c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{
		MaxPerSecond: siteapi.NewOptNilMaxPerSecond(10000),
		MaxPerDay:    siteapi.NewOptNilMaxPerDay(100000000),
	}, upd)
	require.NoError(t, err, "the bounds themselves are allowed")
}

func TestSiteIntegrationsReportEffectiveLimitAndUsage(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.QuotaOwnerQuinnEmail)
	ctx := t.Context()
	params := siteapi.SiteIntegrationsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.QuotaID), IntegrationId: testhelper.EID[siteapi.EntityId](fixtures.IntegrationQuotaDefaultID)}

	// No limit: nothing effective, no source, an "unlimited" warning, and the two
	// fixture sends of the last 24 hours of Quota (a third is older, SES's is another row).
	got, err := c.SiteIntegrationsGet(ctx, params)
	require.NoError(t, err)
	status := got.ProviderLimit
	assert.True(t, status.PerSecond.Limit.Null)
	assert.True(t, status.PerSecond.Source.Null)
	assert.True(t, status.PerDay.Limit.Null)
	assert.Equal(t, []siteapi.ProviderLimitWarning{siteapi.ProviderLimitWarningUnlimited}, status.Warnings)
	assert.Equal(t, int32(2), status.SentLast24h)

	// A manual limit is the effective one, sourced "manual", and the warning goes.
	upd, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{
		MaxPerSecond: siteapi.NewOptNilMaxPerSecond(14),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.QuotaID), IntegrationId: testhelper.EID[siteapi.EntityId](fixtures.IntegrationQuotaDefaultID)})
	require.NoError(t, err)
	status = upd.ProviderLimit
	assert.Equal(t, int32(14), status.PerSecond.Limit.Or(0))
	assert.Equal(t, siteapi.ProviderLimitSourceManual, status.PerSecond.Source.Or(""))
	assert.True(t, status.PerDay.Limit.Null, "an unset window stays unlimited")
	assert.Empty(t, status.Warnings, "one ceiling is enough: nothing to warn about")

	// The list carries the same status and each row's own usage.
	list, err := c.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.QuotaID)})
	require.NoError(t, err)
	usage := map[siteapi.EntityId]int32{}
	for _, row := range list {
		usage[row.ID] = row.ProviderLimit.SentLast24h
	}
	assert.Equal(t, int32(2), usage[testhelper.EID[siteapi.EntityId](fixtures.IntegrationQuotaDefaultID)])
	assert.Equal(t, int32(1), usage[testhelper.EID[siteapi.EntityId](fixtures.IntegrationQuotaSesID)])
}

// The create form sends no adapter for an SES sender: it is saved with none, to be
// chosen when the Integration is edited (ADR 0232).
func TestSiteIntegrationsSESSavesWithoutAnAdapter(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("Custom SES"), Config: sesInput(t, c, ""),
		MaxPerSecond: siteapi.NewOptNilMaxPerSecond(1),
		MaxPerDay:    siteapi.NewOptNilMaxPerDay(200),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	assert.True(t, created.Inbound.Null)
}
