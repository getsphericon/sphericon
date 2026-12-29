package httpcall

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/getsphericon/sphericon/internal/infra/webhook"
)

const (
	// wakesPerCall is how many held calls come back for each call the receiver took of late: enough to
	// use up what it allows soon after a pause ends, and few enough to leave the workers to others.
	wakesPerCall = 8
	// minStep and maxStep bound the time between two held calls of one receiver. Until the receiver's
	// pace is known they come back minStep apart.
	minStep = 20 * time.Millisecond
	maxStep = 10 * time.Second
	// longestLine is how long after its start the last call of a line comes back at most. The calls a
	// longer line would hold share its second half.
	longestLine = time.Hour
	// paceWindow is how long a receiver that refuses nothing is watched before its pace is read again.
	paceWindow = 10 * time.Second
	// sweepEvery is how often the receivers with nothing left to remember are forgotten.
	sweepEvery = time.Minute
)

// Receiver is where a call goes: one Workspace's calls to one URL. A refusal of one Workspace's calls
// says nothing about another's, even to the same host.
type Receiver struct {
	WorkspaceID int64
	URL         string
}

// HeldError is a call that was not made: its receiver is paused, or has all the workers it may take. The
// job comes back after Wait with no attempt spent.
type HeldError struct {
	Wait time.Duration
	// Refusal is the status and the Retry-After of the 429 that paused the receiver, without its text,
	// which answered another call. It is nil for a call held for want of a worker.
	Refusal *webhook.DeliveryError
}

func (e *HeldError) Error() string {
	if e.Refusal != nil {
		return "the receiver is paused: " + e.Refusal.Error()
	}
	return "the receiver has as many calls at once as it may take"
}

// Unwrap is the refusal, so that a call given up while it was held fails for it.
func (e *HeldError) Unwrap() error {
	if e.Refusal == nil {
		return nil
	}
	return e.Refusal
}

// Receivers holds back the calls of jobs to the receivers that ask for it (ADR 0416). A 429 pauses the
// receiver and not the one call, and one receiver takes at most half of a queue's workers. A Webhook
// delivery, an HTTP step and a Rule's HTTP Action are called through it. A test delivery and a Redelivery,
// which a person asked for, are not: they are neither held nor counted. The state is in the memory of
// the replica, as a Provider's breaker is (ADR 0351).
type Receivers struct {
	now func() time.Time

	mu    sync.Mutex
	known map[Receiver]*receiver
	swept time.Time
}

// NewReceivers builds the gate; now is the Instance clock.
func NewReceivers(now func() time.Time) *Receivers {
	return &Receivers{now: now, known: make(map[Receiver]*receiver)}
}

type receiver struct {
	// calls counts the calls under way by the queue whose workers make them.
	calls map[string]int
	// pausedUntil is when the pause of the last 429 ends, and refusal that answer.
	pausedUntil time.Time
	refusal     *webhook.DeliveryError
	// paused is the line of the calls held for the pause, busy of those held for want of a worker: they
	// do not stand behind a backlog that a pause left. In both, step is the time between two calls.
	paused, busy line
	step         time.Duration
	// taken counts the calls the receiver took since measuredAt, from which step is worked out.
	taken      int
	measuredAt time.Time
}

// line is held calls that come back one after another.
type line struct {
	// end is where the next call stands. last is when the last one comes back, which is later than end in
	// a line that was folded.
	end, last time.Time
}

// join puts a call at the end of the line, which starts at from, and says when it comes back. The calls
// so return at a rate that does not grow with how many are held, until the line is longestLine long.
func (l *line) join(from time.Time, step time.Duration) time.Time {
	if l.end.Before(from) {
		l.end = from
	}
	l.end = l.end.Add(step)
	if l.end.Sub(from) > longestLine {
		l.end = from.Add(longestLine / 2)
	}
	if l.end.After(l.last) {
		l.last = l.end
	}
	return l.end
}

