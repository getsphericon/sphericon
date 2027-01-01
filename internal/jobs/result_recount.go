package jobs

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/jobs/jobextension"
)

// resultRecountTry is how long a try of a run over the past walks batches before it yields to the
// next, which goes on from its checkpoint: the runs waiting in the queue take turns.
const resultRecountTry = time.Minute

// RecountResultWorker credits a Result over the past (ADR 0404), a try at a time.
type RecountResultWorker struct {
	river.WorkerDefaults[workspaceresults.RecountArgs]

	ent     *scoped.Unscoped
	results *workspaceresults.Module
	now     func() time.Time
}

// NewRecountResultWorker builds the worker of a run through results, its tries timed by now.
func NewRecountResultWorker(unscoped *scoped.Unscoped, results *workspaceresults.Module, now func() time.Time) *RecountResultWorker {
	return &RecountResultWorker{ent: unscoped, results: results, now: now}
}

// Timeout leaves a try the batch it is walking when it yields.
func (w *RecountResultWorker) Timeout(*river.Job[workspaceresults.RecountArgs]) time.Duration {
	return resultRecountTry + 9*time.Minute
}

func (w *RecountResultWorker) Work(ctx context.Context, job *river.Job[workspaceresults.RecountArgs]) error {
	return riverResult(w.results.Recount(ctx, w.ent.Scoped(job.Args.WorkspaceID), workspaceresults.RecountInput{
		RecountID: job.Args.RecountID,
		Until:     w.now().Add(resultRecountTry),
	}))
}

// SweepResultRecountsArgs is the hourly tick over the runs over the past of every Workspace (ADR
// 0404): it queues the job of each run that has none, one river gave up on after its last try, so a
// run goes on with no one asking.
type SweepResultRecountsArgs struct{}

func (SweepResultRecountsArgs) Kind() string { return "result_recounts_sweep" }

// SweepResultRecountsWorker runs the sweep. It is Instance-wide, so it hands the module a
// *scoped.Unscoped.
type SweepResultRecountsWorker struct {
	river.WorkerDefaults[SweepResultRecountsArgs]

	results *workspaceresults.Module
	ent     *scoped.Unscoped
}

// NewSweepResultRecountsWorker builds the sweep of the runs of results.
func NewSweepResultRecountsWorker(results *workspaceresults.Module, unscoped *scoped.Unscoped) *SweepResultRecountsWorker {
	return &SweepResultRecountsWorker{results: results, ent: unscoped}
}

func (w *SweepResultRecountsWorker) Work(ctx context.Context, _ *river.Job[SweepResultRecountsArgs]) error {
	runs, err := w.results.Unfinished(ctx, w.ent)
	if err != nil {
		return err
	}
	// A run whose job still waits or works is left to it: the job is unique while it has not ended.
	return jobextension.QueueEach(ctx, runs, func(r workspaceresults.RecountArgs) river.JobArgs { return r })
}
