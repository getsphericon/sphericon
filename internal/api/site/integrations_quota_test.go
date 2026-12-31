package site_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// reread reads the Connection an Integration sends through back once the quota reads the saves
// queued have run: discovery runs as a job after the save, so the save's own response does not
// carry its result. What the provider says of the account, and the Provider limit it feeds, are the
// Connection's, never the Integration's (ADR 0327).
func reread(t *testing.T, env *testhelper.TestEnv, c *siteapi.Client, id siteapi.EntityID) (*siteapi.SiteIntegrationResource, *siteapi.ConnectionDetails) {
	t.Helper()
	env.PerformEnqueuedJobs(t, integrations.RefreshQuotaArgs{})
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	got, err := c.SiteIntegrationsGet(t.Context(), siteapi.SiteIntegrationsGetParams{WorkspaceID: workspace, IntegrationID: id})
	require.NoError(t, err)
	config, ok := got.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	account, err := c.SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceID: workspace, ConnectionID: config.ConnectionID.Or("")})
	require.NoError(t, err)
	return got, account
}

// setLimit sets the Provider limit of a Connection.
func setLimit(t *testing.T, c *siteapi.Client, account *siteapi.ConnectionDetails, in *siteapi.SiteUpdateConnectionInput) {
	t.Helper()
	in.Name = account.Name
	// test writes: the limit a Member sets through the API is what the callers read back as the effective ceiling.
	_, err := c.SiteConnectionsUpdate(t.Context(), in, siteapi.SiteConnectionsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ConnectionID: account.ID})
	require.NoError(t, err)
}

// Saving an SES Integration schedules a read of the account's send quota: the provider
// values feed the effective ceiling (the lowest of manual and provider, manual on a tie)
// from the next read on.
func TestSiteIntegrationsSaveDiscoversTheSESQuota(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	env.SES.SetQuota(messaging.Quota{PerSecond: new(14), PerDay: new(50000)})

	created, err := c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("SES"), Config: sesInput(t, c, ""),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	_, account := reread(t, env, c, created.ID)
	setLimit(t, c, account, &siteapi.SiteUpdateConnectionInput{MaxPerDay: siteapi.NewOptNilMaxPerDay(1000)})
	_, account = reread(t, env, c, created.ID)
	status := account.ProviderLimit

	assert.Equal(t, int32(14), status.PerSecond.Limit.Or(0))
	assert.Equal(t, siteapi.ProviderLimitSourceProvider, status.PerSecond.Source.Or(""))
	assert.Equal(t, int32(1000), status.PerDay.Limit.Or(0), "a manual value below the provider's wins")
	assert.Equal(t, siteapi.ProviderLimitSourceManual, status.PerDay.Source.Or(""))
	assert.Empty(t, status.Warnings)
}

