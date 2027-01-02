package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/jobs/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
)

// AttentionTickArgs queues an observation for each subscribing Workspace (ADR 0187).
type AttentionTickArgs struct{}

func (AttentionTickArgs) Kind() string { return "attention_tick" }

func (AttentionTickArgs) run(ctx context.Context, d *Deps) error {
	ids, err := d.Endpoints.AttentionDue(ctx, d.Unscoped)
	if err != nil {
		return err
	}
	return jobextension.QueueEach(ctx, ids, func(id int64) river.JobArgs { return ObserveAttentionArgs{WorkspaceID: id} })
}

// ObserveAttentionArgs compares one Workspace's blocked items with its last observation.
type ObserveAttentionArgs struct{ jobkind.Workspace }

func (ObserveAttentionArgs) Kind() string { return "observe_attention" }

type ObserveAttentionWorker struct {
	river.WorkerDefaults[ObserveAttentionArgs]

	client   *ent.Client
	observer *needsattentionreport.UseCase
}

func NewObserveAttentionWorker(client *ent.Client, observer *needsattentionreport.UseCase) *ObserveAttentionWorker {
	return &ObserveAttentionWorker{client: client, observer: observer}
}

func (w *ObserveAttentionWorker) Work(ctx context.Context, job *river.Job[ObserveAttentionArgs]) error {
	return w.observer.Observe(ctx, scoped.New(w.client, job.Args.WorkspaceID))
}
