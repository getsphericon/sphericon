package jobs

import (
	"context"
	"time"

	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/usecase/orderimport"
)

type ProcessStoreOrderArgs = callbackinterpretation.ProcessStoreOrderArgs

type ProcessStoreOrderWorker struct {
	river.WorkerDefaults[ProcessStoreOrderArgs]

	ent   *ent.Unscoped
	hooks *callbackinterpretation.OrderHooks
}

func NewProcessStoreOrderWorker(client *ent.Unscoped, hooks *callbackinterpretation.OrderHooks) *ProcessStoreOrderWorker {
	return &ProcessStoreOrderWorker{ent: client, hooks: hooks}
}

func (w *ProcessStoreOrderWorker) Work(ctx context.Context, job *river.Job[ProcessStoreOrderArgs]) error {
	return w.hooks.ProcessEvent(ctx, events.Ingest(w.ent.Scoped(job.Args.WorkspaceID)), job.Args.EventID, job.Attempt >= job.MaxAttempts)
}

type SweepStoreOrdersArgs struct{}

func (SweepStoreOrdersArgs) Kind() string { return "store_orders_sweep" }

type SweepStoreOrdersWorker struct {
	river.WorkerDefaults[SweepStoreOrdersArgs]

	ent *ent.Unscoped
}

func NewSweepStoreOrdersWorker(client *ent.Unscoped) *SweepStoreOrdersWorker {
	return &SweepStoreOrdersWorker{ent: client}
}

func (w *SweepStoreOrdersWorker) Work(ctx context.Context, _ *river.Job[SweepStoreOrdersArgs]) error {
	var rows []*ent.Connection
	err := w.ent.Connection.Query().Where(connection.ProviderIDEQ(shopify.ID),
		connection.OrderSubscriptionStateEQ(connection.OrderSubscriptionStateActive), connection.PausedEQ(false), connection.DiscardedAtIsNil(),
		connection.HasWorkspaceWith(workspaces.Live())).Select(connection.FieldID, connection.FieldWorkspaceID).Scan(ctx, &rows)
	if err != nil {
		return err
	}
	return jobextension.QueueEach(ctx, rows, func(row *ent.Connection) river.JobArgs {
		return ReconcileStoreOrdersArgs{WorkspaceID: row.WorkspaceID, ConnectionID: row.ID}
	})
}

type ReconcileStoreOrdersArgs struct {
	jobkind.Workspace

	ConnectionID int64 `json:"connection_id"`
}

func (ReconcileStoreOrdersArgs) Kind() string { return "store_orders_reconcile" }

func (ReconcileStoreOrdersArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce(), MaxAttempts: 3, Queue: jobkind.QueueHTTPCalls}
}

type ReconcileStoreOrdersWorker struct {
	river.WorkerDefaults[ReconcileStoreOrdersArgs]

	ent    *ent.Unscoped
	orders *orderimport.UseCase
}

func NewReconcileStoreOrdersWorker(client *ent.Unscoped, orders *orderimport.UseCase) *ReconcileStoreOrdersWorker {
	return &ReconcileStoreOrdersWorker{ent: client, orders: orders}
}

func (*ReconcileStoreOrdersWorker) Timeout(*river.Job[ReconcileStoreOrdersArgs]) time.Duration {
	return time.Minute
}

func (w *ReconcileStoreOrdersWorker) Work(ctx context.Context, job *river.Job[ReconcileStoreOrdersArgs]) error {
	return w.orders.Reconcile(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args.ConnectionID)
}
