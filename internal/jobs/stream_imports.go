package jobs

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/kernel/jobextension"
)

// streamReadTry is how long a try of a stream's job reads pages before it yields to the next, which
// goes on from the committed position.
const streamReadTry = time.Minute

// StreamReadWorker reads and applies what is due of one stream (ADR 0350).
type StreamReadWorker struct {
	river.WorkerDefaults[connections.StreamReadArgs]

	ent         *ent.Unscoped
	connections *connections.Module
	now         func() time.Time
}

func NewStreamReadWorker(unscoped *ent.Unscoped, accounts *connections.Module, now func() time.Time) *StreamReadWorker {
	return &StreamReadWorker{ent: unscoped, connections: accounts, now: now}
}

// Timeout leaves a try the page it is reading when it yields.
func (*StreamReadWorker) Timeout(*river.Job[connections.StreamReadArgs]) time.Duration {
	return streamReadTry + 5*time.Minute
}

func (w *StreamReadWorker) Work(ctx context.Context, job *river.Job[connections.StreamReadArgs]) error {
	target := connections.ImportTarget{ConnectionID: job.Args.ConnectionID, StreamID: job.Args.StreamID}
	return riverResult(w.connections.WorkStream(ctx, w.ent.Scoped(job.Args.WorkspaceID), target, w.now().Add(streamReadTry)))
}

type SweepStreamImportsArgs struct{}

func (SweepStreamImportsArgs) Kind() string { return "connection_stream_imports_sweep" }

// SweepStreamImportsWorker queues the job of every running import that has none: of a Connection
// resumed, or one whose job is gone (connections.Module.ImportsDue).
type SweepStreamImportsWorker struct {
	river.WorkerDefaults[SweepStreamImportsArgs]

	unscoped    *ent.Unscoped
	connections *connections.Module
}

func NewSweepStreamImportsWorker(unscoped *ent.Unscoped, accounts *connections.Module) *SweepStreamImportsWorker {
	return &SweepStreamImportsWorker{unscoped: unscoped, connections: accounts}
}

func (w *SweepStreamImportsWorker) Work(ctx context.Context, _ *river.Job[SweepStreamImportsArgs]) error {
	due, err := w.connections.ImportsDue(ctx, w.unscoped)
	if err != nil {
		return err
	}
	return jobextension.QueueEach(ctx, due, func(run connections.DueStream) river.JobArgs {
		return connections.StreamReadArgs{WorkspaceID: run.WorkspaceID, ConnectionID: run.ConnectionID, StreamID: run.StreamID}
	})
}
