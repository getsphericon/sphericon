package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

type ProcessStoreOrderArgs = connections.ProcessStoreOrderArgs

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
