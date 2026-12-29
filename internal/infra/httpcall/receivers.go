package httpcall

import (
	"context"
	"errors"
	"maps"
	"sync"
	"time"

	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"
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

// Endpoint is the Webhook endpoint a delivery is called for, as read before the call (ADR 0418). The
// zero Endpoint is a call made for none: an HTTP step's and a Rule's HTTP Action's.
type Endpoint struct {
	// Generations is the health generation of each endpoint of the Workspace with the receiver's URL, by its
	// id, read at one moment: an enable and a new URL raise it. All of them come with each call, since a
	// pause is the receiver's, and an enable of one ends it for all.
	Generations map[int64]int64
	// PausedUntil and PausedStatus are the pause stored with the endpoint, and the status of the
	// answer that asked for it; zero when none is stored.
	PausedUntil  time.Time
	PausedStatus int
	// Ahead is a call a person asked for, a Redelivery. Held for a pause, it does not stand in line and
	// comes back when the pause ends, before the calls that do. Held for want of a worker, it stands in a
	// line of its own.
	Ahead bool
}

// HeldError is a call that was not made: its receiver is paused, or has all the workers it may take. The
// job comes back after Wait with no attempt spent.
type HeldError struct {
	Wait time.Duration
	// Refusal is the status and the Retry-After of the answer that paused the receiver, without its text,
	// which answered another call; a pause learned from a stored one has the status alone. It is nil for a
	// call held for want of a worker.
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

// Receivers holds back the calls of jobs to the receivers that ask for it (ADR 0416). A 429, or a 503
// with a Retry-After (webhook.PauseAsked, ADR 0418), pauses the receiver and not the one call, and one
// receiver takes at most half of a queue's workers. A Webhook delivery, its Redelivery, an HTTP step
// and a Rule's HTTP Action are called through it. A test delivery, which a person waits for, is not: it
// is neither held nor counted. The state is in the memory of
// the replica, as a Provider's breaker is (ADR 0351); a delivery brings the pause stored with its
// endpoint, so that the replica that heard no refusal holds it too (ADR 0418).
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
	// pausedUntil is when the pause ends, and refusal the last answer that asked for one.
	pausedUntil time.Time
	refusal     *webhook.DeliveryError
	// paused is the line of the calls held for the pause, busy of those held for want of a worker: they
	// do not stand behind a backlog that a pause left. ahead is that of the calls ahead among the busy ones,
	// which do not stand behind the others. In each, step is the time between two calls.
	paused, busy, ahead line
	step                time.Duration
	// generations is the newest health generation seen of each endpoint called here. A newer one ends
	// the pause: its owner started anew. ended counts the times one did.
	generations map[int64]int64
	ended       int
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
	return r.CallFor(ctx, to, Endpoint{}, send)
}

// CallFor is Call for a delivery to a Webhook endpoint: it first learns of the pause stored with it,
// and forgets the pause when the endpoint was enabled or given a new URL since.
func (r *Receivers) CallFor(ctx context.Context, to Receiver, endpoint Endpoint, send func(context.Context) error) error {
	of := poolOf(ctx)
	ended, held := r.admit(to, of, endpoint)
	if held != nil {
		return held
	}
	var err error
	defer func() { r.done(to, of, ended, err) }()
	err = send(ctx)
	return err
}

// admit takes a place for the call, and says how many times the receiver's pause was ended by then, or
// says when the call held instead comes back.
func (r *Receivers) admit(to Receiver, of pool, endpoint Endpoint) (ended int, held *HeldError) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now()
	r.sweep(now)
	c := r.known[to]
	if c == nil || c.idle(now) {
		// The generations outlive an idle time: an HTTP step brings none, and an enable during its call is
		// told by those seen before.
		seen := make(map[int64]int64)
		if c != nil {
			seen = c.generations
		}
		c = &receiver{calls: make(map[string]int), generations: seen, step: minStep, measuredAt: now}
		r.known[to] = c
	}
	c.learn(endpoint, now)
	if now.Before(c.pausedUntil) {
		back := c.pausedUntil
		if !endpoint.Ahead {
			back = c.paused.join(c.pausedUntil, c.step)
		}
		return 0, &HeldError{Wait: back.Sub(now), Refusal: c.refusal}
	}
	if of.workers > 0 && c.calls[of.queue] >= share(of.workers) {
		busy := &c.busy
		if endpoint.Ahead {
			busy = &c.ahead
		}
		return 0, &HeldError{Wait: busy.join(now, c.step).Sub(now)}
	}
	c.calls[of.queue]++
	return c.ended, nil
}

// learn takes in what the endpoint of a call says: a newer generation ends the pause, and the pause
// stored with it stands here too. An endpoint read before the newest generation seen says nothing.
func (c *receiver) learn(endpoint Endpoint, now time.Time) {
	anew := false
	for id, generation := range endpoint.Generations {
		seen, ok := c.generations[id]
		if generation < seen {
			return
		}
		anew = anew || ok && generation > seen
	}
	maps.Copy(c.generations, endpoint.Generations)
	if anew {
		c.pausedUntil, c.refusal, c.paused = time.Time{}, nil, line{}
		c.ended++
	}
	if endpoint.PausedUntil.After(now) && endpoint.PausedUntil.After(c.pausedUntil) {
		c.pausedUntil = endpoint.PausedUntil
		c.refusal = &webhook.DeliveryError{Kind: webhookerror.HTTPStatus, Status: endpoint.PausedStatus}
	}
}

// done gives the place back and reads how the call ended, which began when the pause had been ended
// that many times.
func (r *Receivers) done(to Receiver, of pool, ended int, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now()
	c := r.known[to]
	c.calls[of.queue]--
	if asked := webhook.PauseAsked(err); asked != nil {
		if c.ended != ended {
			return // the refusal of a call made before the pause was ended, whoever made it
		}
		// The calls already under way are refused with the first: they are one pause.
		if !now.Before(c.pausedUntil) {
			c.measure(now)
		}
		c.refusal = &webhook.DeliveryError{Kind: asked.Kind, Status: asked.Status, RetryAfter: asked.RetryAfter}
		if until := now.Add(webhook.HookSnooze(asked.RetryAfter, now)); until.After(c.pausedUntil) {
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
	return !now.Before(c.pausedUntil) && !now.Before(c.paused.last) && !now.Before(c.busy.last) && !now.Before(c.ahead.last)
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
