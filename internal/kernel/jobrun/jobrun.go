// Package jobrun is one run of a queued job as the core sees it, without the queue (ADR 0111):
// the attempt a module is handed and the outcome it hands back. The job runner builds the Attempt
// from its job and turns the Outcome into its own snooze, cancel or retry; a domain module decides
// the outcome and never names the queue.
package jobrun

import (
	"context"
	"errors"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Attempt is the queue's count of a job's runs: Number is this one, from 1, and Limit the last.
// CreatedAt is when the job was first queued, which a wait bounded since then reads (a call the
// receiver keeps rate-limiting, httpcall.Policy). A runner with no retries runs every job once, as
// its last attempt: Attempt{Number: 1, Limit: 1}.
type Attempt struct {
	Number    int
	Limit     int
	CreatedAt time.Time
}

// Last reports whether no attempt follows this one, so that a failure of it is final.
func (a Attempt) Last() bool { return a.Number >= a.Limit }

// Final reports whether no attempt follows one that failed with err: the last one, or one refused
// by a module (validation.IsRefusal), which the job runner ends at once (ADR 0107). A module that
// settles a record when its job gives up settles it on Final, so no refusal leaves it pending.
func (a Attempt) Final(err error) bool { return a.Last() || validation.IsRefusal(err) }

// Outcome is what one run of a job comes to. The zero Outcome is a job that is done: its work is
// recorded, there was nothing left to do, or the job was stale.
type Outcome struct {
	// Err is why the job is not done. With Wait or Yield it is the reason to wait, and spends
	// nothing; with Cancel it is ignored; otherwise it spends an attempt, and the queue retries it
	// until the last.
	Err error
	// Cancel ends the job for good with its reason, spending no further attempt: a call given up
	// whose result is already recorded.
	Cancel error
	// Wait, when positive, runs the job again after it without spending an attempt: the source is
	// held, a send limit is spent, another attempt holds a live claim or the receiver asked to wait.
	Wait time.Duration
	// Yield runs the job again at once without spending an attempt: the run used up its time and
	// goes on in the next one. An interruption is no yield (Interrupted).
	Yield bool
}

// Interrupted tells an interruption from a failure: a run that ended with err after its ctx was
// cancelled, as a stopping client cancels it. It returns true and err joined with that cancellation,
// since an interrupted transaction may report only that it is done; the queue then puts the job back
// with no attempt spent. A module counts no failure and gives nothing up on such a run. Any other
// err, that of a run that ran out of time included, it returns as it is, after false.
func Interrupted(ctx context.Context, err error) (bool, error) {
	cause := ctx.Err()
	if err == nil || !errors.Is(cause, context.Canceled) {
		return false, err
	}
	if errors.Is(err, context.Canceled) {
		return true, err
	}
	return true, errors.Join(err, cause)
}
