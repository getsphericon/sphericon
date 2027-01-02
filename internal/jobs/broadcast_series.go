package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/series"
	"github.com/getsphericon/sphericon/internal/jobs/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// --- the Broadcast series (ADR 0135): a tick every minute, a job per active series ---

// SeriesTickArgs is the scheduler's tick: every minute it queues, for each active series across
// Workspaces, the decision of its occurrences.
type SeriesTickArgs struct{}

func (SeriesTickArgs) Kind() string { return "broadcast_series_tick" }

func (SeriesTickArgs) run(ctx context.Context, d *Deps) error {
	due, err := d.Series.Due(ctx, d.Unscoped)
	if err != nil {
		return err
	}
	return jobextension.QueueEach(ctx, due, func(row *ent.BroadcastSeries) river.JobArgs {
		return DecideSeriesArgs{WorkspaceID: row.WorkspaceID, SeriesID: row.ID}
	})
}

// DecideSeriesArgs is the decision of one series' occurrences up to now.
type DecideSeriesArgs struct {
	jobkind.Workspace

	SeriesID int64 `json:"broadcast_series_id"`
}

func (DecideSeriesArgs) Kind() string { return "broadcast_series_decide_occurrences" }

// InsertOpts queues one decision of a series at a time (jobkind.QueuedOnce): a tick that comes round
// while the last decision waits or runs queues none, so a slow feed is read once.
func (DecideSeriesArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce()}
}

// DecideSeriesWorker decides one series' occurrences (series.Module.DecideOccurrences).
type DecideSeriesWorker struct {
	river.WorkerDefaults[DecideSeriesArgs]

	ent    *scoped.Unscoped
	series *series.Module
}

// NewDecideSeriesWorker builds the worker over the Unscoped the job entry point scopes from (ADR 0017).
func NewDecideSeriesWorker(unscoped *scoped.Unscoped, owner *series.Module) *DecideSeriesWorker {
	return &DecideSeriesWorker{ent: unscoped, series: owner}
}

func (w *DecideSeriesWorker) Work(ctx context.Context, job *river.Job[DecideSeriesArgs]) error {
	return w.series.DecideOccurrences(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args.SeriesID)
}
