package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferencerequests"
)

// SendPreferenceWorker sends the message of one fresh link request (ADR 0121).
type SendPreferenceWorker struct {
	river.WorkerDefaults[preferencerequests.SendArgs]

	ent      *ent.Client
	requests *preferencerequests.Module
}

// NewSendPreferenceWorker builds the worker that sends a fresh Preference page link through
// requests.
func NewSendPreferenceWorker(client *ent.Client, requests *preferencerequests.Module) *SendPreferenceWorker {
	return &SendPreferenceWorker{ent: client, requests: requests}
}

// Work is the river adapter over the module's delivery: a wait is a snooze, which spends no attempt,
// and any other error spends one.
func (w *SendPreferenceWorker) Work(ctx context.Context, job *river.Job[preferencerequests.SendArgs]) error {
	return riverResult(w.requests.Deliver(ctx, scoped.New(w.ent, job.Args.WorkspaceID), job.Args, attemptOf(job.JobRow)))
}
