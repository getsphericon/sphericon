package lifecycle

import (
	"context"

	"github.com/qmuntal/stateless"
)

// Write is the compare-and-swap of a state, as Storage.Write: it stores to only while the row is
// still in from, and reports whether it did.
type Write[S comparable] func(ctx context.Context, from, to S) (swapped bool, err error)

// Decide fires trigger on the table build makes over a write that stores nothing (ADR 0208). It
// returns the refusal the table names, or whether the move writes: false when an Ignore takes the
// trigger, which CanFireCtx cannot tell from a move. A module whose work must run between the
// decision and the write (matching a code, a lock-held check, a merge) decides first, then fires
// the table again over its real write. Like any machine, the one build makes is fired once.
func Decide[S comparable](ctx context.Context, build func(Write[S]) *stateless.StateMachine, trigger stateless.Trigger) (writes bool, err error) {
	err = build(func(context.Context, S, S) (bool, error) {
		writes = true
		return true, nil
	}).FireCtx(ctx, trigger)
	return writes, err
}
