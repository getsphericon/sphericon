package condition

import (
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// EventMatching is the predicate that a stored Event of the Workspace matches m (ADR 0133): it is of
// m's action, on one of its Channels, and its properties pass m's filter, compiled to one SQL/JSON
// path that Postgres runs on them (ADR 0180). It is what the matcher says and no more: which
// occurrences count, such as only live ones, is the caller's to add.
// A filter that does not compile is an error: the save of a matcher refuses one.
func EventMatching(workspaceID int64, m eventmatcher.Matcher) (predicate.Event, error) {
	preds := []predicate.Event{event.Action(m.Action)}
	if systemevent.IsInstanceActivity(m.Action) {
		preds = append(preds, event.SourceIDHasPrefix(events.InstanceSourceIDPrefix(workspaceID)))
	}
	if capability, ok := systemevent.ForAction(m.Action); ok && len(capability.ApplicableChannels()) > 1 && len(m.Channels) > 0 {
		preds = append(preds, events.OnChannel(m.Channels...))
	}
	if m.Filter != nil {
		path, err := CompileSelectedEventFilter(m.Action, m.Channels, *m.Filter)
		if err != nil {
			return nil, err
		}
		preds = append(preds, path.Holds(event.FieldProperties))
	}
	return event.And(preds...), nil
}
