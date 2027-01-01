package jobs

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
)

// SendBroadcastWorker is the fan-out phase: it runs the module's delivery sequence, so
// the send scales across workers instead of running
// the whole audience in one job under the default 1-minute JobTimeout.
type SendBroadcastWorker struct {
	river.WorkerDefaults[broadcasts.SendArgs]

	ent *scoped.Unscoped
	del *broadcasts.Delivery
}

// NewSendBroadcastWorker builds the worker that plans a Broadcast's audience through del.
func NewSendBroadcastWorker(unscoped *scoped.Unscoped, del *broadcasts.Delivery) *SendBroadcastWorker {
	return &SendBroadcastWorker{ent: unscoped, del: del}
}

// Timeout gives the plan phase room to resolve a large audience and enqueue the
// first per-recipient jobs; the actual sending happens in those jobs, each bounded by
// the default per-job timeout.
func (w *SendBroadcastWorker) Timeout(*river.Job[broadcasts.SendArgs]) time.Duration {
	return 10 * time.Minute
}

// Work is the river adapter over the module's plan job: it keeps only the queue concerns, the
// snooze or retry the module's outcome asks for.
func (w *SendBroadcastWorker) Work(ctx context.Context, job *river.Job[broadcasts.SendArgs]) error {
	return riverResult(w.del.RunQueued(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args))
}

// SendRecipientWorker delivers one broadcast recipient. Each recipient is its
// own job with its own retry budget, so a slow or failing send never blocks the
// rest of the audience.
type SendRecipientWorker struct {
	river.WorkerDefaults[broadcasts.SendRecipientArgs]

	ent *scoped.Unscoped
	del *broadcasts.Delivery
}

// NewSendRecipientWorker builds the worker that sends one Broadcast recipient through del.
func NewSendRecipientWorker(unscoped *scoped.Unscoped, del *broadcasts.Delivery) *SendRecipientWorker {
	return &SendRecipientWorker{ent: unscoped, del: del}
}

// Work is the river adapter over the module's recipient job: it hands the module the attempt and
// turns the outcome into river's snooze or retry. On the last attempt a given-up recipient's
// failure is still returned, so river discards the job and the ErrorHandler logs it.
func (w *SendRecipientWorker) Work(ctx context.Context, job *river.Job[broadcasts.SendRecipientArgs]) error {
	return riverResult(w.del.DeliverRecipient(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args, attemptOf(job.JobRow)))
}

// TopUpBroadcastsArgs is the periodic tick that fills the places of every sending account with
// recipient jobs (ADR 0398).
type TopUpBroadcastsArgs struct{}

func (TopUpBroadcastsArgs) Kind() string { return "broadcast_top_up" }

func (TopUpBroadcastsArgs) run(ctx context.Context, d *Deps) error {
	return d.BroadcastDelivery.TopUp(ctx, d.Unscoped)
}

// PickWinnerWorker picks the Winner of a Split test whose window ended (ADR 0152).
type PickWinnerWorker struct {
	river.WorkerDefaults[broadcasts.PickWinnerArgs]

	ent *scoped.Unscoped
	mod *broadcasts.Module
}

// NewPickWinnerWorker builds the worker that picks a Winner through mod.
func NewPickWinnerWorker(unscoped *scoped.Unscoped, mod *broadcasts.Module) *PickWinnerWorker {
	return &PickWinnerWorker{ent: unscoped, mod: mod}
}

// Work hands the module the job and turns its outcome into river's snooze or retry.
func (w *PickWinnerWorker) Work(ctx context.Context, job *river.Job[broadcasts.PickWinnerArgs]) error {
	return riverResult(w.mod.RunPickWinner(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args))
}
