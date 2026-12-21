package jobs

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/kernel/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// SendRecipientArgs is one per-recipient send. BroadcastID names the recipient's Broadcast in the
// job's args; the delivery reads the Broadcast off the recipient row.
type SendRecipientArgs struct {
	jobkind.Workspace

	RecipientID int64 `json:"recipient_id"`
	BroadcastID int64 `json:"broadcast_id"`
	// Resumed marks a job queued by the wake of a Continue (ADR 0269). The jobs queued before the hold
	// were snoozed by it, and a job with the same args is not queued twice, so the wake's own carry
	// this to be queued and run at once; the snoozed ones find the recipient decided and end.
	Resumed bool `json:"resumed,omitempty"`
}

func (SendRecipientArgs) Kind() string { return "send_broadcast_recipient" }

// InsertOpts puts a recipient's send in the broadcasts queue with broadcasts.RecipientAttempts.
// It is unique by args: a plan job retried after inserting some chunks plans the same recipients
// again, and river refuses a second job with the same args while the first is in any state but
// cancelled or discarded, so each recipient keeps one job.
func (SendRecipientArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue:       broadcasts.Queue,
		MaxAttempts: broadcasts.RecipientAttempts,
		UniqueOpts:  river.UniqueOpts{ByArgs: true},
	}
}

// SendBroadcastWorker is the fan-out phase: it runs the module's delivery sequence, whose
// scheduler is the river one (RecipientJobs), so the send scales across workers instead of running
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
// per-recipient jobs; the actual sending happens in those jobs, each bounded by
// the default per-job timeout.
func (w *SendBroadcastWorker) Timeout(*river.Job[broadcasts.SendArgs]) time.Duration {
	return 10 * time.Minute
}

// Work is the river adapter over the module's plan job: it keeps only the queue concerns, the
// schedule of the recipient jobs and the snooze or retry the module's outcome asks for.
func (w *SendBroadcastWorker) Work(ctx context.Context, job *river.Job[broadcasts.SendArgs]) error {
	s, err := broadcastScope(ctx, w.ent, job.Args.BroadcastID)
	if err != nil {
		return err
	}
	return riverResult(w.del.RunQueued(ctx, s, job.Args))
}

// RecipientJobs is the river adapter of the Broadcast delivery's scheduling seam
// (broadcasts.Scheduler): one recipient job per send, scheduled at its time and named by the
// Broadcast's Workspace, inserted by the client of the plan job it runs in, which river puts in the
// job's context. The wiring builds the delivery over it.
type RecipientJobs struct{}

// Schedule inserts the recipient jobs of the sends. Outside a job's context there is no client to
// insert them with.
func (RecipientJobs) Schedule(ctx context.Context, workspaceID, broadcastID int64, sends []broadcasts.Send) error {
	rc, err := river.ClientFromContextSafely[*sql.Tx](ctx)
	if err != nil {
		return fmt.Errorf("schedule the sends of broadcast %d: %w", broadcastID, err)
	}
	return RecipientQueue{Client: rc}.Schedule(ctx, workspaceID, broadcastID, sends)
}

// RecipientQueue schedules sends on an explicit River client outside a worker context.
type RecipientQueue struct{ Client *river.Client[*sql.Tx] }

// Schedule inserts a job for every recipient, preserving the plan's due moments.
func (q RecipientQueue) Schedule(ctx context.Context, workspaceID, broadcastID int64, sends []broadcasts.Send) error {
	params := make([]river.InsertManyParams, len(sends))
	for i, send := range sends {
		// A zero At is no schedule: river runs the job at once.
		params[i] = river.InsertManyParams{
			Args:       SendRecipientArgs{WorkspaceID: workspaceID, RecipientID: send.RecipientID, BroadcastID: broadcastID, Resumed: send.Resumed},
			InsertOpts: &river.InsertOpts{ScheduledAt: send.At},
		}
	}
	return jobextension.InsertMany(ctx, q.Client, params)
}

// SendRecipientWorker delivers one broadcast recipient. Each recipient is its
// own job with its own retry budget, so a slow or failing send never blocks the
// rest of the audience.
type SendRecipientWorker struct {
	river.WorkerDefaults[SendRecipientArgs]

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
func (w *SendRecipientWorker) Work(ctx context.Context, job *river.Job[SendRecipientArgs]) error {
	s, err := recipientScope(ctx, w.ent, job.Args.RecipientID)
	if err != nil || s == nil {
		return err // no such recipient: erased with its Contact after the job was queued
	}
	return riverResult(w.del.DeliverRecipient(ctx, s, job.Args.RecipientID, attemptOf(job.JobRow)))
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
