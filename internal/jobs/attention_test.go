package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/holdreason"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestAttentionTickQueuesOnlySubscribingWorkspaces(t *testing.T) {
	env := testhelper.Setup(t)
	env.EnqueueJob(t, jobs.AttentionTickArgs{})
	env.PerformEnqueuedJobs(t, jobs.AttentionTickArgs{})
	queued := env.JobsOf(t, jobs.ObserveAttentionArgs{}.Kind())
	ids := make([]any, 0, len(queued))
	for _, j := range queued {
		ids = append(ids, j["workspaceId"])
	}
	require.ElementsMatch(t, []any{float64(fixtures.AcmeID), float64(fixtures.GlobexID)}, ids)
}

func TestAttentionObservationRecordsSilentlyThenPublishesTransitions(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	mod := testhelper.Module[*webhookendpoints.Module](env)
	selectTypes := func(names []string) {
		_, err := mod.Update(ctx, s, fixtures.WebhookCodebasicsID, webhookendpoints.UpdateInput{Revision: testhelper.WebhookRevisionIn(ctx, t, s, fixtures.WebhookCodebasicsID), EventTypes: patch.Set(names)})
		require.NoError(t, err)
	}
	selectTypes(nil)
	selectTypes([]string{"needs_attention.opened", "needs_attention.resolved"})
	transitions := func() []*events.AttentionChange {
		return testhelper.Queued[*events.AttentionChange](t, env, events.NameAttentionOpened, events.NameAttentionResolved)
	}
	observe := func() {
		env.EnqueueJob(t, jobs.ObserveAttentionArgs{WorkspaceID: fixtures.AcmeID})
		env.PerformEnqueuedJobs(t, jobs.ObserveAttentionArgs{})
	}
	observe()
	require.Empty(t, transitions(), "record existing items silently")
	env.DB.SendingDomain.UpdateOneID(fixtures.SendingDomainLostID).ClearVerificationLostAt().ExecX(ctx)
	observe()
	resolved := transitions()
	require.Len(t, resolved, 1)
	require.Equal(t, "sendingDomainVerificationLost", resolved[0].Kind)
	require.NotNil(t, resolved[0].ResolvedAt)
	env.DB.SendingDomain.UpdateOneID(fixtures.SendingDomainLostID).SetVerificationLostAt(time.Now()).ExecX(ctx)
	observe()
	observe()
	published := transitions()
	require.Len(t, published, 2)
	require.Equal(t, "sendingDomainVerificationLost", published[1].Kind)
	require.Nil(t, published[1].ResolvedAt)
}

func TestAttentionPublishesSourceHoldsAndIgnoresAnAgedOutFailedBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()
	observe := func() {
		env.EnqueueJob(t, jobs.ObserveAttentionArgs{WorkspaceID: fixtures.AcmeID})
		env.PerformEnqueuedJobs(t, jobs.ObserveAttentionArgs{})
	}
	observe()
	prior := len(testhelper.Queued[*events.AttentionChange](t, env, events.NameAttentionOpened, events.NameAttentionResolved))
	require.NoError(t, s.Broadcast().UpdateOneID(fixtures.BroadcastSendingID).SetHoldReason(holdreason.NoIntegration).Exec(ctx))
	require.NoError(t, s.Integration().UpdateOneID(fixtures.IntegrationAcmeMailgunID).SetDiscardedAt(time.Now()).Exec(ctx))
	require.NoError(t, s.Broadcast().UpdateOneID(fixtures.BroadcastFailedID).SetFailedAt(time.Now().AddDate(0, 0, -8)).Exec(ctx))
	observe()
	changes := func() []*events.AttentionChange {
		return testhelper.Queued[*events.AttentionChange](t, env, events.NameAttentionOpened, events.NameAttentionResolved)[prior:]
	}
	wanted := map[string]string{testhelper.ID(fixtures.BroadcastSendingID): "broadcastHeld", testhelper.ID(fixtures.AutomationJobsEmailsThenTagID): "automationCannotSend"}
	started := map[string]time.Time{}
	for _, c := range changes() {
		require.Equal(t, wanted[c.ObjectID], c.Kind)
		require.Nil(t, c.ResolvedAt)
		started[c.ObjectID] = c.StartedAt
	}
	require.Len(t, started, 2)
	prior += len(changes())
	require.NoError(t, s.Broadcast().UpdateOneID(fixtures.BroadcastSendingID).ClearHoldReason().Exec(ctx))
	require.NoError(t, s.Integration().UpdateOneID(fixtures.IntegrationAcmeMailgunID).ClearDiscardedAt().Exec(ctx))
	observe()
	require.Len(t, changes(), 2)
	for _, c := range changes() {
		require.Equal(t, wanted[c.ObjectID], c.Kind)
		require.NotNil(t, c.ResolvedAt)
		require.True(t, c.StartedAt.Equal(started[c.ObjectID]))
	}
}
