package jobs

import (
	"context"
	"fmt"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
)

// SendBroadcastWorker is the fan-out phase: it runs the module's delivery sequence, so
// the send scales across workers instead of running
// the whole audience in one job under the default 1-minute JobTimeout.
type SendBroadcastWorker struct {
	river.WorkerDefaults[broadcasts.SendArgs]

	ent *ent.Unscoped
	del *broadcasts.Delivery
}

// NewSendBroadcastWorker builds the worker that plans a Broadcast's audience through del.
func NewSendBroadcastWorker(unscoped *ent.Unscoped, del *broadcasts.Delivery) *SendBroadcastWorker {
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
	s, err := broadcastScope(ctx, w.ent, job.Args.BroadcastID)
	if err != nil {
		return err
	}
	return riverResult(w.del.RunQueued(ctx, s, job.Args))
}

// SendRecipientWorker delivers one broadcast recipient. Each recipient is its
// own job with its own retry budget, so a slow or failing send never blocks the
// rest of the audience.
type SendRecipientWorker struct {
	river.WorkerDefaults[broadcasts.SendRecipientArgs]

	ent *ent.Unscoped
	del *broadcasts.Delivery
}

// NewSendRecipientWorker builds the worker that sends one Broadcast recipient through del.
func NewSendRecipientWorker(unscoped *ent.Unscoped, del *broadcasts.Delivery) *SendRecipientWorker {
	return &SendRecipientWorker{ent: unscoped, del: del}
}

// Work is the river adapter over the module's recipient job: it hands the module the attempt and
// turns the outcome into river's snooze or retry. On the last attempt a given-up recipient's
// failure is still returned, so river discards the job and the ErrorHandler logs it.
func (w *SendRecipientWorker) Work(ctx context.Context, job *river.Job[broadcasts.SendRecipientArgs]) error {
	s, err := recipientScope(ctx, w.ent, job.Args.RecipientID)
	if err != nil || s == nil {
		return err // no such recipient: erased with its Contact after the job was queued
	}
	return riverResult(w.del.DeliverRecipient(ctx, s, job.Args, attemptOf(job.JobRow)))
}

// broadcastScope reads the Workspace of the Broadcast row and scopes to it (the job entry point,
// ADR 0017); a Broadcast that no longer exists is an error.
func broadcastScope(ctx context.Context, unscoped *ent.Unscoped, broadcastID int64) (*ent.Scoped, error) {
	b, err := unscoped.Broadcast.Query().Where(broadcast.ID(broadcastID)).Select(broadcast.FieldWorkspaceID).Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("load broadcast %d: %w", broadcastID, err)
	}
	return unscoped.Scoped(b.WorkspaceID), nil
}

// recipientScope reads the Workspace of the recipient row and scopes to it (the job entry point,
// ADR 0017); the delivery reads the row again in that scope. It returns nil, nil for a recipient
// that no longer exists.
func recipientScope(ctx context.Context, unscoped *ent.Unscoped, recipientID int64) (*ent.Scoped, error) {
	rec, err := unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.ID(recipientID)).Select(broadcastrecipient.FieldWorkspaceID).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load recipient %d: %w", recipientID, err)
	}
	return unscoped.Scoped(rec.WorkspaceID), nil
}

// TopUpBroadcastsArgs is the periodic tick that fills the places of every sending account with
// recipient jobs (ADR 0397).
type TopUpBroadcastsArgs struct{}

func (TopUpBroadcastsArgs) Kind() string { return "broadcast_top_up" }

func (TopUpBroadcastsArgs) run(ctx context.Context, d Deps) error {
	return d.BroadcastDelivery.TopUp(ctx, d.Unscoped)
}
