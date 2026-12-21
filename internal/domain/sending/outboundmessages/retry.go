package outboundmessages

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/sendpolicy"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
)

// inProgressWait is how soon a job looks again at a message whose claim another attempt holds: it is
// not a failure and not a hold, just a race to wait out.
const inProgressWait = 30 * time.Second

// SendQueued is one attempt of a job whose whole work is the send of req. A Hold, a Deferral and a
// live claim of another attempt wait, spending no attempt; a decided message ends the job; any other
// failure spends the attempt, and the one no attempt follows gives the message up (MarkFailed).
func (m *Module) SendQueued(ctx context.Context, s *ent.Scoped, req Request, attempt jobrun.Attempt) jobrun.Outcome {
	res, err := m.Send(ctx, s, req)
	if err != nil {
		return AfterFailure(err, attempt, FailureOutcome, func() error { return m.MarkFailed(ctx, s, req.Key, err) })
	}
	return jobrun.Outcome{Wait: res.Retry(0, m.now()).After}
}

// AfterFailure is what a job does after an attempt at a send that failed with err. outcomeOf reads an
// error as an Outcome: FailureOutcome, or a caller's own that also knows its waits. An error that
// waits, or that another attempt follows, is that Outcome. After any other the send is given up with
// giveUp, whose own error is read with err: a give-up that meets a live claim (ErrInProgress) waits
// out the lease instead of ending the job, which would leave the message pending for good.
func AfterFailure(err error, attempt jobrun.Attempt, outcomeOf func(error) jobrun.Outcome, giveUp func() error) jobrun.Outcome {
	out := outcomeOf(err)
	if out.Err == nil || out.Wait > 0 || !attempt.Final(err) {
		return out
	}
	if gerr := giveUp(); gerr != nil {
		return outcomeOf(errors.Join(err, gerr))
	}
	return out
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
// backlog does not matter (a Hold, or a Deferral that names when it ends or waits for nothing).
func (r Result) Backlog() int {
	if r.Outcome != Deferral {
		return 0
	}
	return r.deferral().Backlog()
}

// deferral is what the retry policy reads of a Deferral Result.
func (r Result) deferral() sendpolicy.Deferral {
	return sendpolicy.Deferral{Cause: r.Cause, Wait: r.Wait, Until: r.Until}
}
