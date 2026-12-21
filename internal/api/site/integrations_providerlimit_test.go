package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// connectionOf is the Connection the Integration of the Workspace sends through (ADR 0327).
func connectionOf(t *testing.T, env *testhelper.TestEnv, workspaceID, integrationID int64) siteapi.EntityID {
	t.Helper()
	row, err := env.DB.Scoped(workspaceID).Integration().Get(t.Context(), integrationID)
	require.NoError(t, err)
	require.NotNil(t, row.ConnectionID)
	return testhelper.EID[siteapi.EntityID](*row.ConnectionID)
}

func TestSiteConnectionsProviderLimitRoundTrips(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	id := connectionOf(t, env, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)

	// Unlimited by default: both limits read back as null.
	def, err := c.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceID: acme, ConnectionID: id})
	require.NoError(t, err)
	assert.True(t, def.MaxPerSecond.Null)
	assert.True(t, def.MaxPerDay.Null)

	upd := siteapi.SiteConnectionsUpdateParams{WorkspaceID: acme, ConnectionID: id}
	updated, err := c.SiteConnectionsUpdate(ctx, &siteapi.SiteUpdateConnectionInput{
		Name:         def.Name,
		MaxPerSecond: siteapi.NewOptNilMaxPerSecond(14),
		MaxPerDay:    siteapi.NewOptNilMaxPerDay(50000),
	}, upd)
	require.NoError(t, err)
	assert.Equal(t, int32(14), updated.MaxPerSecond.Or(0))
	assert.Equal(t, int32(50000), updated.MaxPerDay.Or(0))

	// Omitting a limit keeps it; null clears it.
	partial, err := c.SiteConnectionsUpdate(ctx, &siteapi.SiteUpdateConnectionInput{
		Name:      def.Name,
		MaxPerDay: siteapi.OptNilMaxPerDay{Set: true, Null: true},
	}, upd)
	require.NoError(t, err)
	assert.Equal(t, int32(14), partial.MaxPerSecond.Or(0), "omitted: unchanged")
	assert.True(t, partial.MaxPerDay.Null, "null: cleared")

	// An Integration through it carries no limit of its own, and the limit is the same for each.
	read, err := c.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceID: acme, ConnectionID: id})
	require.NoError(t, err)
	assert.Equal(t, int32(14), read.MaxPerSecond.Or(0))
}

// The contract bounds a limit to 1..10 000 per second and 1..100 000 000 per day:
// the server refuses anything outside it and changes nothing.
func TestSiteConnectionsProviderLimitIsBounded(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	id := connectionOf(t, env, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	upd := siteapi.SiteConnectionsUpdateParams{WorkspaceID: acme, ConnectionID: id}
	const name = siteapi.Name("Acme SMTP")

	for label, in := range map[string]*siteapi.SiteUpdateConnectionInput{
		"zero per second":   {Name: name, MaxPerSecond: siteapi.NewOptNilMaxPerSecond(0)},
		"negative per day":  {Name: name, MaxPerDay: siteapi.NewOptNilMaxPerDay(-5)},
		"too fast":          {Name: name, MaxPerSecond: siteapi.NewOptNilMaxPerSecond(10001)},
		"too many in a day": {Name: name, MaxPerDay: siteapi.NewOptNilMaxPerDay(100000001)},
	} {
		t.Run(label, func(t *testing.T) {
			_, err := c.SiteConnectionsUpdate(ctx, in, upd)
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		})
	}

	got, err := c.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceID: acme, ConnectionID: id})
	require.NoError(t, err)
	assert.True(t, got.MaxPerSecond.Null, "a rejected update changed nothing")

	_, err = c.SiteConnectionsUpdate(ctx, &siteapi.SiteUpdateConnectionInput{
		Name:         name,
		MaxPerSecond: siteapi.NewOptNilMaxPerSecond(10000),
		MaxPerDay:    siteapi.NewOptNilMaxPerDay(100000000),
	}, upd)
	require.NoError(t, err, "the bounds themselves are allowed")
}

func TestSiteConnectionsReportTheEffectiveLimit(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.QuotaOwnerQuinnEmail)
	ctx := t.Context()
	quota := testhelper.EID[siteapi.EntityID](fixtures.QuotaID)
	id := connectionOf(t, env, fixtures.QuotaID, fixtures.IntegrationQuotaDefaultID)
	params := siteapi.SiteConnectionsGetParams{WorkspaceID: quota, ConnectionID: id}

	// No limit: nothing effective, no source and an "unlimited" warning.
	got, err := c.SiteConnectionsGet(ctx, params)
	require.NoError(t, err)
	status := got.ProviderLimit
	assert.True(t, status.PerSecond.Limit.Null)
	assert.True(t, status.PerSecond.Source.Null)
	assert.True(t, status.PerDay.Limit.Null)
	assert.Equal(t, []siteapi.ProviderLimitWarning{siteapi.ProviderLimitWarningUnlimited}, status.Warnings)

	// A manual limit is the effective one, sourced "manual", and the warning goes.
	upd, err := c.SiteConnectionsUpdate(ctx, &siteapi.SiteUpdateConnectionInput{
		Name:         got.Name,
		MaxPerSecond: siteapi.NewOptNilMaxPerSecond(14),
	}, siteapi.SiteConnectionsUpdateParams{WorkspaceID: quota, ConnectionID: id})
	require.NoError(t, err)
	status = upd.ProviderLimit
	assert.Equal(t, int32(14), status.PerSecond.Limit.Or(0))
	assert.Equal(t, siteapi.ProviderLimitSourceManual, status.PerSecond.Source.Or(""))
	assert.True(t, status.PerDay.Limit.Null, "an unset window stays unlimited")
	assert.Empty(t, status.Warnings, "one ceiling is enough: nothing to warn about")

	// The list carries the same status.
	list, err := c.SiteConnectionsList(ctx, siteapi.SiteConnectionsListParams{WorkspaceID: quota})
	require.NoError(t, err)
	listed, found := lo.Find(list, func(row siteapi.ConnectionResource) bool { return row.ID == id })
	require.True(t, found)
	assert.Equal(t, status, listed.ProviderLimit)
}

// The create form sends no adapter for an SES sender: it is saved with none, to be
// chosen when the Integration is edited (ADR 0232).
func TestSiteIntegrationsSESSavesWithoutAnAdapter(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("Custom SES"), Config: sesInput(t, c, ""),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	assert.True(t, created.Inbound.Null)
}
