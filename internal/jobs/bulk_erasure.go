package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bulkerasure"
	"github.com/getsphericon/sphericon/internal/jobs/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

// RunBulkErasureWorker works the next batch of a Bulk erasure.
type RunBulkErasureWorker struct {
	river.WorkerDefaults[bulkerasure.RunArgs]

	ent     *scoped.Unscoped
	erasure *contacterasure.UseCase
}

func NewRunBulkErasureWorker(unscoped *scoped.Unscoped, erasure *contacterasure.UseCase) *RunBulkErasureWorker {
	return &RunBulkErasureWorker{ent: unscoped, erasure: erasure}
}

func (w *RunBulkErasureWorker) Work(ctx context.Context, job *river.Job[bulkerasure.RunArgs]) error {
	return w.erasure.RunBulkErasure(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args)
}

// RecoverBulkErasuresArgs is the periodic check for a batch whose River job was discarded.
type RecoverBulkErasuresArgs struct{}

func (RecoverBulkErasuresArgs) Kind() string { return "segment_erasure_recover" }

func (RecoverBulkErasuresArgs) run(ctx context.Context, d *Deps) error {
	active, err := d.BulkErasure.ActiveEverywhere(ctx, d.Unscoped)
	if err != nil {
		return err
	}
	return jobextension.QueueEach(ctx, active, func(job *ent.SegmentErasure) river.JobArgs {
		return RecoverBulkErasureArgs{WorkspaceID: job.WorkspaceID, ErasureID: job.ID}
	})
}

// RecoverBulkErasureArgs checks one Workspace's unsettled Bulk erasure.
type RecoverBulkErasureArgs struct {
	jobkind.Workspace

	ErasureID int64 `json:"erasure_id"`
}

func (RecoverBulkErasureArgs) Kind() string { return "segment_erasure_recover_one" }

func (RecoverBulkErasureArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce()}
}

type RecoverBulkErasureWorker struct {
	river.WorkerDefaults[RecoverBulkErasureArgs]

	ent  *scoped.Unscoped
	bulk *bulkerasure.Module
}

func NewRecoverBulkErasureWorker(unscoped *scoped.Unscoped, bulk *bulkerasure.Module) *RecoverBulkErasureWorker {
	return &RecoverBulkErasureWorker{ent: unscoped, bulk: bulk}
}

func (w *RecoverBulkErasureWorker) Work(ctx context.Context, job *river.Job[RecoverBulkErasureArgs]) error {
	return w.bulk.Recover(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args.ErasureID)
}
