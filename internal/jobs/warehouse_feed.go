package jobs

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/jobs/jobextension"
	"github.com/getsphericon/sphericon/internal/usecase/connectionresuming"
)

// warehouseFeedSweep is how often the tables of the Warehouse feeds with a load due are looked for.
const warehouseFeedSweep = 5 * time.Minute

type SweepWarehouseFeedsArgs struct{}

func (SweepWarehouseFeedsArgs) Kind() string { return "warehouse_feeds_sweep" }

// SweepWarehouseFeedsWorker queues the load of each table due (warehousefeeds.Module.Due).
type SweepWarehouseFeedsWorker struct {
	river.WorkerDefaults[SweepWarehouseFeedsArgs]

	feeds *warehousefeeds.Module
}

func NewSweepWarehouseFeedsWorker(feeds *warehousefeeds.Module) *SweepWarehouseFeedsWorker {
	return &SweepWarehouseFeedsWorker{feeds: feeds}
}

func (w *SweepWarehouseFeedsWorker) Work(ctx context.Context, _ *river.Job[SweepWarehouseFeedsArgs]) error {
	return jobextension.QueueDue(ctx, w.feeds.Due, func(args warehousefeeds.LoadArgs) river.JobArgs { return args })
}

// LoadWarehouseTableWorker makes one call of a table's load, and comes back while more is to be loaded, so
// that the tables due take turns.
type LoadWarehouseTableWorker struct {
	river.WorkerDefaults[warehousefeeds.LoadArgs]

	unscoped *scoped.Unscoped
	feeds    *warehousefeeds.Module
}

func NewLoadWarehouseTableWorker(unscoped *scoped.Unscoped, feeds *warehousefeeds.Module) *LoadWarehouseTableWorker {
	return &LoadWarehouseTableWorker{unscoped: unscoped, feeds: feeds}
}

// Timeout leaves a load the whole time its call may take.
func (*LoadWarehouseTableWorker) Timeout(*river.Job[warehousefeeds.LoadArgs]) time.Duration {
	return warehousefeeds.LoadTimeout
}

func (w *LoadWarehouseTableWorker) Work(ctx context.Context, job *river.Job[warehousefeeds.LoadArgs]) error {
	return riverResult(w.feeds.Load(ctx, w.unscoped.Scoped(job.Args.WorkspaceID), job.Args.TableID))
}

// ConnectionAuthorizedWorker has what a Connection does by itself go on once it was authorized again
// (connectionresuming.UseCase.Resume).
type ConnectionAuthorizedWorker struct {
	river.WorkerDefaults[connections.AuthorizedArgs]

	unscoped *scoped.Unscoped
	resuming *connectionresuming.UseCase
}

func NewConnectionAuthorizedWorker(unscoped *scoped.Unscoped, resuming *connectionresuming.UseCase) *ConnectionAuthorizedWorker {
	return &ConnectionAuthorizedWorker{unscoped: unscoped, resuming: resuming}
}

func (w *ConnectionAuthorizedWorker) Work(ctx context.Context, job *river.Job[connections.AuthorizedArgs]) error {
	return w.resuming.Resume(ctx, w.unscoped.Scoped(job.Args.WorkspaceID), job.Args.ConnectionID)
}
