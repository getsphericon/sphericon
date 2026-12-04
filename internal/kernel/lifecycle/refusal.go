package lifecycle

import (
	"context"
	"fmt"

	"github.com/qmuntal/stateless"
)

// Refusals name why a machine's table refuses a trigger (ADR 0208): each refusal is written as a
// guard of the move it stops, beside the condition, so the table is the one place that decides a
// move and says why it is refused. A trigger no move of the state takes fails with the refusal of
// the first Unless guard that failed, in the order the table declares them, wrapped with
// ErrInvalidTransition: a surface answers the module's refusal, a worker still sees a stale event.
// A trigger that fails on plain guards alone stays a bare ErrInvalidTransition, as does a
// compare-and-swap miss.
type Refusals struct {
	first error
}

// Refusing makes m's unhandled trigger fail with the refusal its Unless guards name. Build m with
// New or Loaded and fire it once: a guard that fails while a sibling move of the same trigger
// takes it records its refusal too, and the record is read by the next trigger no move takes.
func Refusing(m *stateless.StateMachine) *Refusals {
	r := &Refusals{}
	m.OnUnhandledTrigger(func(_ context.Context, state stateless.State, trigger stateless.Trigger, _ []string) error {
		refusal := r.first
		r.first = nil
		if refusal == nil {
			return fmt.Errorf("%w: %v is not permitted from %v", ErrInvalidTransition, trigger, state)
		}
		return refusedError{refusal: refusal}
	})
	return r
}

// refusedError is a move a table refused with a named refusal: it reads as the refusal, and is both
// it and ErrInvalidTransition.
type refusedError struct {
	refusal error
}

func (e refusedError) Error() string   { return e.refusal.Error() }
func (e refusedError) Unwrap() []error { return []error{ErrInvalidTransition, e.refusal} }

// Unless is a guard that holds while refused is false; when refused is true, the move it guards
// is refused with refusal.
func (r *Refusals) Unless(refused bool, refusal error) stateless.GuardFunc {
	return func(context.Context, ...any) bool {
		if refused && r.first == nil {
			r.first = refusal
		}
		return !refused
	}
}

// Refuse is a guard that never holds: declared on an Ignore of a trigger the state has no move
// for, it names why the state refuses the trigger. A trigger a state does not declare at all stays
// a bare ErrInvalidTransition.
func (r *Refusals) Refuse(refusal error) stateless.GuardFunc {
	return r.Unless(true, refusal)
}
