package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connectionsubscribers"
)

// SettleSubscribersWorker verifies the subscribers of a Connection once an Owner or Admin vouches for
// them, and takes that back once nobody does (ADR 0428).
type SettleSubscribersWorker struct {
	river.WorkerDefaults[connectionsubscribers.SettleArgs]

	ent         *scoped.Unscoped
	subscribers *connectionsubscribers.Module
}

func NewSettleSubscribersWorker(unscoped *scoped.Unscoped, module *connectionsubscribers.Module) *SettleSubscribersWorker {
	return &SettleSubscribersWorker{ent: unscoped, subscribers: module}
}

func (w *SettleSubscribersWorker) Work(ctx context.Context, job *river.Job[connectionsubscribers.SettleArgs]) error {
	return w.subscribers.Settle(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args)
}
