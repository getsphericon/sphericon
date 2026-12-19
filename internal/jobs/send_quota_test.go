package jobs_test

import (
	"errors"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

func TestRefreshSendQuotasWorkerFansOutOneJobPerSESIntegration(t *testing.T) {
	e := newRiverEnv(t)
	ses, err := e.Unscoped.Integration.Query().Where(integration.ProviderEQ(providers.SES), integration.DiscardedAtIsNil()).IDs(t.Context())
	require.NoError(t, err)
	require.NotEmpty(t, ses)

	require.NoError(t, jobs.NewRefreshSendQuotasWorker(e.Unscoped, testhelper.Module[*integrations.Module](e.TestEnv)).Work(e.workCtx(), job(jobs.RefreshSendQuotasArgs{})))

	refreshes := queuedArgs[integrations.RefreshQuotaArgs](t, e.TestEnv, "integration_quota_refresh")
	refreshed := lo.Map(refreshes, func(args integrations.RefreshQuotaArgs, _ int) int64 { return args.IntegrationID })
	assert.ElementsMatch(t, ses, refreshed, "SMTP Integrations report no quota and are not queued")
	kinds := e.queued(t)
	for _, k := range kinds {
		assert.Equal(t, "integration_quota_refresh", k)
	}
}

func TestRefreshIntegrationQuotaFollowsAccountGrowthAndRecovers(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	fake := env.SES
	fake.SetQuotaErr(errors.New("AccessDenied: ses:GetSendQuota"))
	worker := jobs.NewRefreshIntegrationQuotaWorker(env.Unscoped, testhelper.Module[*integrations.Module](env))
	run := func() {
		require.NoError(t, worker.Work(ctx, job(integrations.RefreshQuotaArgs{Workspace: jobkind.Workspace{WorkspaceID: fixtures.AcmeID}, IntegrationID: fixtures.IntegrationAcmeSesID})))
	}
	effective := func() providerlimit.Effective {
		row, err := s.Integration().QueryWithDiscarded().Where(integration.ID(fixtures.IntegrationAcmeSesID)).WithProviderState().Only(ctx)
		require.NoError(t, err)
		return providerlimit.EffectiveOf(row)
	}

	// The lookup fails: unlimited with a warning, and the job still succeeds.
	run()
	assert.True(t, effective().ProviderQuotaUnavailable)
	assert.True(t, effective().Unlimited())

	// A sandbox account, then the account matures: each hourly run follows it.
	fake.SetQuota(messaging.Quota{PerSecond: new(1), PerDay: new(200)})
	run()
	eff := effective()
	assert.False(t, eff.ProviderQuotaUnavailable, "a later success clears the warning")
	assert.Equal(t, providerlimit.Value{Limit: new(1), Source: providerlimit.SourceProvider}, eff.PerSecond)

	fake.SetQuota(messaging.Quota{PerSecond: new(14), PerDay: new(50000)})
	run()
	assert.Equal(t, providerlimit.Value{Limit: new(14), Source: providerlimit.SourceProvider}, effective().PerSecond)
	assert.Equal(t, providerlimit.Value{Limit: new(50000), Source: providerlimit.SourceProvider}, effective().PerDay)
}

func TestRefreshIntegrationQuotaOfADeletedIntegrationIsNothingToDo(t *testing.T) {
	env := testhelper.Setup(t)
	worker := jobs.NewRefreshIntegrationQuotaWorker(env.Unscoped, testhelper.Module[*integrations.Module](env))
	require.NoError(t, worker.Work(t.Context(), job(integrations.RefreshQuotaArgs{Workspace: jobkind.Workspace{WorkspaceID: fixtures.AcmeID}, IntegrationID: 424242})))
}

// A refresh queued before the Integration was deleted checks again when it runs and stores nothing.
func TestRefreshIntegrationQuotaOfAnIntegrationDeletedAfterItWasQueuedChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	fake := env.SES
	fake.SetQuota(messaging.Quota{PerSecond: new(14), PerDay: new(50000)})
	worker := jobs.NewRefreshIntegrationQuotaWorker(env.Unscoped, testhelper.Module[*integrations.Module](env))

	err := worker.Work(ctx, job(integrations.RefreshQuotaArgs{Workspace: jobkind.Workspace{WorkspaceID: fixtures.AcmeID}, IntegrationID: fixtures.IntegrationGoneSesID}))

	require.NoError(t, err)
	row, err := env.Unscoped.Integration.Query().Where(integration.ID(fixtures.IntegrationGoneSesID)).WithProviderState().Only(ctx)
	require.NoError(t, err)
	assert.Nil(t, row.Edges.ProviderState.ProviderQuotaCheckedAt)
	assert.Nil(t, row.Edges.ProviderState.ProviderMaxPerSecond)
}
