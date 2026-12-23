package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

type ProcessStoreOrderArgs = businesseventdeliveries.ProcessStoreOrderArgs

type ProcessStoreOrderWorker struct {
	river.WorkerDefaults[ProcessStoreOrderArgs]

	ent    *ent.Unscoped
	intake *businesseventintake.Module
}

func NewProcessStoreOrderWorker(client *ent.Unscoped, intake *businesseventintake.Module) *ProcessStoreOrderWorker {
	return &ProcessStoreOrderWorker{ent: client, intake: intake}
}

func (w *ProcessStoreOrderWorker) Work(ctx context.Context, job *river.Job[ProcessStoreOrderArgs]) error {
	return w.intake.ProcessEvent(ctx, events.Ingest(w.ent.Scoped(job.Args.WorkspaceID)), job.Args.EventID, job.Attempt >= job.MaxAttempts)
}
