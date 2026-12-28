package providerexecutor

import (
	"context"
	"sync"
)

// Heard is what the calls made under Listen said of their account. The breakers know an account by
// its credentials and no Connection, so the caller, who knows whose account it is, is the one to
// store what was heard (ADR 0327).
type Heard struct {
	mu                       sync.Mutex
	answered, silent, paused bool
	unreached                bool
}

type heardKey struct{}

// Listen returns ctx under which the calls of a Router record what they heard into the Heard.
func Listen(ctx context.Context) (context.Context, *Heard) {
	h := &Heard{}
	return context.WithValue(ctx, heardKey{}, h), h
}

// Answered is that the service answered a call.
func (h *Heard) Answered() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.answered
}

// Silent is that the service did not answer a call, or that the account's calls are paused because
// it did not. An executor that could not be reached says neither.
func (h *Heard) Silent() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.silent
}

// Paused is that the account's calls are paused because the service did not answer.
func (h *Heard) Paused() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.paused
}

// Unreached is that the executor of a call could not be reached, or that the account's calls are
// paused because it could not.
func (h *Heard) Unreached() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.unreached
}

// heardOf is the Heard of ctx, nil when nobody listens.
func heardOf(ctx context.Context) *Heard {
	h, _ := ctx.Value(heardKey{}).(*Heard)
	return h
}

func (h *Heard) pause() {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.silent, h.paused = true, true
}

func (h *Heard) miss() {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.unreached = true
}

func (h *Heard) call(said verdict, paused bool) {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	switch said {
	case answered:
		h.answered = true
	case failed:
		h.silent = true
		h.paused = h.paused || paused
	case unreached:
		h.unreached = true
	case unknown:
	}
}
