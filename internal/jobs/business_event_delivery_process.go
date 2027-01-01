package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

type ProcessBusinessEventDeliveryArgs = businesseventdeliveries.ProcessBusinessEventDeliveryArgs

type ProcessBusinessEventDeliveryWorker struct {
	river.WorkerDefaults[ProcessBusinessEventDeliveryArgs]

	ent    *scoped.Unscoped
	intake *businesseventintake.Module
}

func NewProcessBusinessEventDeliveryWorker(client *scoped.Unscoped, intake *businesseventintake.Module) *ProcessBusinessEventDeliveryWorker {
	return &ProcessBusinessEventDeliveryWorker{ent: client, intake: intake}
}

func (w *ProcessBusinessEventDeliveryWorker) Work(ctx context.Context, job *river.Job[ProcessBusinessEventDeliveryArgs]) error {
	return riverResult(w.intake.ProcessEvent(ctx, events.Ingest(w.ent.Scoped(job.Args.WorkspaceID)), job.Args.EventID, attemptOf(job.JobRow)))
}
