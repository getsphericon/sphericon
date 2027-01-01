package outboundmessages

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/sendpolicy"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// inProgressWait is how soon a job looks again at a message whose claim another attempt holds: it is
// not a failure and not a hold, just a race to wait out.
const inProgressWait = 30 * time.Second

// giveUpTimeout bounds what an attempt whose own time is up still writes: its give-up, and what it
// undoes after a refusal. It is shorter than the margin a stopping job client leaves its cancelled jobs
// (jobs.StopTimeout).
const giveUpTimeout = 3 * time.Second

// outliving is ctx, or once ctx is over, one that outlives it for giveUpTimeout.
func outliving(ctx context.Context) (context.Context, context.CancelFunc) {
	if ctx.Err() == nil {
		return ctx, func() {}
	}
	return context.WithTimeout(context.WithoutCancel(ctx), giveUpTimeout)
}

// SendQueued is one attempt of a job whose whole work is the send of req. A Hold, a Deferral and a
// live claim of another attempt wait, spending no attempt; a decided message ends the job; any other
// failure spends the attempt, and the one no attempt follows gives the message up (MarkFailed).
func (m *Module) SendQueued(ctx context.Context, s *scoped.Scoped, req Request, attempt jobrun.Attempt) jobrun.Outcome {
	res, err := m.Send(ctx, s, req)
	if err != nil {
		return m.AfterFailure(ctx, FailedAttempt{Err: err, Attempt: attempt, OutcomeOf: FailureOutcome, GiveUp: func(ctx context.Context) error {
			_, gerr := m.MarkFailed(ctx, s, req.Key, err)
			return gerr
		}})
	}
	if res.SkippedReason == skipreason.ContactErased {
		return m.EndQueued(ctx, s, EndQueuedInput{Key: req.Key, Cause: ErrContactErased, Attempt: attempt})
	}
	return jobrun.Outcome{Wait: res.Retry(0, m.now()).After}
}

// EndQueuedInput names the message a job ends without sending it (EndQueued).
type EndQueuedInput struct {
	// Key is the Request key an earlier attempt claimed the message under.
	Key string
	// Cause is why it is not sent, kept as the message's failure.
	Cause   error
	Attempt jobrun.Attempt
}

// EndQueued is one attempt of such a job once its send is no longer to be made, its Contact erased for
// one: nothing is sent, and the message an earlier attempt left pending for a retry is given up
// (MarkFailed), since no other job settles it. A failure to do so is any other failed attempt's
// (AfterFailure).
func (m *Module) EndQueued(ctx context.Context, s *scoped.Scoped, in EndQueuedInput) jobrun.Outcome {
	end := func(ctx context.Context) error {
		_, err := m.MarkFailed(ctx, s, in.Key, in.Cause)
		return err
	}
	err := end(ctx)
	if err == nil {
		return jobrun.Outcome{}
	}
	return m.AfterFailure(ctx, FailedAttempt{Err: err, Attempt: in.Attempt, OutcomeOf: FailureOutcome, GiveUp: end})
}

// FailedAttempt is an attempt of a job that failed with Err, at a send or at a Step of an Automation.
type FailedAttempt struct {
	Err     error
	Attempt jobrun.Attempt
	// OutcomeOf reads an error as an Outcome: FailureOutcome, or a caller's own that also knows its waits.
	OutcomeOf func(error) jobrun.Outcome
	// GiveUp settles what the job leaves behind when no attempt follows. Its context is the attempt's, or
	// one of giveUpTimeout when the attempt's time is up.
	GiveUp func(context.Context) error
}

// AfterFailure is what a job does after the failed attempt f. An interrupted attempt
// (jobrun.Interrupted), one that a shutdown interrupts while it gives up too, is no failure: nothing
// is given up, its error is the Outcome's, and the queue puts the job back. An error
// that waits, or that another attempt follows, is its Outcome. After any other the work is given up.
// A give-up's own error is read with f.Err: one that meets a live claim (ErrInProgress) waits out the
// lease instead of ending the job, which would leave the message pending for good. One that failed
// spends the attempt, after a refusal too: the refusal is hidden from the job runner, which would end
// the job at once (ADR 0107) with nothing settled.
func (*Module) AfterFailure(ctx context.Context, f FailedAttempt) jobrun.Outcome {
	if interrupted, cause := jobrun.Interrupted(ctx, f.Err); interrupted {
		return jobrun.Outcome{Err: cause}
	}
	out := f.OutcomeOf(f.Err)
	if out.Err == nil || out.Wait > 0 || !f.Attempt.Final(f.Err) {
		return out
	}
	giveUpCtx, cancel := outliving(ctx)
	defer cancel()
	gerr := f.GiveUp(giveUpCtx)
	if gerr == nil {
		return out
	}
	if interrupted, cause := jobrun.Interrupted(ctx, gerr); interrupted {
		return jobrun.Outcome{Err: cause}
	}
	if waits := f.OutcomeOf(errors.Join(f.Err, gerr)); waits.Wait > 0 {
		return waits
	}
	return jobrun.Outcome{Err: fmt.Errorf("give up after %q: %w", f.Err.Error(), gerr)}
}

// FailureOutcome reads an error of a send: a live claim (ErrInProgress) waits, and any other error
// spends an attempt. A nil error is a job that is done.
func FailureOutcome(err error) jobrun.Outcome {
	if errors.Is(err, ErrInProgress) {
		return jobrun.Outcome{Err: err, Wait: inProgressWait}
	}
	return jobrun.Outcome{Err: err}
}

// Retry is the retry policy for this Result (sendpolicy.Deferral.Retry), asked at now. backlog is
// how many sends of the same source are awake and ahead of this one (0 for a source with no queue).
// The jitter of a Deferral is drawn here, the one place it is used. A Hold waits
// sendpolicy.HoldBackoff; every other Outcome is final.
func (r Result) Retry(backlog int, now time.Time) sendpolicy.Retry {
	switch r.Outcome {
	case Held:
		return sendpolicy.HoldRetry()
	case Deferral:
		return r.deferral().Retry(backlog, now, rand.Float64())
	default:
		return sendpolicy.Retry{}
	}
}

// Backlog is the largest backlog Retry tells apart (sendpolicy.Deferral.Backlog): zero when the
// backlog does not matter (a Hold, or a Deferral that names when it ends, wants a place or waits for nothing).
func (r Result) Backlog() int {
	if r.Outcome != Deferral {
		return 0
	}
	return r.deferral().Backlog()
}

// deferral is what the retry policy reads of a Deferral Result.
func (r Result) deferral() sendpolicy.Deferral {
	return sendpolicy.Deferral{Cause: r.Cause, Wait: r.Wait, Until: r.Until, NoPlace: r.NoPlace}
}
