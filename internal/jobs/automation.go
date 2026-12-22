package jobs

import (
	"context"
	"errors"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// --- trigger evaluation: enroll contacts into matching automations ---

type EvaluateTriggerArgs struct {
	jobkind.Workspace

	ContactID int64  `json:"contact_id"`
	Action    string `json:"action"`
	// OccurredAt is when the Event happened: it ends only the Enrollments that began by then, and
	// an Enrollment it makes begins then. Required.
	OccurredAt time.Time `json:"occurred_at"`
	// SourceID is the id the Event's row is stored under (events.Envelope.SourceID): an Enrollment
	// the job makes copies that row's properties (#752). The properties themselves stay on the row,
	// which Erasure removes, and never ride in the job. Required.
	SourceID string `json:"source_id"`
	// SendLocked marks an Event a write through an Agent connection without mcp:send published
	// (events.Envelope.SendLocked): it ends Enrollments, but enrolls no one (ADR 0132).
	SendLocked bool `json:"send_locked,omitempty"`
}

func (EvaluateTriggerArgs) Kind() string { return "automation_evaluate_trigger" }

// InsertOpts puts the evaluation, a consumer's job, in the events queue (ADR 0101).
func (EvaluateTriggerArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: events.QueueEvents}
}

type EvaluateTriggerWorker struct {
	river.WorkerDefaults[EvaluateTriggerArgs]

	ent   *ent.Unscoped
	steps *automations.StepExecution
}

// NewEvaluateTriggerWorker builds the worker that hands an Event of a Contact to the Automations
// (automations.StepExecution.OnEvent): the Enrollments it ends and the ones it makes.
func NewEvaluateTriggerWorker(unscoped *ent.Unscoped, steps *automations.StepExecution) *EvaluateTriggerWorker {
	return &EvaluateTriggerWorker{ent: unscoped, steps: steps}
}

// errTriggerWithoutEvent fails a trigger evaluation that does not name its Event: when it occurred
// and the id its row is stored under, which every job carries.
var errTriggerWithoutEvent = errors.New("the trigger evaluation names no Event: occurred_at and source_id are required")

func (w *EvaluateTriggerWorker) Work(ctx context.Context, job *river.Job[EvaluateTriggerArgs]) error {
	if job.Args.OccurredAt.IsZero() || job.Args.SourceID == "" {
		return errTriggerWithoutEvent
	}
	// Job entry point (ADR 0017): the scope is built from the loaded Contact's Workspace, not
	// from the job argument. A Contact deleted since the Event was recorded enrolls nobody.
	s, err := contactScope(ctx, w.ent, job.Args.ContactID, job.Args.WorkspaceID)
	if err != nil || s == nil {
		return err
	}
	args := job.Args
	// The Automations the Event's chain passed through ride in the job's metadata, as its
	// correlation does (events.JobCorrelation), and reach the entry checks (ADR 0127).
	ev := automations.Event{
		Action: args.Action, SourceID: args.SourceID, OccurredAt: args.OccurredAt, SendLocked: args.SendLocked,
		Chain: events.AutomationsOf(ctx),
	}
	return w.steps.OnEvent(ctx, s, automations.OnEventInput{ContactID: args.ContactID, Event: ev})
}

// --- run a step: the adapter of the Automations module's Step execution ---

// RunStepWorker executes one step of one Enrollment.
type RunStepWorker struct {
	river.WorkerDefaults[automations.RunStepArgs]

	ent *ent.Unscoped
	mod *automations.StepExecution
}

// NewRunStepWorker builds the worker over the Unscoped the job entry point scopes from.
func NewRunStepWorker(unscoped *ent.Unscoped, mod *automations.StepExecution) *RunStepWorker {
	return &RunStepWorker{ent: unscoped, mod: mod}
}

func (w *RunStepWorker) Work(ctx context.Context, job *river.Job[automations.RunStepArgs]) error {
	// Job entry point (ADR 0017): the scope is built from the loaded Enrollment's Workspace.
	s, err := runScope(ctx, w.ent, job.Args.RunID)
	if err != nil {
		return err
	}
	if s == nil {
		// Erased with its Contact: only the message an earlier attempt left is settled, found by its key
		// in the job's own Workspace.
		s = w.ent.Scoped(job.Args.WorkspaceID)
	}
	return riverResult(w.mod.RunQueued(ctx, s, job.Args, attemptOf(job.JobRow)))
}
