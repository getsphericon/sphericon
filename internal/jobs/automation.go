package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// --- trigger evaluation: enroll contacts into matching automations ---

// EvaluateTriggerArgs is the evaluation of one Event against the Automations: the Automations
// consumer queues it. It names the Event's row and nothing of a person, so an Event whose row is gone
// (an Erasure, a withdrawal of tracking) evaluates nothing.
type EvaluateTriggerArgs struct {
	jobkind.Workspace

	EventRowID int64 `json:"event_row_id"`
}

func (EvaluateTriggerArgs) Kind() string { return "automation_evaluate_trigger" }

// InsertOpts puts the evaluation, a consumer's job, in the events queue (ADR 0101).
func (EvaluateTriggerArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: events.QueueEvents}
}

type EvaluateTriggerWorker struct {
	river.WorkerDefaults[EvaluateTriggerArgs]

	ent   *scoped.Unscoped
	steps *automations.StepExecution
}

// NewEvaluateTriggerWorker builds the worker that hands a stored Event to the Automations
// (automations.StepExecution.OnStoredEvent): the Enrollments it ends and the ones it makes.
func NewEvaluateTriggerWorker(unscoped *scoped.Unscoped, steps *automations.StepExecution) *EvaluateTriggerWorker {
	return &EvaluateTriggerWorker{ent: unscoped, steps: steps}
}

func (w *EvaluateTriggerWorker) Work(ctx context.Context, job *river.Job[EvaluateTriggerArgs]) error {
	// Job entry point (ADR 0017): the scope is the Workspace of the args, in which the Event's row is
	// read. The Automations the Event's chain passed through ride in the job's metadata, as its
	// correlation does (events.JobCorrelation), and reach the entry checks (ADR 0127).
	return w.steps.OnStoredEvent(ctx, w.ent.Scoped(job.Args.WorkspaceID), automations.OnStoredEventInput{
		RowID: job.Args.EventRowID, Chain: events.AutomationsOf(ctx),
	})
}

// --- run a step: the adapter of the Automations module's Step execution ---

// RunStepWorker executes one step of one Enrollment.
type RunStepWorker struct {
	river.WorkerDefaults[automations.RunStepArgs]

	ent *scoped.Unscoped
	mod *automations.StepExecution
}

// NewRunStepWorker builds the worker over the Unscoped the job entry point scopes from (ADR 0017).
func NewRunStepWorker(unscoped *scoped.Unscoped, mod *automations.StepExecution) *RunStepWorker {
	return &RunStepWorker{ent: unscoped, mod: mod}
}

func (w *RunStepWorker) Work(ctx context.Context, job *river.Job[automations.RunStepArgs]) error {
	// An Enrollment erased with its Contact is not found: the module then settles the message an
	// earlier attempt left.
	s := w.ent.Scoped(job.Args.WorkspaceID)
	args := job.Args
	args.Sends = job.Queue == automations.QueueSends
	return riverResult(w.mod.RunQueued(ctx, s, args, attemptOf(job.JobRow)))
}

// TopUpAutomationsArgs is the periodic tick that fills the places of every sending account with the
// jobs of the Enrollments that wait to send (ADR 0419).
type TopUpAutomationsArgs struct{}

func (TopUpAutomationsArgs) Kind() string { return "automation_top_up" }

func (TopUpAutomationsArgs) run(ctx context.Context, d *Deps) error {
	return d.StepExecution.TopUp(ctx, d.Unscoped)
}
