package site_test

import (
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/go-faster/jx"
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
	def, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceId: fixtures.AcmeID, ID: 1})
	require.NoError(t, err)
	assert.True(t, def.MaxPerSecond.Null)
	assert.True(t, def.MaxPerDay.Null)

	upd := siteapi.SiteIntegrationsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: def.ID}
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
		Name: siteapi.NewOptName("Limited SMTP"), Config: smtpInput("smtp.example.com", "pw"),
		MaxPerSecond: siteapi.NewOptNilMaxPerSecond(2),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)
	assert.Equal(t, int32(2), created.MaxPerSecond.Or(0))
}

// The contract bounds a limit to 1..10 000 per second and 1..100 000 000 per day:
// the server refuses anything outside it and changes nothing.
func TestSiteIntegrationsProviderLimitIsBounded(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	upd := siteapi.SiteIntegrationsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: 1}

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

	got, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceId: fixtures.AcmeID, ID: 1})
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
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteIntegrationsGetParams{WorkspaceId: fixtures.AcmeID, ID: 1}

	// No limit: nothing effective, no source, an "unlimited" warning, and the two
	// fixture sends of the last 24 hours (a third is older, SES's is another row).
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
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: 1})
	require.NoError(t, err)
	status = upd.ProviderLimit
	assert.Equal(t, int32(14), status.PerSecond.Limit.Or(0))
	assert.Equal(t, siteapi.ProviderLimitSourceManual, status.PerSecond.Source.Or(""))
	assert.True(t, status.PerDay.Limit.Null, "an unset window stays unlimited")
	assert.Empty(t, status.Warnings, "one ceiling is enough: nothing to warn about")

	// The list carries the same status and each row's own usage.
	list, err := c.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)
	usage := map[siteapi.EntityId]int32{}
	for _, row := range list {
		usage[row.ID] = row.ProviderLimit.SentLast24h
	}
	assert.Equal(t, int32(2), usage[1])
	assert.Equal(t, int32(1), usage[2])
}

// compatibleInput is an SES Integration with its own endpoint: an SES-compatible service
// (a self-hosted gateway) that has no quota call, so the user gives its Provider limit.
func compatibleInput() siteapi.SiteCreateIntegrationConfigInput {
	return siteapi.SiteCreateIntegrationConfigInput{
		OneOf: siteapi.NewSiteCreateSesConfigInputSiteCreateIntegrationConfigInputSum(siteapi.SiteCreateSesConfigInput{
			Kind: siteapi.SiteCreateSesConfigInputKindSes, Region: "ru-central1", AccessKeyId: "AKIA1234",
			SecretAccessKey: "secret", From: "noreply@acme.test",
			Endpoint: "https://email.example.com",
		}),
	}
}

// saveCompatibleInput is compatibleInput as a save of the credentials writes it.
func saveCompatibleInput() siteapi.SiteIntegrationConfigInput {
	return siteapi.SiteIntegrationConfigInput{
		OneOf: siteapi.NewSiteSesConfigInputSiteIntegrationConfigInputSum(siteapi.SiteSesConfigInput{
			Kind: siteapi.SiteSesConfigInputKindSes, Region: "ru-central1", AccessKeyId: "AKIA1234",
			SecretAccessKey: "secret", From: "noreply@acme.test",
			Endpoint: "https://email.example.com",
		}),
	}
}

// refusedFields is the fields a 400 names.
func refusedFields(t *testing.T, err error) []string {
	t.Helper()
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	return slices.Sorted(maps.Keys(testhelper.FieldDetails(problem.Errors)))
}

