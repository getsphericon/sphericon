package automations

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"

	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/reactions"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func compileSelectedFilter(m eventmatcher.Matcher, filter conditiontree.EventFilter) (condition.Path, error) {
	return condition.CompileSelectedEventFilter(m.Action, m.Channels, filter)
}

func startsFrom(ctx context.Context, s *ent.Scoped, m eventmatcher.Matcher, action, sourceID string, contactID int64) (bool, error) {
	if m.Action != action {
		return false, nil
	}
	if _, problem := validateSelection(m, systemevent.UseStart); problem != "" {
		return false, nil
	}
	extra := []predicate.Event{event.ContactID(contactID), liveOccurrence(), event.SendLocked(false)}
	return matchesEvent(ctx, s, m, action, event.SourceID(sourceID), extra...)
}

// liveOccurrence narrows reactions to human, live Events linked when first recorded.
func liveOccurrence() predicate.Event {
	return event.And(events.Live(), events.HumanOnly(), event.LinkedOnRecording(true), reactions.ReactiveOutcome())
}

// selectedChannels resolves the default Channel set of a selection.
func selectedChannels(m eventmatcher.Matcher) []channels.Channel {
	if len(m.Channels) > 0 {
		return m.Channels
	}
	capability, _ := systemevent.ForAction(m.Action)
	return capability.ApplicableChannels()
}

// freezeMatcher records the applicable Channels on a published version.
func freezeMatcher(m eventmatcher.Matcher) eventmatcher.Matcher {
	m.Kind = m.Selection().Kind
	m.Channels = selectedChannels(m)
	return m
}

func instanceActivitySourcePrefix(workspaceID int64) string {
	return (events.Envelope{
		Name: events.NameCollected, DedupKey: events.DedupKey(events.SourceInstance, workspaceID, ""),
	}).SourceID()
}

// matching is the predicate that a stored Event matches m (ADR 0133): it is of m's action and its
// properties pass m's filter, compiled to one SQL/JSON path that Postgres runs on them (ADR 0180).
// A filter that does not compile is an error: the save refuses one (validateTrigger).
func matching(workspaceID int64, m eventmatcher.Matcher, extra ...predicate.Event) (predicate.Event, error) {
	preds := []predicate.Event{event.Action(m.Action)}
	if systemevent.IsInstanceActivity(m.Action) {
		preds = append(preds, event.SourceIDHasPrefix(instanceActivitySourcePrefix(workspaceID)))
	}
	if capability, ok := systemevent.ForAction(m.Action); ok && len(capability.ApplicableChannels()) > 1 && len(m.Channels) > 0 {
		preds = append(preds, func(s *sql.Selector) {
			values := make([]any, len(m.Channels))
			for i, channel := range m.Channels {
				values[i] = string(channel)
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

// matchesEvent confirms that the named row exists and passes the selection and occurrence predicates.
func matchesEvent(ctx context.Context, s *ent.Scoped, m eventmatcher.Matcher, action string, row predicate.Event, extra ...predicate.Event) (bool, error) {
	if m.Action != action {
		return false, nil
	}
	p, err := matching(s.WorkspaceID(), m, extra...)
	if err != nil {
		return false, err
	}
	matched, err := s.Event().Query().Where(row, p).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("match stored event: %w", err)
	}
	return matched, nil
}
