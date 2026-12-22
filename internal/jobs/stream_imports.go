package jobs

import (
	"context"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/kernel/jobextension"
	"github.com/getsphericon/sphericon/internal/usecase/customerimport"
	"github.com/getsphericon/sphericon/internal/usecase/eventimport"
)

// streamReadTry is how long a try of a stream's job reads pages before it yields to the next, which
// goes on from the committed position.
const streamReadTry = time.Minute

// StreamReadWorker reads what is due of one stream (ADR 0350).
type StreamReadWorker struct {
	river.WorkerDefaults[connections.StreamReadArgs]

	ent       *ent.Unscoped
	accounts  *connections.Module
	customers *customerimport.UseCase
	history   *eventimport.UseCase
	orders    *connections.OrderSync
	now       func() time.Time
}

// NewStreamReadWorker builds the worker over deps: the streams of customers, events and orders
// differ in how a page's records are applied.
func NewStreamReadWorker(deps Deps) *StreamReadWorker {
	return &StreamReadWorker{
		ent: deps.Unscoped, accounts: deps.Connections, customers: deps.CustomerImport,
		history: deps.EventImport, orders: deps.StoreOrderSync, now: deps.Clock,
	}
}

// Timeout leaves a try the page it is reading when it yields.
func (*StreamReadWorker) Timeout(*river.Job[connections.StreamReadArgs]) time.Duration {
	return streamReadTry + 5*time.Minute
}

func (w *StreamReadWorker) Work(ctx context.Context, job *river.Job[connections.StreamReadArgs]) error {
	target := connections.ImportTarget{ConnectionID: job.Args.ConnectionID, StreamID: job.Args.StreamID}
	return riverResult(w.accounts.WorkStream(ctx, w.ent.Scoped(job.Args.WorkspaceID), connections.WorkStreamInput{
		Target: target,
		Until:  w.now().Add(streamReadTry),
		Prepare: func(reader v1.ImportReader) connections.PrepareImportEffects {
			return w.effects(reader, target).imported()
		},
		Reconcile: func(reader v1.ImportReader, liveSince time.Time) connections.PrepareImportEffects {
			return w.effects(reader, target).reconciled(liveSince)
		},
	}))
}

// readerEffects is how the records of one kind of stream are applied, by an import and by a
// reconciliation.
type readerEffects struct {
	imported   func() connections.PrepareImportEffects
	reconciled func(liveSince time.Time) connections.PrepareImportEffects
}

func (w *StreamReadWorker) effects(reader v1.ImportReader, target connections.ImportTarget) readerEffects {
	switch reader {
	case v1.ImportReader_IMPORT_READER_CUSTOMERS:
		return readerEffects{
			imported:   w.customers.Prepare,
			reconciled: func(time.Time) connections.PrepareImportEffects { return w.customers.PrepareReconciliation() },
		}
	case v1.ImportReader_IMPORT_READER_ORDERS:
		return readerEffects{imported: w.orders.PrepareImport, reconciled: w.orders.PrepareReconciliation}
	case v1.ImportReader_IMPORT_READER_EVENTS, v1.ImportReader_IMPORT_READER_UNSPECIFIED:
	}
	history := func() connections.PrepareImportEffects { return w.history.Prepare(target) }
	return readerEffects{imported: history, reconciled: func(time.Time) connections.PrepareImportEffects { return history() }}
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
