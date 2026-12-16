package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/kernel/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

// RunSegmentErasureWorker processes the next persistent batch of a confirmed Segment Erasure.
type RunSegmentErasureWorker struct {
	river.WorkerDefaults[contacterasure.RunSegmentErasureArgs]

	ent     *ent.Unscoped
	erasure *contacterasure.UseCase
}

func NewRunSegmentErasureWorker(unscoped *ent.Unscoped, erasure *contacterasure.UseCase) *RunSegmentErasureWorker {
	return &RunSegmentErasureWorker{ent: unscoped, erasure: erasure}
}

func (w *RunSegmentErasureWorker) Work(ctx context.Context, job *river.Job[contacterasure.RunSegmentErasureArgs]) error {
	return w.erasure.RunSegmentErasureBatch(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args)
}

// RecoverSegmentErasuresArgs is the periodic check for a batch whose River job was discarded.
type RecoverSegmentErasuresArgs struct{}

func (RecoverSegmentErasuresArgs) Kind() string { return "segment_erasure_recover" }

type RecoverSegmentErasuresWorker struct {
	river.WorkerDefaults[RecoverSegmentErasuresArgs]

	ent      *ent.Unscoped
	segments *segments.Module
}

func NewRecoverSegmentErasuresWorker(unscoped *ent.Unscoped, catalogue *segments.Module) *RecoverSegmentErasuresWorker {
	return &RecoverSegmentErasuresWorker{ent: unscoped, segments: catalogue}
}

func (w *RecoverSegmentErasuresWorker) Work(ctx context.Context, _ *river.Job[RecoverSegmentErasuresArgs]) error {
	active, err := w.segments.ActiveErasures(ctx, w.ent)
	if err != nil {
		return err
	}
	return jobextension.QueueEach(ctx, active, func(job *ent.SegmentErasure) river.JobArgs {
		return RecoverSegmentErasureArgs{WorkspaceID: job.WorkspaceID, ErasureID: job.ID}
	})
}

// RecoverSegmentErasureArgs checks one Workspace's unsettled Erasure.
type RecoverSegmentErasureArgs struct {
	jobkind.Workspace

	ErasureID int64 `json:"erasure_id"`
}

func (RecoverSegmentErasureArgs) Kind() string { return "segment_erasure_recover_one" }

func (RecoverSegmentErasureArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce()}
}

type RecoverSegmentErasureWorker struct {
	river.WorkerDefaults[RecoverSegmentErasureArgs]

	ent     *ent.Unscoped
	erasure *contacterasure.UseCase
}

func NewRecoverSegmentErasureWorker(unscoped *ent.Unscoped, erasure *contacterasure.UseCase) *RecoverSegmentErasureWorker {
	return &RecoverSegmentErasureWorker{ent: unscoped, erasure: erasure}
}

func (w *RecoverSegmentErasureWorker) Work(ctx context.Context, job *river.Job[RecoverSegmentErasureArgs]) error {
	return w.erasure.RecoverSegmentErasure(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args.ErasureID)
}
