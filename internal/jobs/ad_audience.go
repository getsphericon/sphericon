package jobs

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/adaudiences"
	"github.com/getsphericon/sphericon/internal/jobs/jobextension"
)

// adAudienceSweep is how often the Ad audiences with a call due are looked for, and the time over
// which those found are spread.
const adAudienceSweep = 5 * time.Minute

type SweepAdAudiencesArgs struct{}

func (SweepAdAudiencesArgs) Kind() string { return "ad_audiences_sweep" }

// SweepAdAudiencesWorker queues the call of each Ad audience due (adaudiences.Module.Due), spread
// evenly over the time until the next sweep.
type SweepAdAudiencesWorker struct {
	river.WorkerDefaults[SweepAdAudiencesArgs]

	unscoped  *scoped.Unscoped
	audiences *adaudiences.Module
	now       func() time.Time
}

func NewSweepAdAudiencesWorker(unscoped *scoped.Unscoped, audiences *adaudiences.Module, now func() time.Time) *SweepAdAudiencesWorker {
	return &SweepAdAudiencesWorker{unscoped: unscoped, audiences: audiences, now: now}
}

func (w *SweepAdAudiencesWorker) Work(ctx context.Context, _ *river.Job[SweepAdAudiencesArgs]) error {
	due, err := w.audiences.Due(ctx, w.unscoped)
	if err != nil {
		return err
	}
	return jobextension.QueueSpread(ctx, due, w.now(), adAudienceSweep, func(audience adaudiences.Due) river.JobArgs {
		return adaudiences.SyncArgs{WorkspaceID: audience.WorkspaceID, AdAudienceID: audience.AdAudienceID}
	})
}

type SyncAdAudienceWorker struct {
	river.WorkerDefaults[adaudiences.SyncArgs]

	unscoped  *scoped.Unscoped
	audiences *adaudiences.Module
}

func NewSyncAdAudienceWorker(unscoped *scoped.Unscoped, audiences *adaudiences.Module) *SyncAdAudienceWorker {
	return &SyncAdAudienceWorker{unscoped: unscoped, audiences: audiences}
}

// Timeout leaves a list the whole time its call may take.
func (*SyncAdAudienceWorker) Timeout(*river.Job[adaudiences.SyncArgs]) time.Duration {
	return adaudiences.SyncTimeout
}

func (w *SyncAdAudienceWorker) Work(ctx context.Context, job *river.Job[adaudiences.SyncArgs]) error {
	return w.audiences.Sync(ctx, w.unscoped.Scoped(job.Args.WorkspaceID), job.Args.AdAudienceID)
}
