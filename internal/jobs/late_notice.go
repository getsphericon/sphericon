package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// LateNoticeWorker reads again a Delivery notice that matched no message when it reached the
// Ingest hook (callbackinterpretation.LateNoticeArgs).
type LateNoticeWorker struct {
	river.WorkerDefaults[callbackinterpretation.LateNoticeArgs]

	ent    *scoped.Unscoped
	ingest *callbackinterpretation.Module
}

// NewLateNoticeWorker builds the worker over the Unscoped the job entry point scopes from and
// the Callback interpretation the container built (ADR 0111).
func NewLateNoticeWorker(unscoped *scoped.Unscoped, ingest *callbackinterpretation.Module) *LateNoticeWorker {
	return &LateNoticeWorker{ent: unscoped, ingest: ingest}
}

func (w *LateNoticeWorker) Work(ctx context.Context, job *river.Job[callbackinterpretation.LateNoticeArgs]) error {
	// An Integration deleted since ends the job quietly.
	return w.ingest.InterpretLate(ctx, events.Ingest(w.ent.Scoped(job.Args.WorkspaceID)), job.Args)
}
