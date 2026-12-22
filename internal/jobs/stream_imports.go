package jobs

import (
	"context"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/kernel/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/usecase/customerimport"
	"github.com/getsphericon/sphericon/internal/usecase/eventimport"
)

// streamImportTry is how long a try of a stream's import reads pages before it yields to the next,
// which goes on from the committed position.
const streamImportTry = time.Minute

// StreamImportWorker reads the running import of one stream (ADR 0350).
type StreamImportWorker struct {
	river.WorkerDefaults[connections.StreamImportArgs]

	ent       *ent.Unscoped
	accounts  *connections.Module
	customers *customerimport.UseCase
	history   *eventimport.UseCase
	orders    *connections.OrderSync
	now       func() time.Time
}

// NewStreamImportWorker builds the worker over deps: the imports of customers, events and orders
// differ in how a page's records are applied.
func NewStreamImportWorker(deps Deps) *StreamImportWorker {
	return &StreamImportWorker{
		ent: deps.Unscoped, accounts: deps.Connections, customers: deps.CustomerImport,
		history: deps.EventImport, orders: deps.StoreOrderSync, now: deps.Clock,
	}
}

// Timeout leaves a try the page it is reading when it yields.
func (*StreamImportWorker) Timeout(*river.Job[connections.StreamImportArgs]) time.Duration {
	return streamImportTry + 5*time.Minute
}

func (w *StreamImportWorker) Work(ctx context.Context, job *river.Job[connections.StreamImportArgs]) error {
	target := connections.ImportTarget{ConnectionID: job.Args.ConnectionID, StreamID: job.Args.StreamID}
	return riverResult(w.accounts.WorkStreamImport(ctx, w.ent.Scoped(job.Args.WorkspaceID), connections.WorkImportInput{
		Target: target,
		Until:  w.now().Add(streamImportTry),
		Prepare: func(reader v1.ImportReader) connections.PrepareImportEffects {
			switch reader {
			case v1.ImportReader_IMPORT_READER_CUSTOMERS:
				return w.customers.Prepare
			case v1.ImportReader_IMPORT_READER_ORDERS:
				return w.orders.PrepareImport
			case v1.ImportReader_IMPORT_READER_EVENTS, v1.ImportReader_IMPORT_READER_UNSPECIFIED:
			}
			return w.history.Prepare(target)
		},
	}))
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
	return jobextension.QueueEach(ctx, due, func(run connections.DueImport) river.JobArgs {
		return connections.StreamImportArgs{Workspace: jobkind.Workspace{WorkspaceID: run.WorkspaceID}, ConnectionID: run.ConnectionID, StreamID: run.StreamID}
	})
}
