// Package retryable lets a module say that the answer to a request would be different on a retry (a
// Hold that lifts, ADR 0245), so a middleware that keeps answers under an Idempotency-Key (ADR
// 0222) does not keep it. The module marks its error, and the rendering of a batch's item marks one
// that failed with a 5xx (internal/api/problem/external); no handler knows about keys or holds.
package retryable

import (
	"context"
	"errors"
	"sync/atomic"
)

type marked struct{ error }

func (e marked) Unwrap() error { return e.error }

// Mark is err made one a retry may answer differently. errors.Is and errors.As still see err.
func Mark(err error) error {
	if err == nil {
		return nil
	}
	return marked{err}
}

// Is reports whether err was marked.
func Is(err error) bool {
	_, ok := errors.AsType[marked](err)
	return ok
}

type recorderKey struct{}

// WithRecorder is ctx with a recorder of the marked errors answered under it, and the recorder: it
// reads true once a marked error was answered.
func WithRecorder(ctx context.Context) (context.Context, *atomic.Bool) {
	var seen atomic.Bool
	return context.WithValue(ctx, recorderKey{}, &seen), &seen
}

// Note is called where an error is answered: it records err in the recorder of ctx, if any, when
// it was marked.
func Note(ctx context.Context, err error) {
	if seen, ok := ctx.Value(recorderKey{}).(*atomic.Bool); ok && Is(err) {
		seen.Store(true)
	}
}
