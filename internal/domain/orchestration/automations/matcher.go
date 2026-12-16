package automations

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

// matching is the predicate that a stored Event matches m (ADR 0133): it is of m's action and its
// properties pass m's filter, compiled to one SQL/JSON path that Postgres runs on them (ADR 0180).
// A filter that does not compile is an error: the save refuses one (validateTrigger).
func matching(m eventmatcher.Matcher, extra ...predicate.Event) (predicate.Event, error) {
	preds := []predicate.Event{event.Action(m.Action)}
	if m.Filter != nil {
		path, err := condition.CompileEventFilter(m.Action, *m.Filter)
		if err != nil {
			return nil, err
		}
		preds = append(preds, path.Holds(event.FieldProperties))
	}
	return event.And(append(preds, extra...)...), nil
}

// matchesEvent is whether a stored Event of the action, the one row names, matches m: the
// entry-time filter check of a Trigger, the check of an exit or goal the Event a trigger job hands on
// may end an Enrollment by (row by its source id), and the check of the row an ending query found
// (row by its id). An Event of another action matches none. A matcher with no filter or extra
// predicate matches every Event of its action without reading the row, which may be gone (an
// Erasure). A matcher with either requires the stored row to exist and pass its predicates.
func matchesEvent(ctx context.Context, s *ent.Scoped, m eventmatcher.Matcher, action string, row predicate.Event, extra ...predicate.Event) (bool, error) {
	if m.Action != action {
		return false, nil
	}
	if m.Filter == nil && len(extra) == 0 {
		return true, nil
	}
	p, err := matching(m, extra...)
	if err != nil {
		return false, err
	}
	matched, err := s.Event().Query().Where(row, p).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("match stored event: %w", err)
	}
	return matched, nil
}