// Call makes one call of a job to the receiver, or returns a *HeldError and leaves send alone. It
// returns the error of send as it is, and learns from it.
func (r *Receivers) Call(ctx context.Context, to Receiver, send func(context.Context) error) error {
	of := poolOf(ctx)
	if held := r.admit(to, of); held != nil {
		return held
	}
	var err error
	defer func() { r.done(to, of, err) }()
	err = send(ctx)
	return err
}

// admit takes a place for the call, or says when the call held instead comes back.
func (r *Receivers) admit(to Receiver, of pool) *HeldError {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now()
	r.sweep(now)
	c := r.known[to]
	if c == nil || c.idle(now) {
		c = &receiver{calls: make(map[string]int), step: minStep, measuredAt: now}
		r.known[to] = c
	}
	if now.Before(c.pausedUntil) {
		return &HeldError{Wait: c.paused.join(c.pausedUntil, c.step).Sub(now), Refusal: c.refusal}
	}
	if of.workers > 0 && c.calls[of.queue] >= share(of.workers) {
		return &HeldError{Wait: c.busy.join(now, c.step).Sub(now)}
	}
	c.calls[of.queue]++
	return nil
}

// done gives the place back and reads how the call ended.
func (r *Receivers) done(to Receiver, of pool, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now()
	c := r.known[to]
	c.calls[of.queue]--
	if limited := webhook.RateLimited(err); limited != nil {
		// The calls already under way are refused with the first: they are one pause.
		if !now.Before(c.pausedUntil) {
			c.measure(now)
		}
		c.refusal = &webhook.DeliveryError{Kind: limited.Kind, Status: limited.Status, RetryAfter: limited.RetryAfter}
		if until := now.Add(webhook.HookSnooze(limited.RetryAfter, now)); until.After(c.pausedUntil) {
			c.pausedUntil = until
		}
		return
	}
	if _, answered := errors.AsType[*webhook.DeliveryError](err); err != nil && !answered {
		return // an error of ours, which says nothing of the receiver
	}
	c.taken++
	if now.Sub(c.measuredAt) >= paceWindow && now.Sub(c.pausedUntil) >= paceWindow {
		c.measure(now)
	}
}

// sweep forgets the idle receivers. r.mu is held.
func (r *Receivers) sweep(now time.Time) {
	if now.Sub(r.swept) < sweepEvery {
		return
	}
	r.swept = now
	for to, c := range r.known {
		if c.idle(now) {
			delete(r.known, to)
		}
	}
}

// idle is whether nothing is left to remember: no call under way, no pause and no held call to come.
func (c *receiver) idle(now time.Time) bool {
	for _, calls := range c.calls {
		if calls > 0 {
			return false
		}
	}
	return !now.Before(c.pausedUntil) && !now.Before(c.paused.last) && !now.Before(c.busy.last)
}

// measure works the step out from the calls taken since the last measure, a pause between them
// included, and starts to count anew.
func (c *receiver) measure(now time.Time) {
	perCall := now.Sub(c.measuredAt) / time.Duration(max(c.taken, 1))
	c.step = min(max(perCall/wakesPerCall, minStep), maxStep)
	c.taken, c.measuredAt = 0, now
}

// share is how many of a queue's workers one receiver takes: half of them, rounded up.
func share(workers int) int { return (workers + 1) / 2 }

// pool is the workers of one queue; the zero pool, of a call no worker makes, has no share.
type pool struct {
	queue   string
	workers int
}

type poolKey struct{}

// InWorkers marks ctx as the work of one of the workers of queue, of which there are workers.
func InWorkers(ctx context.Context, queue string, workers int) context.Context {
	return context.WithValue(ctx, poolKey{}, pool{queue: queue, workers: workers})
}

func poolOf(ctx context.Context) pool {
	of, _ := ctx.Value(poolKey{}).(pool)
	return of
}
