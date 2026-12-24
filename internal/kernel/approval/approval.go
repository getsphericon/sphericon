// Package approval carries, on a context, that a write may need a person's Approval (ADR 0365). An
// operation that sends only in some cases (the edit of a Template a Transactional send uses) is known
// to need one by the module that owns the case, so the surface that can ask a person holds the write
// and the module says when it needs them. A context nobody holds needs no Approval.
package approval

import (
	"context"
	"sync/atomic"
)

type holdKey struct{}

// Hold is one write held for a person's Approval.
type Hold struct{ needed atomic.Bool }

// Held is ctx with the write held: the module that owns it refuses it when it needs an Approval.
func Held(ctx context.Context) (context.Context, *Hold) {
	hold := &Hold{}
	return context.WithValue(ctx, holdKey{}, hold), hold
}

// Needed reports whether the module refused the held write for want of an Approval.
func (h *Hold) Needed() bool { return h.needed.Load() }

// Need reports whether the write made in ctx is held, and records on its Hold that it needs an
// Approval. The caller refuses the write when it is.
func Need(ctx context.Context) bool {
	hold, ok := ctx.Value(holdKey{}).(*Hold)
	if !ok {
		return false
	}
	hold.needed.Store(true)
	return true
}
