package events_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// webhookJob is the webhooks consumer's job for a hard bounce of email, as Publish inserts it.
func webhookJob(t *testing.T, workspaceID, contactID int64, email, id string) jobs.WebhookEventArgs {
	t.Helper()
	bounce := &sendingevents.MessageDelivery{
		Action: systemevent.EmailBounced, WorkspaceID: workspaceID, ContactID: contactID, Email: email,
		BounceKind: systemevent.BounceKindHard, DedupID: id,
	}
	return jobs.WebhookEventArgs{
		ID: id, Name: systemevent.EmailBounced, Version: 1, WorkspaceID: workspaceID,
		Data: dataFor(t, bounce),
	}
}

// workspacesOfJobs is the Workspace each queued job of kind names, oldest first; 0 for a job that
// names none.
func workspacesOfJobs(t *testing.T, env *testhelper.TestEnv, kind string) []int64 {
	t.Helper()
	return lo.Map(env.JobsOf(t, kind), func(args map[string]any, _ int) int64 {
		id, _ := args[jobkind.WorkspaceArg].(float64)
		return int64(id)
	})
}

// The purge of a Workspace's jobs removes every job that names it, whatever its kind, queue or
// state (waiting, scheduled, discarded), and leaves a running one to finish, every job of another
// Workspace and the jobs of the Instance.
func TestPurgeWorkspaceJobsRemovesEveryJobOfTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	later := time.Now().Add(7 * 24 * time.Hour)
	for _, ws := range []int64{fixtures.InitechID, fixtures.AcmeID} {
		env.EnqueueJob(t, webhookJob(t, ws, 0, "bounced@example.com", "bounce"))
		env.EnqueueDiscardedJob(t, webhookendpoints.DeliverArgs{WorkspaceID: ws, EndpointID: 1, DeliveryID: "d"})
		env.EnqueueScheduledJob(t, broadcasts.SendArgs{WorkspaceID: ws, BroadcastID: 1}, later)
	}
	env.EnqueueRunningJob(t, automations.RunStepArgs{WorkspaceID: fixtures.InitechID, RunID: 1})
	env.EnqueueJob(t, jobs.PruneReceiptsArgs{})

	require.NoError(t, env.Bus.WithinWorkspacePurgeTx(ctx, func(tx *ent.Client) error {
		return env.Bus.PurgeWorkspaceJobsIn(ctx, tx, fixtures.InitechID)
	}))

	webhooks := workspacesOfJobs(t, env, jobs.WebhookEventArgs{}.Kind())
	deliveries := workspacesOfJobs(t, env, webhookendpoints.DeliverArgs{}.Kind())
	sends := workspacesOfJobs(t, env, broadcasts.SendArgs{}.Kind())
	steps := workspacesOfJobs(t, env, automations.RunStepArgs{}.Kind())
	prunes := env.JobsOf(t, jobs.PruneReceiptsArgs{}.Kind())
	assert.Equal(t, []int64{fixtures.AcmeID}, webhooks, "a waiting event job goes")
	assert.Equal(t, []int64{fixtures.AcmeID}, deliveries, "a discarded delivery goes")
	assert.Equal(t, []int64{fixtures.AcmeID}, sends, "a scheduled send goes")
	assert.Equal(t, []int64{fixtures.InitechID}, steps, "a running job is left to finish")
	assert.Equal(t, []map[string]any{{}}, prunes, "a job of the Instance stays")
}

// A delivery the webhooks consumer queues names its Workspace, so the purge finds the body a
// Webhook endpoint of the Workspace would have received.
func TestPurgeWorkspaceJobsRemovesTheDeliveriesTheWebhooksConsumerQueued(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	require.NoError(t, env.Bus.Publish(ctx, &contactevents.ContactCreated{WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactErasableID}))
	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})
	queued := workspacesOfJobs(t, env, webhookendpoints.DeliverArgs{}.Kind())
	require.Equal(t, []int64{fixtures.InitechID}, queued, "the delivery names its Workspace")

	require.NoError(t, env.Bus.WithinWorkspacePurgeTx(ctx, func(tx *ent.Client) error {
		return env.Bus.PurgeWorkspaceJobsIn(ctx, tx, fixtures.InitechID)
	}))

	deliveries := env.JobsOf(t, webhookendpoints.DeliverArgs{}.Kind())
	assert.Empty(t, deliveries)
}

// Only the erase of a Workspace purges its jobs: a transaction a producer opens is refused, and the
// jobs stay.
func TestPurgeWorkspaceJobsInRefusesAnyOtherTransactionOfTheBus(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.EnqueueJob(t, webhookendpoints.DeliverArgs{WorkspaceID: fixtures.InitechID, EndpointID: 1, DeliveryID: "d"})

	require.NoError(t, env.Bus.WithinTx(ctx, func(tx *ent.Client) error {
		assert.ErrorIs(t, env.Bus.PurgeWorkspaceJobsIn(ctx, tx, fixtures.InitechID), events.ErrNotInPurgeTx)
		return nil
	}))

	deliveries := workspacesOfJobs(t, env, webhookendpoints.DeliverArgs{}.Kind())
	assert.Equal(t, []int64{fixtures.InitechID}, deliveries)
}
