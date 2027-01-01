package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
)

// RunHTTPStepWorker establishes Workspace scope and translates HTTP Step execution decisions
// into the queue's retry, cancellation and snooze actions.
type RunHTTPStepWorker struct {
	hookRetries[automations.RunHTTPStepArgs]

	ent  *scoped.Unscoped
	step *automations.HTTPStepExecution
}

// NewRunHTTPStepWorker builds the queue adapter for the Step execution's HTTP execution, spreading
// its retries by jitter.
func NewRunHTTPStepWorker(unscoped *scoped.Unscoped, step *automations.HTTPStepExecution, jitter webhook.HookJitter) *RunHTTPStepWorker {
	return &RunHTTPStepWorker{jitter: jitter, ent: unscoped, step: step}
}

func (w *RunHTTPStepWorker) Work(ctx context.Context, job *river.Job[automations.RunHTTPStepArgs]) error {
	// A run erased after the job was queued ends the job quietly, and nothing is sent.
	s := w.ent.Scoped(job.Args.WorkspaceID)
	return riverResult(w.step.ExecuteHTTP(ctx, s, automations.ExecuteHTTPInput{RunID: job.Args.RunID, StepID: job.Args.StepID, Attempt: attemptOf(job.JobRow)}))
}
