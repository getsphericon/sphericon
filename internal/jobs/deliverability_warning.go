package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/internal/kernel/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/usecase/deliverabilitywarning"
)

// DeliverabilityWarningArgs is the tick of the deliverability warning (ADR 0273), every
// deliverabilitywarning.Interval.
type DeliverabilityWarningArgs struct{}

func (DeliverabilityWarningArgs) Kind() string { return "deliverability_warning" }

// DeliverabilityWarningWorker fans the tick out into one WorkspaceDeliverabilityWarning job per
// Workspace the warning has to look at (ADR 0144).
type DeliverabilityWarningWorker struct {
	river.WorkerDefaults[DeliverabilityWarningArgs]

	warnings *deliverabilitywarning.UseCase
}

// NewDeliverabilityWarningWorker builds the tick over the use case.
func NewDeliverabilityWarningWorker(warnings *deliverabilitywarning.UseCase) *DeliverabilityWarningWorker {
	return &DeliverabilityWarningWorker{warnings: warnings}
}

func (w *DeliverabilityWarningWorker) Work(ctx context.Context, _ *river.Job[DeliverabilityWarningArgs]) error {
	due, err := w.warnings.Due(ctx)
	if err != nil {
		return err
	}
	return jobextension.QueueEach(ctx, due, func(ws int64) river.JobArgs {
		return WorkspaceDeliverabilityWarningArgs{WorkspaceID: ws}
	})
}

// WorkspaceDeliverabilityWarningArgs is the judgement of one Workspace's warning.
type WorkspaceDeliverabilityWarningArgs struct {
	jobkind.Workspace
}

func (WorkspaceDeliverabilityWarningArgs) Kind() string { return "deliverability_warning_workspace" }

// InsertOpts queues one judgement of a Workspace at a time (jobkind.QueuedOnce): a tick that comes
// round while the last one waits or retries queues none.
func (WorkspaceDeliverabilityWarningArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce()}
}

// WorkspaceDeliverabilityWarningWorker judges one Workspace (deliverabilitywarning.UseCase.Judge).
type WorkspaceDeliverabilityWarningWorker struct {
	river.WorkerDefaults[WorkspaceDeliverabilityWarningArgs]

	warnings *deliverabilitywarning.UseCase
}

// NewWorkspaceDeliverabilityWarningWorker builds the worker over the use case.
func NewWorkspaceDeliverabilityWarningWorker(warnings *deliverabilitywarning.UseCase) *WorkspaceDeliverabilityWarningWorker {
	return &WorkspaceDeliverabilityWarningWorker{warnings: warnings}
}

func (w *WorkspaceDeliverabilityWarningWorker) Work(ctx context.Context, job *river.Job[WorkspaceDeliverabilityWarningArgs]) error {
	_, err := w.warnings.Judge(ctx, job.Args.WorkspaceID)
	return err
}
