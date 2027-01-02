package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/jobs/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// --- the date scheduler (ADR 0126): a tick every minute, a job per Automation ---

// DateTickArgs is the scheduler's tick: every minute it lists the due Automations across
// Workspaces and queues the decision of each active one whose live version has a date Trigger, one
// DecideOccurrences job per Automation, as the Sending domains' re-check fans out.
type DateTickArgs struct{}

func (DateTickArgs) Kind() string { return "automation_date_tick" }

func (DateTickArgs) run(ctx context.Context, d *Deps) error {
	due, err := d.Automations.DateDue(ctx, d.Unscoped)
	if err != nil {
		return err
	}
	return jobextension.QueueEach(ctx, due, func(a *ent.Automation) river.JobArgs {
		return DecideOccurrencesArgs{WorkspaceID: a.WorkspaceID, AutomationID: a.ID}
	})
}

// DecideOccurrencesArgs is the decision of one Automation's occurrences up to now.
type DecideOccurrencesArgs struct {
	jobkind.Workspace

	AutomationID int64 `json:"automation_id"`
}

func (DecideOccurrencesArgs) Kind() string { return "automation_decide_occurrences" }

// InsertOpts queues one decision of an Automation at a time (jobkind.QueuedOnce): a tick that comes
// round while the last decision waits or runs queues none.
func (DecideOccurrencesArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce()}
}

// DecideOccurrencesWorker decides one Automation's occurrences (automations.StepExecution.
// DecideOccurrences).
type DecideOccurrencesWorker struct {
	river.WorkerDefaults[DecideOccurrencesArgs]

	ent   *scoped.Unscoped
	steps *automations.StepExecution
}

// NewDecideOccurrencesWorker builds the worker over the Unscoped the job entry point scopes from (ADR 0017).
func NewDecideOccurrencesWorker(unscoped *scoped.Unscoped, steps *automations.StepExecution) *DecideOccurrencesWorker {
	return &DecideOccurrencesWorker{ent: unscoped, steps: steps}
}

func (w *DecideOccurrencesWorker) Work(ctx context.Context, job *river.Job[DecideOccurrencesArgs]) error {
	return w.steps.DecideOccurrences(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args.AutomationID)
}
