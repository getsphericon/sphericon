package jobs

import (
	"context"
	"database/sql"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/kernel/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// reconciliationSweep is how often the due reconciliations are looked for, and the time over which
// those found are spread.
const reconciliationSweep = time.Minute

type SweepStreamReconciliationsArgs struct{}

func (SweepStreamReconciliationsArgs) Kind() string {
	return "connection_stream_reconciliations_sweep"
}

// SweepStreamReconciliationsWorker queues the reconciliations due (connections.Module.ReconciliationsDue),
// spread evenly over the time until the next sweep.
type SweepStreamReconciliationsWorker struct {
	river.WorkerDefaults[SweepStreamReconciliationsArgs]

	unscoped    *ent.Unscoped
	connections *connections.Module
	now         func() time.Time
}

func NewSweepStreamReconciliationsWorker(unscoped *ent.Unscoped, accounts *connections.Module, now func() time.Time) *SweepStreamReconciliationsWorker {
	return &SweepStreamReconciliationsWorker{unscoped: unscoped, connections: accounts, now: now}
}

func (w *SweepStreamReconciliationsWorker) Work(ctx context.Context, _ *river.Job[SweepStreamReconciliationsArgs]) error {
	due, err := w.connections.ReconciliationsDue(ctx, w.unscoped)
	if err != nil || len(due) == 0 {
		return err
	}
	params := make([]river.InsertManyParams, len(due))
	for i, stream := range due {
		params[i] = river.InsertManyParams{Args: QueueStreamReconciliationArgs{
			WorkspaceID: stream.WorkspaceID, ConnectionID: stream.ConnectionID, StreamID: stream.StreamID,
		}}
		if i > 0 {
			at := w.now().Add(reconciliationSweep * time.Duration(i) / time.Duration(len(due)))
			params[i].InsertOpts = &river.InsertOpts{ScheduledAt: at}
		}
	}
	return jobextension.InsertMany(ctx, river.ClientFromContext[*sql.Tx](ctx), params)
}

// QueueStreamReconciliationArgs waits for a due stream's turn and then queues its job. The wait is
// a job of its own, so that a stream waiting for its turn never holds up a Member's start.
type QueueStreamReconciliationArgs struct {
	jobkind.Workspace

	ConnectionID int64  `json:"connection_id"`
	StreamID     string `json:"stream_id"`
}

func (QueueStreamReconciliationArgs) Kind() string { return "connection_stream_reconciliation_queue" }

func (QueueStreamReconciliationArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce()}
}

type QueueStreamReconciliationWorker struct {
	river.WorkerDefaults[QueueStreamReconciliationArgs]
}

func (*QueueStreamReconciliationWorker) Work(ctx context.Context, job *river.Job[QueueStreamReconciliationArgs]) error {
	return jobextension.QueueEach(ctx, []QueueStreamReconciliationArgs{job.Args}, func(args QueueStreamReconciliationArgs) river.JobArgs {
		return connections.StreamReadArgs{WorkspaceID: args.WorkspaceID, ConnectionID: args.ConnectionID, StreamID: args.StreamID}
	})
}