// A failed lookup never blocks the save or sending: the manual value (or none) applies
// and a warning is reported until a later save, or the hourly job, succeeds. A failure
// after a success keeps the last known provider values.
func TestSiteIntegrationsFailedQuotaLookupWarnsAndLaterSuccessClearsIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	env.SES.SetQuotaErr(errors.New("AccessDenied: ses:GetSendQuota"))

	config := sesInput(t, c, "")
	created, err := c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("SES"), Config: config,
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	res := created
	_, account := reread(t, env, c, res.ID)
	status, standing := account.ProviderLimit, account.Standing
	assert.Equal(t, []siteapi.ProviderLimitWarning{siteapi.ProviderLimitWarningUnlimited}, status.Warnings)
	assert.Equal(t, []siteapi.ConnectionStandingWarning{siteapi.ConnectionStandingWarningProviderQuotaUnavailable}, standing.Warnings,
		"the failed read warns on the Connection")
	assert.Equal(t, siteapi.ConnectionStatusWorking, account.Status, "sending goes on without the quota")
	assert.True(t, status.PerSecond.Limit.Null)

	// A manual value takes over as the only ceiling, and the warning stays.
	setLimit(t, c, account, &siteapi.SiteUpdateConnectionInput{MaxPerSecond: siteapi.NewOptNilMaxPerSecond(5)})
	_, account = reread(t, env, c, res.ID)
	status, standing = account.ProviderLimit, account.Standing
	assert.Equal(t, int32(5), status.PerSecond.Limit.Or(0))
	assert.Empty(t, status.Warnings, "one ceiling is enough to stop the unlimited warning")
	assert.Equal(t, []siteapi.ConnectionStandingWarning{siteapi.ConnectionStandingWarningProviderQuotaUnavailable}, standing.Warnings, "the quota warning stays")

	// The permission is granted and the Integration is saved again: the warning clears.
	env.SES.SetQuota(messaging.Quota{PerSecond: new(14), PerDay: new(50000)})
	_, err = saveCredentials(t, c, res.ID, new(saveEmailInput(config)))
	require.NoError(t, err)
	_, account = reread(t, env, c, res.ID)
	status, standing = account.ProviderLimit, account.Standing
	assert.Empty(t, status.Warnings)
	assert.Empty(t, standing.Warnings)
	assert.Equal(t, int32(5), status.PerSecond.Limit.Or(0), "manual 5 is below the provider's 14")
	assert.Equal(t, int32(50000), status.PerDay.Limit.Or(0))
	assert.Equal(t, siteapi.ProviderLimitSourceProvider, status.PerDay.Source.Or(""))

	// A later failed lookup keeps the last known provider values and only warns.
	env.SES.SetQuotaErr(errors.New("timeout"))
	_, err = saveCredentials(t, c, res.ID, new(saveEmailInput(config)))
	require.NoError(t, err)
	_, account = reread(t, env, c, res.ID)
	assert.Equal(t, int32(50000), account.ProviderLimit.PerDay.Limit.Or(0), "a blip must not lift a ceiling that was known")
	assert.Equal(t, []siteapi.ConnectionStandingWarning{siteapi.ConnectionStandingWarningProviderQuotaUnavailable}, account.Standing.Warnings)
}

// The read also brings the account's standing (ADR 0067, ADR 0327): a stopped account, probation and
// the sandbox are reported on the Connection, which holds the Integrations through it; the
// Integration says only that its Connection holds it.
func TestSiteConnectionReportsTheProviderAccountStanding(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	env.SES.SetQuota(messaging.Quota{PerSecond: new(1), PerDay: new(200), Enforcement: providers.EnforcementShutdown, Sandbox: true})

	created, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("SES"), Config: sesInput(t, c, ""),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	row, account := reread(t, env, c, created.ID)
	standing := account.Standing

	assert.Equal(t, []siteapi.ConnectionStandingWarning{
		siteapi.ConnectionStandingWarningProviderStopped, siteapi.ConnectionStandingWarningProviderSandbox,
	}, standing.Warnings)
	assert.Equal(t, siteapi.NewNilProviderEnforcement(siteapi.ProviderEnforcementShutdown), standing.Enforcement)
	assert.Equal(t, siteapi.ConnectionStatusProviderStopped, account.Status)
	assert.True(t, standing.Sandbox)
	assert.Equal(t, siteapi.NewNilInt32(200), standing.ReportedMaxPerDay)
	assert.Equal(t, siteapi.NewNilInt32(1), standing.ReportedMaxPerSecond)
	assert.False(t, standing.QuotaCheckedAt.Null, "the moment the quota was read")
	assert.Equal(t, siteapi.NewNilHoldReason(siteapi.HoldReasonProviderStopped), standing.Hold)
	assert.Equal(t, siteapi.NewNilHoldReason(siteapi.HoldReasonProviderStopped), row.ConnectionHold,
		"the Integration says its Connection holds it, and carries no reading of its own")
	assert.Equal(t, siteapi.NewNilInt32(1), account.ProviderLimit.PerSecond.Limit, "the Connection's limit is the reported one")
}

// SMTP has no provider quota, so saving it asks nothing and never warns about one.
func TestSiteIntegrationsSMTPSaveDoesNotLookUpAQuota(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	env.SES.SetQuotaErr(errors.New("must not be asked"))

	created, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("SMTP"), Config: smtpInput(t, c, "smtp.example.com", "pw"),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	_, account := reread(t, env, c, created.ID)
	assert.Equal(t, []siteapi.ProviderLimitWarning{siteapi.ProviderLimitWarningUnlimited}, account.ProviderLimit.Warnings)
	assert.Empty(t, account.Standing.Warnings, "no quota was asked, so none could not be read")
}
