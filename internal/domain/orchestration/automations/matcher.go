package automations

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func compileSelectedFilter(m eventmatcher.Matcher, filter conditiontree.EventFilter) (condition.Path, error) {
	if m.Kind != "" {
		return condition.CompileSelectedEventFilter(m.Action, m.Channels, filter)
	}
	return condition.CompileEventFilter(m.Action, filter)
}

func startsFrom(ctx context.Context, s *ent.Scoped, m eventmatcher.Matcher, action, sourceID string, contactID int64) (bool, error) {
	if m.Action != action {
		return false, nil
	}
	if _, problem := validateSelection(m, systemevent.UseStart); problem != "" {
		return false, nil
	}
	extra := []predicate.Event{event.ContactID(contactID), events.Live(), events.HumanOnly(), event.SendLocked(false)}
	if systemevent.IsInstanceActivity(action) {
		extra = append(extra, event.SourceIDHasPrefix(instanceActivitySourcePrefix(s.WorkspaceID())))
	}
	return matchesEvent(ctx, s, m, action, event.SourceID(sourceID), extra...)
}

func instanceActivitySourcePrefix(workspaceID int64) string {
	return (events.Envelope{
		Name: events.NameCollected, DedupKey: events.DedupKey(events.SourceInstance, workspaceID, ""),
	}).SourceID()
}

// matching is the predicate that a stored Event matches m (ADR 0133): it is of m's action and its
// properties pass m's filter, compiled to one SQL/JSON path that Postgres runs on them (ADR 0180).
// A filter that does not compile is an error: the save refuses one (validateTrigger).
func matching(m eventmatcher.Matcher, extra ...predicate.Event) (predicate.Event, error) {
	preds := []predicate.Event{event.Action(m.Action)}
	if capability, ok := systemevent.ForAction(m.Action); ok && len(capability.ApplicableChannels()) > 1 && len(m.Channels) > 0 {
		preds = append(preds, func(s *sql.Selector) {
			values := make([]any, len(m.Channels))
			for i, channel := range m.Channels {
				values[i] = channel
			}
			s.Where(sqljson.ValueIn(event.FieldProperties, values, sqljson.Path("channel")))
		})
	}
	if m.Filter != nil {
		path, err := compileSelectedFilter(m, *m.Filter)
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
	if m.Filter == nil && len(m.Channels) == 0 && len(extra) == 0 {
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
