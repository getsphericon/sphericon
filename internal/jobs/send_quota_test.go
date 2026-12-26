package jobs_test

import (
	"errors"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

func TestRefreshSendQuotasWorkerFansOutOneJobPerSESConnection(t *testing.T) {
	e := newRiverEnv(t)
	ses, err := e.Unscoped.Connection.Query().Where(connection.ProviderID(providers.ID("ses")), connection.HasIntegrationsWith(integration.DiscardedAtIsNil())).IDs(t.Context())
	require.NoError(t, err)
	require.NotEmpty(t, ses)

	require.NoError(t, jobs.NewPeriodicWorker[jobs.RefreshSendQuotasArgs](jobs.Deps{Unscoped: e.Unscoped, Connections: testhelper.Module[*connections.Module](e.TestEnv)}).Work(e.workCtx(), job(jobs.RefreshSendQuotasArgs{})))

	refreshes := queuedArgs[integrations.RefreshQuotaArgs](t, e.TestEnv, "connection_quota_refresh")
	refreshed := lo.Map(refreshes, func(args integrations.RefreshQuotaArgs, _ int) int64 { return args.ConnectionID })
	assert.ElementsMatch(t, ses, refreshed, "SMTP Connections report no quota and are not queued")
	kinds := e.queued(t)
	for _, k := range kinds {
		assert.Equal(t, "connection_quota_refresh", k)
	}
}

func TestRefreshConnectionQuotaFollowsAccountGrowthAndRecovers(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	fake := env.SES
	fake.SetQuotaErr(errors.New("AccessDenied: ses:GetSendQuota"))
	worker := jobs.NewRefreshConnectionQuotaWorker(env.Unscoped, testhelper.Module[*integrations.EmailProvider](env), testhelper.Module[*integrations.Module](env))
	account := *env.Unscoped.Integration.GetX(ctx, fixtures.IntegrationAcmeSesID).ConnectionID
	run := func() {
		require.NoError(t, worker.Work(ctx, job(integrations.RefreshQuotaArgs{WorkspaceID: fixtures.AcmeID, ConnectionID: account})))
	}
	row := func() *ent.Integration {
		row, err := s.Integration().QueryWithDiscarded().Where(integration.ID(fixtures.IntegrationAcmeSesID)).
			WithProviderState().WithConnection(func(q *ent.ConnectionQuery) { q.WithProviderState() }).Only(ctx)
		require.NoError(t, err)
		return row
	}
	effective := func() providerlimit.Effective { return providerlimit.EffectiveOf(row()) }

	// The lookup fails: unlimited with a warning, and the job still succeeds.
	run()
	assert.True(t, providerlimit.StandingOfSender(row()).QuotaUnavailable)
	assert.True(t, effective().Unlimited())

	// A sandbox account, then the account matures: each hourly run follows it.
	fake.SetQuota(messaging.Quota{PerSecond: new(1), PerDay: new(200)})
	run()
	eff := effective()
	assert.False(t, providerlimit.StandingOfSender(row()).QuotaUnavailable, "a later success clears the warning")
	assert.Equal(t, providerlimit.Value{Limit: new(1), Source: providerlimit.SourceProvider}, eff.PerSecond)

	fake.SetQuota(messaging.Quota{PerSecond: new(14), PerDay: new(50000)})
	run()
	assert.Equal(t, providerlimit.Value{Limit: new(14), Source: providerlimit.SourceProvider}, effective().PerSecond)
	assert.Equal(t, providerlimit.Value{Limit: new(50000), Source: providerlimit.SourceProvider}, effective().PerDay)
}

func TestRefreshConnectionQuotaOfADeletedIntegrationIsNothingToDo(t *testing.T) {
	env := testhelper.Setup(t)
	worker := jobs.NewRefreshConnectionQuotaWorker(env.Unscoped, testhelper.Module[*integrations.EmailProvider](env), testhelper.Module[*integrations.Module](env))
	require.NoError(t, worker.Work(t.Context(), job(integrations.RefreshQuotaArgs{WorkspaceID: fixtures.AcmeID, ConnectionID: 424242})))
}

// A refresh queued before the Integration was deleted checks again when it runs and stores nothing.
func TestRefreshConnectionQuotaOfAnIntegrationDeletedAfterItWasQueuedChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	fake := env.SES
	fake.SetQuota(messaging.Quota{PerSecond: new(14), PerDay: new(50000)})
	worker := jobs.NewRefreshConnectionQuotaWorker(env.Unscoped, testhelper.Module[*integrations.EmailProvider](env), testhelper.Module[*integrations.Module](env))

	err := worker.Work(ctx, job(integrations.RefreshQuotaArgs{WorkspaceID: fixtures.AcmeID, ConnectionID: *env.Unscoped.Integration.GetX(ctx, fixtures.IntegrationGoneSesID).ConnectionID}))

	require.NoError(t, err)
	state, err := env.Unscoped.ConnectionProviderState.Query().Where(connectionproviderstate.ConnectionID(*env.Unscoped.Integration.GetX(ctx, fixtures.IntegrationGoneSesID).ConnectionID)).Only(ctx)
	require.NoError(t, err)
	assert.Nil(t, state.ProviderQuotaCheckedAt)
	assert.Nil(t, state.ProviderMaxPerSecond)
}

// An hourly refresh queues every account at once: those over their Provider's share wait, and are
// not recorded as accounts whose quota cannot be read.
func TestRefreshConnectionQuotaOverTheShareWaits(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.SES.SetQuota(messaging.Quota{PerSecond: new(14), PerDay: new(50000)})
	account := *env.Unscoped.Integration.GetX(ctx, fixtures.IntegrationAcmeSesID).ConnectionID
	row := func() *ent.Integration {
		row, err := env.DB.Scoped(fixtures.AcmeID).Integration().Query().Where(integration.ID(fixtures.IntegrationAcmeSesID)).
			WithProviderState().WithConnection(func(q *ent.ConnectionQuery) { q.WithProviderState() }).Only(ctx)
		require.NoError(t, err)
		return row
	}
	free := env.OccupyProvider(t, "ses", integrations.RefreshQuotaArgs{})
	env.EnqueueJob(t, integrations.RefreshQuotaArgs{WorkspaceID: fixtures.AcmeID, ConnectionID: account})

	env.PerformEnqueuedJobs(t, integrations.RefreshQuotaArgs{})
	waiting := providerlimit.StandingOfSender(row())
	assert.False(t, waiting.QuotaUnavailable)

	free()
	env.RunScheduledJobs(t, integrations.RefreshQuotaArgs{})
	env.PerformEnqueuedJobs(t, integrations.RefreshQuotaArgs{})
	quota := providerlimit.EffectiveOf(row())
	assert.Equal(t, providerlimit.Value{Limit: new(14), Source: providerlimit.SourceProvider}, quota.PerSecond)
}
