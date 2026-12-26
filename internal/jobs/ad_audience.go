package jobs

import (
	"context"
	"database/sql"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/adaudiences"
	"github.com/getsphericon/sphericon/internal/kernel/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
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

	unscoped  *ent.Unscoped
	audiences *adaudiences.Module
	now       func() time.Time
}

func NewSweepAdAudiencesWorker(unscoped *ent.Unscoped, audiences *adaudiences.Module, now func() time.Time) *SweepAdAudiencesWorker {
	return &SweepAdAudiencesWorker{unscoped: unscoped, audiences: audiences, now: now}
}

func (w *SweepAdAudiencesWorker) Work(ctx context.Context, _ *river.Job[SweepAdAudiencesArgs]) error {
	due, err := w.audiences.Due(ctx, w.unscoped)
	if err != nil || len(due) == 0 {
		return err
	}
	params := make([]river.InsertManyParams, len(due))
	for i, audience := range due {
		params[i] = river.InsertManyParams{Args: adaudiences.SyncArgs{
			Workspace: jobkind.Workspace{WorkspaceID: audience.WorkspaceID}, AdAudienceID: audience.AdAudienceID,
		}}
		if i > 0 {
			at := w.now().Add(adAudienceSweep * time.Duration(i) / time.Duration(len(due)))
			params[i].InsertOpts = &river.InsertOpts{ScheduledAt: at}
		}
	}
	return jobextension.InsertMany(ctx, river.ClientFromContext[*sql.Tx](ctx), params)
}

type SyncAdAudienceWorker struct {
	river.WorkerDefaults[adaudiences.SyncArgs]

	unscoped  *ent.Unscoped
	audiences *adaudiences.Module
}

func NewSyncAdAudienceWorker(unscoped *ent.Unscoped, audiences *adaudiences.Module) *SyncAdAudienceWorker {
	return &SyncAdAudienceWorker{unscoped: unscoped, audiences: audiences}
}

// Timeout leaves a list the whole time its call may take.
func (*SyncAdAudienceWorker) Timeout(*river.Job[adaudiences.SyncArgs]) time.Duration {
	return adaudiences.SyncTimeout
}

func (w *SyncAdAudienceWorker) Work(ctx context.Context, job *river.Job[adaudiences.SyncArgs]) error {
	return w.audiences.Sync(ctx, w.unscoped.Scoped(job.Args.WorkspaceID), job.Args.AdAudienceID)
}
