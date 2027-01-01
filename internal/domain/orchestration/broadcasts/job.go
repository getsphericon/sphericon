package broadcasts

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/sendpolicy"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// RunQueued runs a queued plan job: the delivery sequence of a Broadcast that was claimed for the
// job (Send or Schedule). Its plan may not claim a draft, so a Broadcast unscheduled since the job
// was queued stays one. A wake of a Continue (args.Resume) or of a pick (args.Release) plans nothing: it
// schedules the sends of the Recipients the Broadcast has. A delayed job whose schedule was superseded, and a stale job, whose
// Broadcast is past its plan or back in draft, are done with nothing planned.
func (d *Delivery) RunQueued(ctx context.Context, s *scoped.Scoped, args SendArgs) jobrun.Outcome {
	c := change{trigger: triggerResume}
	if args.ScheduledAt != nil {
		// Postgres keeps microseconds; the job payload keeps nanoseconds.
		at := args.ScheduledAt.Truncate(time.Microsecond)
		c.scheduledAt = &at
	}
	var err error
	switch {
	case args.Resume:
		err = d.resume(ctx, s, args.BroadcastID)
	case args.Release:
		err = d.release(ctx, s, args.BroadcastID)
	default:
		err = d.run(ctx, s, args.BroadcastID, c)
	}
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return jobrun.Outcome{} // stale: unscheduled, sent or failed since the job was queued
	}
	_, err = jobrun.Interrupted(ctx, err)
	return outcomeOf(err)
}

// DeliverRecipient runs one attempt at a recipient's send job, and then queues what its account has
// places for: the job that ends gives its place to the next (ADR 0398). A fill that fails changes
// nothing of the attempt's outcome: the top-up fills the place.
func (d *Delivery) DeliverRecipient(ctx context.Context, s *scoped.Scoped, args SendRecipientArgs, attempt jobrun.Attempt) jobrun.Outcome {
	out := d.attempt(ctx, s, args.RecipientID, attempt)
	if interrupted, cause := jobrun.Interrupted(ctx, out.Err); interrupted {
		return jobrun.Outcome{Err: cause}
	}
	if err := d.Fill(ctx, s, args.BroadcastID); err != nil {
		slog.WarnContext(ctx, "broadcast places not filled", "error", err, "broadcast_id", args.BroadcastID)
	}
	return out
}

// attempt is one attempt at the send. A failed send spends the attempt,
// and on the last one the recipient is given up so the Broadcast can settle instead of hanging in
// sending. A refusal (validation.IsRefusal) is given up at once: every attempt gets the same answer,
// and the job runner ends the job with it (ADR 0107). A recipient whose claim another attempt still
// holds is not given up: that attempt may yet reach the provider, so the job waits out the lease and
// gives up then.
func (d *Delivery) attempt(ctx context.Context, s *scoped.Scoped, recipientID int64, attempt jobrun.Attempt) jobrun.Outcome {
	err := d.SendRecipient(ctx, s, recipientID)
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return jobrun.Outcome{} // decided meanwhile: a stale job
	}
	return d.out.AfterFailure(ctx, outboundmessages.FailedAttempt{
		Err: err, Attempt: attempt, OutcomeOf: outcomeOf,
		GiveUp: func(ctx context.Context) error { return d.giveUp(ctx, s, recipientID, err) },
	})
}

// outcomeOf reads an error of the delivery: a hold or a Deferral of the Broadcast's own waits the time
// it asks for, and any other error is Outbound send's to read (outboundmessages.FailureOutcome).
func outcomeOf(err error) jobrun.Outcome {
	if _, held := errors.AsType[*HeldError](err); held {
		return jobrun.Outcome{Err: err, Wait: sendpolicy.HoldRetry().After}
	}
	if deferred, ok := errors.AsType[*DeferredError](err); ok {
		if deferred.Released {
			return jobrun.Outcome{}
		}
		return jobrun.Outcome{Err: err, Wait: deferred.Delay}
	}
	return outboundmessages.FailureOutcome(err)
}
