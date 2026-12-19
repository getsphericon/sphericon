package webhookendpoints

import (
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Selection identifies one subscription, including the applicable Channels when narrowed.
type Selection struct {
	Kind     eventmatcher.SelectionKind
	Action   string
	Channels []channels.Channel
	// unreadable is a stored suffix that named something that is no Channel, which no Channel
	// holds: the selection is read as far as it goes and is never valid.
	unreadable bool
}

func (s Selection) valid() bool {
	if s.unreadable || strings.TrimSpace(s.Action) == "" {
		return false
	}
	switch s.Kind {
	case eventmatcher.SelectionSystem:
		v, known := systemevent.ForAction(s.Action)
		return known && v.Allows(systemevent.UseWebhook, s.Channels)
	case eventmatcher.SelectionInstanceActivity:
		return len(s.Channels) == 0 && systemevent.IsInstanceActivity(s.Action)
	case eventmatcher.SelectionOperational:
		return len(s.Channels) == 0 && slices.Contains(systemevent.OperationalWebhookActions, s.Action)
	case eventmatcher.SelectionCustomer:
		return len(s.Channels) == 0 && !events.ReservedAction(s.Action)
	default:
		return false
	}
}

// EventType stores a selection under its action, with an optional Channel suffix for System
// actions. Customer actions own arbitrary strings, so the suffix is read only after a known
// System action. The JSON array remains directly searchable by the operational action's name.
func (s Selection) EventType() string {
	if !s.valid() {
		return ""
	}
	if len(s.Channels) == 0 {
		return s.Action
	}
	selected := slices.Compact(slices.Sorted(slices.Values(s.Channels)))
	names := make([]string, len(selected))
	for i, channel := range selected {
		names[i] = string(channel)
	}
	return s.Action + ":" + strings.Join(names, ",")
}

// SelectionOf reads a stored selection.
func SelectionOf(value string) Selection {
	action, suffix, scoped := strings.Cut(value, ":")
	if _, known := systemevent.ForAction(action); known {
		s := Selection{Kind: eventmatcher.SelectionSystem, Action: action}
		if scoped {
			for name := range strings.SplitSeq(suffix, ",") {
				channel, ok := channels.Parse(name)
				if !ok {
					s.unreadable = true
					continue
				}
				s.Channels = append(s.Channels, channel)
			}
		}
		return s
	}
	if systemevent.IsInstanceActivity(value) {
		return Selection{Kind: eventmatcher.SelectionInstanceActivity, Action: value}
	}
	if slices.Contains(systemevent.OperationalWebhookActions, value) {
		return Selection{Kind: eventmatcher.SelectionOperational, Action: value}
	}
	return Selection{Kind: eventmatcher.SelectionCustomer, Action: value}
}

// IsSuppressionAction reports whether a subscription or sample needs Suppression management.
func IsSuppressionAction(action string) bool {
	return action == contactevents.NameSuppressionAdded || action == contactevents.NameSuppressionLifted
}

// SelectsSuppression reports whether the endpoint explicitly selects a Suppression transition.
func SelectsSuppression(types []string) bool {
	return slices.ContainsFunc(types, IsSuppressionAction)
}
