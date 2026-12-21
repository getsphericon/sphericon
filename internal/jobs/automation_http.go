package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
)

// RunHTTPStepWorker establishes Workspace scope and translates HTTP Step execution decisions
// into the queue's retry, cancellation and snooze actions.
type RunHTTPStepWorker struct {
	hookRetries[automations.RunHTTPStepArgs]

	ent  *ent.Unscoped
	step *automations.HTTPStepExecution
}

// NewRunHTTPStepWorker builds the queue adapter for the Step execution's HTTP execution, spreading
// its retries by jitter.
func NewRunHTTPStepWorker(unscoped *ent.Unscoped, step *automations.HTTPStepExecution, jitter webhook.HookJitter) *RunHTTPStepWorker {
	return &RunHTTPStepWorker{jitter: jitter, ent: unscoped, step: step}
}

func (w *RunHTTPStepWorker) Work(ctx context.Context, job *river.Job[automations.RunHTTPStepArgs]) error {
	// Job entry point: the Workspace is read off the loaded run (ADR 0017). A run erased after the
	// job was queued ends the job quietly, and nothing is sent.
	s, err := runScope(ctx, w.ent, job.Args.RunID)
	if err != nil || s == nil {
		return err
	}
	decision, err := w.step.ExecuteHTTP(ctx, s, automations.ExecuteHTTPInput{RunID: job.Args.RunID, StepID: job.Args.StepID, Attempt: attemptOf(job.JobRow)})
	if err != nil {
		return err
	}
	return riverResult(decision)
}
