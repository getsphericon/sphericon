package jobs

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspendreadings"
	"github.com/getsphericon/sphericon/internal/jobs/jobextension"
)

// adSpendSweep is how often the readings of ad spend with a page due are looked for, and the time over
// which those found are spread.
const adSpendSweep = 5 * time.Minute

type SweepAdSpendReadingsArgs struct{}

func (SweepAdSpendReadingsArgs) Kind() string { return "ad_spend_readings_sweep" }

// SweepAdSpendReadingsWorker queues the page due of each reading of ad spend (adspendreadings.Module.Due).
type SweepAdSpendReadingsWorker struct {
	river.WorkerDefaults[SweepAdSpendReadingsArgs]

	unscoped *scoped.Unscoped
	readings *adspendreadings.Module
	now      func() time.Time
}

func NewSweepAdSpendReadingsWorker(unscoped *scoped.Unscoped, readings *adspendreadings.Module, now func() time.Time) *SweepAdSpendReadingsWorker {
	return &SweepAdSpendReadingsWorker{unscoped: unscoped, readings: readings, now: now}
}

func (w *SweepAdSpendReadingsWorker) Work(ctx context.Context, _ *river.Job[SweepAdSpendReadingsArgs]) error {
	due, err := w.readings.Due(ctx, w.unscoped)
	if err != nil {
		return err
	}
	return jobextension.QueueSpread(ctx, due, w.now(), adSpendSweep, func(args adspendreadings.ReadArgs) river.JobArgs { return args })
}

// ReadAdSpendWorker reads one page of a Connection's ad spend, and comes back while the period has more, so that the
// readings due take turns.
type ReadAdSpendWorker struct {
	river.WorkerDefaults[adspendreadings.ReadArgs]

	unscoped *scoped.Unscoped
	readings *adspendreadings.Module
}

func NewReadAdSpendWorker(unscoped *scoped.Unscoped, readings *adspendreadings.Module) *ReadAdSpendWorker {
	return &ReadAdSpendWorker{unscoped: unscoped, readings: readings}
}

func (w *ReadAdSpendWorker) Work(ctx context.Context, job *river.Job[adspendreadings.ReadArgs]) error {
	return riverResult(w.readings.Read(ctx, w.unscoped.Scoped(job.Args.WorkspaceID), job.Args.ReadingID))
}
