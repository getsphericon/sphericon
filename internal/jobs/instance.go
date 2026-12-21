package jobs

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/kernel/jobextension"
)

// The Instance's own ticks: the Release check and the Telemetry report. The Instance state module
// does the work; the jobs and their schedules are the runner's.

// ReleaseCheckArgs is the daily tick of the Release check. A restart checks again at once, which
// is harmless: the check sends nothing.
type ReleaseCheckArgs struct{}

func (ReleaseCheckArgs) Kind() string { return "release_check" }

// ReleaseCheckWorker runs the Release check (instancestates.Releases.CheckRelease).
type ReleaseCheckWorker struct {
	river.WorkerDefaults[ReleaseCheckArgs]

	instance *instancestates.Releases
}

// NewReleaseCheckWorker is the Release check's worker.
func NewReleaseCheckWorker(instance *instancestates.Releases) *ReleaseCheckWorker {
	return &ReleaseCheckWorker{instance: instance}
}

func (w *ReleaseCheckWorker) Work(ctx context.Context, _ *river.Job[ReleaseCheckArgs]) error {
	return w.instance.CheckRelease(ctx)
}

// telemetryReportCheckInterval is how often the job looks at whether a Telemetry report is due: a
// report goes out at most once a day, at a random time inside it.
const telemetryReportCheckInterval = time.Hour

// TelemetryReportArgs is the tick that sends the Telemetry report when one is due.
type TelemetryReportArgs struct{}

func (TelemetryReportArgs) Kind() string { return "telemetry_report" }

// InsertOpts runs a tick once: the next tick is the retry.
func (TelemetryReportArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: 1} }

// TelemetryReportWorker sends the report when one is due
// (instancestates.Telemetry.SendTelemetryReport). A failed send is not a job failure: the next tick
// tries again.
type TelemetryReportWorker struct {
	river.WorkerDefaults[TelemetryReportArgs]

	instance *instancestates.Telemetry
}

// NewTelemetryReportWorker is the Telemetry report's worker.
func NewTelemetryReportWorker(instance *instancestates.Telemetry) *TelemetryReportWorker {
	return &TelemetryReportWorker{instance: instance}
}

func (w *TelemetryReportWorker) Work(ctx context.Context, _ *river.Job[TelemetryReportArgs]) error {
	return w.instance.SendTelemetryReport(ctx)
}

// InstanceExtension is the workers and the schedules of the Instance's ticks over the Instance
// state, which the composition root hands NewClient beside the Edition's.
func InstanceExtension(releases *instancestates.Releases, telemetry *instancestates.Telemetry) jobextension.Extension {
	return jobextension.Extension{
		Workers: func(workers *river.Workers) {
			river.AddWorker(workers, NewReleaseCheckWorker(releases))
			river.AddWorker(workers, NewTelemetryReportWorker(telemetry))
		},
		Every: []jobextension.Every{
			{Interval: 24 * time.Hour, Args: ReleaseCheckArgs{}},
			{Interval: telemetryReportCheckInterval, Args: TelemetryReportArgs{}},
		},
	}
}