// An SES-compatible service needs both Provider limit values (ADR 0067): a create without
// either is refused and names the missing one.
func TestSiteIntegrationsSesCompatibleRequiresTheProviderLimit(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceId: fixtures.AcmeID}

	for name, tc := range map[string]struct {
		in      siteapi.SiteCreateIntegrationInput
		missing []string
	}{
		"neither": {siteapi.SiteCreateIntegrationInput{}, []string{"/maxPerDay", "/maxPerSecond"}},
		"no daily": {siteapi.SiteCreateIntegrationInput{
			MaxPerSecond: siteapi.NewOptNilMaxPerSecond(1),
		}, []string{"/maxPerDay"}},
		"null per second": {siteapi.SiteCreateIntegrationInput{
			MaxPerSecond: siteapi.OptNilMaxPerSecond{Set: true, Null: true},
			MaxPerDay:    siteapi.NewOptNilMaxPerDay(200),
		}, []string{"/maxPerSecond"}},
	} {
		t.Run(name, func(t *testing.T) {
			in := tc.in
			in.Name, in.Config = siteapi.NewOptName("Custom SES"), compatibleInput()
			_, err := c.SiteIntegrationsCreate(ctx, &in, params)
			fields := refusedFields(t, err)
			assert.Equal(t, tc.missing, fields)
		})
	}

	_, err := c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("Custom SES"), Config: compatibleInput(),
		MaxPerSecond: siteapi.NewOptNilMaxPerSecond(1),
		MaxPerDay:    siteapi.NewOptNilMaxPerDay(200),
	}, params)
	require.NoError(t, err, "both values: saved")
}

// An edit is judged by what it leaves: credentials that give an Integration an endpoint need
// both values stored, and an SES-compatible one cannot lose either. Other edits pass.
func TestSiteIntegrationsSesCompatibleKeepsTheProviderLimit(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	// The fixture's AWS SES Integration has no endpoint and no limit.
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: fixtures.IntegrationAcmeSesID}

	_, err := saveCredentials(t, c, fixtures.IntegrationAcmeSesID, new(saveCompatibleInput()))
	bothMissing := refusedFields(t, err)
	assert.Equal(t, []string{"/maxPerDay", "/maxPerSecond"}, bothMissing)

	_, err = c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{
		MaxPerSecond: siteapi.NewOptNilMaxPerSecond(1),
		MaxPerDay:    siteapi.NewOptNilMaxPerDay(200),
	}, params)
	require.NoError(t, err)
	_, err = saveCredentials(t, c, fixtures.IntegrationAcmeSesID, new(saveCompatibleInput()))
	require.NoError(t, err, "the stored values let the endpoint in")

	_, err = c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{
		MaxPerDay: siteapi.OptNilMaxPerDay{Set: true, Null: true},
	}, params)
	dayMissing := refusedFields(t, err)
	assert.Equal(t, []string{"/maxPerDay"}, dayMissing)

	_, err = c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{
		Name: siteapi.NewOptName("Custom SES (prod)"),
	}, params)
	require.NoError(t, err, "the stored values still apply")
}

// The create form sends no Preset and no params for an SES-compatible service: it is saved with
// no Preset, to be chosen when the Integration is edited (ADR 0232).
func TestSiteIntegrationsSesCompatibleSavesWithoutAPreset(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("Custom SES"), Config: compatibleInput(),
		MaxPerSecond: siteapi.NewOptNilMaxPerSecond(1),
		MaxPerDay:    siteapi.NewOptNilMaxPerDay(200),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)
	assert.Empty(t, created.Preset.Or(""))
}

// Params without a Preset are refused for an SES Integration as for any provider.
func TestSiteIntegrationsSesRefusesParamsWithoutAPreset(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Name:   siteapi.NewOptName("SES"),
		Config: sesInput("eu-west-1", "AKIA1234", "secret"),
		Params: siteapi.NewOptJsonObject(siteapi.JsonObject{
			"topic_arn": jx.Raw(`"arn:aws:sns:eu-west-1:123456789012:acme-ses-events"`),
		}),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: fixtures.AcmeID})
	fields := refusedFields(t, err)
	assert.Contains(t, fields, "/params")
}
