package ratelimit

import (
	"context"
	"sync"
	"time"
)

// PolicyBackfill is the cap on the batches of history a Workspace runs at once (ADR 0413).
const PolicyBackfill = "backfill"

// backfillWait is the Retry-After of a batch refused because another one runs. Nothing tells when
// that one ends, so the wait is short and fixed.
const backfillWait = 5 * time.Second

// BackfillBusyError refuses a batch of history because as many of its Workspace run as may at once.
// It is counted and logged; it has no quota over a window, so no RateLimit header speaks of it.
type BackfillBusyError struct {
	// Limit is how many run at once.
	Limit int
	// Wait is when to send the request again.
	Wait time.Duration
}

func (e *BackfillBusyError) Error() string { return "too many batches of history running" }

// concurrency counts, for each Workspace, what runs now, in this process's memory: each replica
// counts its own (ADR 0025). The zero limit allows everything.
type concurrency struct {
	limit int

	mu      sync.Mutex
	running map[int64]int
}

// take takes one of id's places, and reports whether there was one; release frees it.
func (c *concurrency) take(id int64) (release func(), ok bool) {
	if c.limit <= 0 {
		return func() {}, true
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.running[id] >= c.limit {
		return nil, false
	}
	c.running[id]++
	return func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.running[id]--
		if c.running[id] == 0 {
			delete(c.running, id)
		}
	}, true
}

// StartBackfill takes a place of the Workspace for a batch of history. The caller calls done when
// the batch ends, however it ends. While every place is taken it is a *BackfillBusyError. A nil Exchange
// allows everything.
func (e *Exchange) StartBackfill(ctx context.Context, workspaceID int64) (done func(), err error) {
	if e == nil {
		return func() {}, nil
	}
	done, ok := e.limiter.backfills.take(workspaceID)
	if !ok {
		rejected(ctx, PolicyBackfill)
		return nil, &BackfillBusyError{Limit: e.limiter.backfills.limit, Wait: backfillWait}
	}
	return done, nil
}
