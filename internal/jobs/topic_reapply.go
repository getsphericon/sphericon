package jobs

import (
	"context"
	"database/sql"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/jobs/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// topicSweep is how often the subscriptions due to be applied again are looked for, and the time over
// which those found are spread.
const topicSweep = 5 * time.Minute

type SweepTopicSubscriptionsArgs struct{}

func (SweepTopicSubscriptionsArgs) Kind() string { return "connection_topic_subscriptions_sweep" }

// SweepTopicSubscriptionsWorker queues the re-apply of each subscription due
// (connections.Module.TopicSubscriptionsDue), spread evenly over the time until the next sweep.
type SweepTopicSubscriptionsWorker struct {
	river.WorkerDefaults[SweepTopicSubscriptionsArgs]

	unscoped    *scoped.Unscoped
	connections *connections.Module
	now         func() time.Time
}

func NewSweepTopicSubscriptionsWorker(unscoped *scoped.Unscoped, accounts *connections.Module, now func() time.Time) *SweepTopicSubscriptionsWorker {
	return &SweepTopicSubscriptionsWorker{unscoped: unscoped, connections: accounts, now: now}
}

func (w *SweepTopicSubscriptionsWorker) Work(ctx context.Context, _ *river.Job[SweepTopicSubscriptionsArgs]) error {
	due, err := w.connections.TopicSubscriptionsDue(ctx, w.unscoped)
	if err != nil || len(due) == 0 {
		return err
	}
	params := make([]river.InsertManyParams, len(due))
	for i, topic := range due {
		params[i] = river.InsertManyParams{Args: ReapplyTopicSubscriptionArgs{
			Workspace: jobkind.Workspace{WorkspaceID: topic.WorkspaceID}, ConnectionID: topic.ConnectionID, TopicID: topic.TopicID,
		}}
		if i > 0 {
			at := w.now().Add(topicSweep * time.Duration(i) / time.Duration(len(due)))
			params[i].InsertOpts = &river.InsertOpts{ScheduledAt: at}
		}
	}
	return jobextension.InsertMany(ctx, river.ClientFromContext[*sql.Tx](ctx), params)
}

// ReapplyTopicSubscriptionArgs applies one topic subscription again.
type ReapplyTopicSubscriptionArgs struct {
	jobkind.Workspace

	ConnectionID int64  `json:"connection_id"`
	TopicID      string `json:"topic_id"`
}

func (ReapplyTopicSubscriptionArgs) Kind() string { return "connection_topic_subscription_reapply" }

func (ReapplyTopicSubscriptionArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce()}
}

type ReapplyTopicSubscriptionWorker struct {
	river.WorkerDefaults[ReapplyTopicSubscriptionArgs]

	unscoped    *scoped.Unscoped
	connections *connections.Module
}

func NewReapplyTopicSubscriptionWorker(unscoped *scoped.Unscoped, accounts *connections.Module) *ReapplyTopicSubscriptionWorker {
	return &ReapplyTopicSubscriptionWorker{unscoped: unscoped, connections: accounts}
}

func (w *ReapplyTopicSubscriptionWorker) Work(ctx context.Context, job *river.Job[ReapplyTopicSubscriptionArgs]) error {
	return w.connections.ReapplyTopicSubscription(ctx, w.unscoped.Scoped(job.Args.WorkspaceID), job.Args.ConnectionID, job.Args.TopicID)
}
