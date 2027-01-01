package site_test

import (
	"errors"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// quotaRead is what the last read of the account's quota left on the Connection.
func quotaRead(t *testing.T, env *testhelper.TestEnv, connectionID int64) *ent.ConnectionProviderState {
	t.Helper()
	state, err := env.Unscoped.ConnectionProviderState.Query().Where(connectionproviderstate.ConnectionID(connectionID)).Only(t.Context())
	require.NoError(t, err)
	return state
}

// Saving an SES Integration, new or not, schedules a read of the account's send quota. What the read
// gives the effective limit is TestSiteConnectionsGetReportsTheEffectiveLimit.
func TestSiteIntegrationsCreateDiscoversTheSESQuota(t *testing.T) {
	env := testhelper.Setup(t)
	env.SES.SetQuota(messaging.Quota{PerSecond: new(14), PerDay: new(50000)})
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := fakeIntegrationForm(gofakeit.New(1), "ses", fixtures.ConnectionCourierSesID)

	_, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, integrations.RefreshQuotaArgs{})
	quota := quotaRead(t, env, fixtures.ConnectionCourierSesID)
	assert.Equal(t, new(14), quota.ProviderMaxPerSecond)
	assert.Equal(t, new(50000), quota.ProviderMaxPerDay)
}

// The permission to read the quota is granted and the Integration saved again: the failure is over.
func TestSiteIntegrationsSaveCredentialsReadsTheQuotaAgain(t *testing.T) {
	env := testhelper.Setup(t)
	env.SES.SetQuota(messaging.Quota{PerSecond: new(14), PerDay: new(60000)})
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierSesBlipID)}
	form := fakeIntegrationConfigForm(gofakeit.New(1), "ses", fixtures.ConnectionCourierSesBlipID)

	_, err := cora.SiteIntegrationsSaveCredentials(t.Context(), form, params)

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, integrations.RefreshQuotaArgs{})
	quota := quotaRead(t, env, fixtures.ConnectionCourierSesBlipID)
	assert.Equal(t, new(60000), quota.ProviderMaxPerDay)
	assert.Nil(t, quota.ProviderQuotaFailedAt)
}

// A failed lookup never blocks the save: the sender is created, and the failure is kept for the
// Connection to warn of (TestSiteConnectionsGetWarnsOfAQuotaItCouldNotRead).
func TestSiteIntegrationsCreateIsNotBlockedByAFailedQuotaLookup(t *testing.T) {
	env := testhelper.Setup(t)
	env.SES.SetQuotaErr(errors.New("AccessDenied: ses:GetSendQuota"))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := fakeIntegrationForm(gofakeit.New(1), "ses", fixtures.ConnectionCourierSesID)

	_, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, integrations.RefreshQuotaArgs{})
	quota := quotaRead(t, env, fixtures.ConnectionCourierSesID)
	assert.NotNil(t, quota.ProviderQuotaFailedAt)
	assert.Nil(t, quota.ProviderMaxPerSecond)
}

// SMTP has no provider quota, so saving it asks nothing and never warns about one.
func TestSiteIntegrationsSMTPSaveDoesNotLookUpAQuota(t *testing.T) {
	env := testhelper.Setup(t)
	env.SES.SetQuotaErr(errors.New("must not be asked"))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := fakeIntegrationForm(gofakeit.New(1), "smtp", fixtures.ConnectionCourierSmtpID)

	_, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, integrations.RefreshQuotaArgs{})
	quota := quotaRead(t, env, fixtures.ConnectionCourierSmtpID)
	assert.Nil(t, quota.ProviderQuotaFailedAt)
	assert.Nil(t, quota.ProviderQuotaCheckedAt)
}

// A quota that could not be read warns on the Connection, which goes on sending: the manual value or
// none applies, and a failure after a success keeps the last known provider values.
func TestSiteConnectionsGetWarnsOfAQuotaItCouldNotRead(t *testing.T) {
	none := siteapi.ProviderLimitValue{Limit: siteapi.NilInt32{Null: true}, Source: siteapi.NilProviderLimitSource{Null: true}}
	for name, tc := range map[string]struct {
		connectionID int64
		limit        siteapi.ProviderLimitStatus
	}{
		"never read": {fixtures.ConnectionCourierSesUnreadID, siteapi.ProviderLimitStatus{
			PerSecond: none, PerDay: none, Warnings: []siteapi.ProviderLimitWarning{siteapi.ProviderLimitWarningUnlimited},
		}},
		"read before, with a manual value": {fixtures.ConnectionCourierSesBlipID, siteapi.ProviderLimitStatus{
			PerSecond: siteapi.ProviderLimitValue{Limit: siteapi.NewNilInt32(5), Source: siteapi.NewNilProviderLimitSource(siteapi.ProviderLimitSourceManual)},
			PerDay:    siteapi.ProviderLimitValue{Limit: siteapi.NewNilInt32(50000), Source: siteapi.NewNilProviderLimitSource(siteapi.ProviderLimitSourceProvider)},
			Warnings:  []siteapi.ProviderLimitWarning{},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.CourierID), ConnectionID: eid(tc.connectionID)}

			account, err := cora.SiteConnectionsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionStatusWorking, account.Status)
			assert.Equal(t, []siteapi.ConnectionStandingWarning{siteapi.ConnectionStandingWarningProviderQuotaUnavailable}, account.Standing.Warnings)
			assert.Equal(t, tc.limit, account.ProviderLimit)
		})
	}
}

// The read also brings the account's standing (ADR 0067, ADR 0327): a stopped account, probation and
// the sandbox are reported on the Connection, which holds the Integrations through it.
func TestSiteConnectionReportsTheProviderAccountStanding(t *testing.T) {
	env := testhelper.Setup(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.CourierID), ConnectionID: eid(fixtures.ConnectionCourierSesStoppedID)}

	account, err := cora.SiteConnectionsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.ConnectionStatusProviderStopped, account.Status)
	assert.Equal(t, siteapi.NewNilInt32(1), account.ProviderLimit.PerSecond.Limit, "the Connection's limit is the reported one")
	standing := account.Standing
	assert.Equal(t, []siteapi.ConnectionStandingWarning{
		siteapi.ConnectionStandingWarningProviderStopped, siteapi.ConnectionStandingWarningProviderSandbox,
	}, standing.Warnings)
	assert.Equal(t, siteapi.NewNilProviderEnforcement(siteapi.ProviderEnforcementShutdown), standing.Enforcement)
	assert.True(t, standing.Sandbox)
	assert.Equal(t, siteapi.NewNilInt32(200), standing.ReportedMaxPerDay)
	assert.Equal(t, siteapi.NewNilInt32(1), standing.ReportedMaxPerSecond)
	assert.False(t, standing.QuotaCheckedAt.Null, "the moment the quota was read")
	assert.Equal(t, siteapi.NewNilHoldReason(siteapi.HoldReasonProviderStopped), standing.Hold)
}

// The Integration says only that its Connection holds it, and carries no reading of its own.
func TestSiteIntegrationSaysItsStoppedConnectionHoldsIt(t *testing.T) {
	env := testhelper.Setup(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsGetParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierSesStoppedID)}

	sender, err := cora.SiteIntegrationsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilHoldReason(siteapi.HoldReasonProviderStopped), sender.ConnectionHold)
	assert.True(t, sender.SenderHold.Null)
}
