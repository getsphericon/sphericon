package webhookendpoints

import (
	"slices"
	"strings"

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
}

func (s Selection) valid() bool {
	return eventmatcher.Selection(s).Valid(systemevent.UseWebhook)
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
	if eventmatcher.KindOf(action) == eventmatcher.SelectionSystem {
		s := Selection{Kind: eventmatcher.SelectionSystem, Action: action}
		if scoped {
			// A stored suffix is read as written; valid() rejects a name that is not a Channel.
			for name := range strings.SplitSeq(suffix, ",") {
				s.Channels = append(s.Channels, channels.Channel(name))
			}
		}
		return s
	}
	if slices.Contains(systemevent.OperationalWebhookActions, value) {
		return Selection{Kind: eventmatcher.SelectionOperational, Action: value}
	}
	return Selection{Kind: eventmatcher.KindOf(value), Action: value}
}

// IsSuppressionAction reports whether a subscription or sample needs Suppression management.
func IsSuppressionAction(action string) bool {
	return action == contactevents.NameSuppressionAdded || action == contactevents.NameSuppressionLifted
}

// SelectsSuppression reports whether the endpoint explicitly selects a Suppression transition.
func SelectsSuppression(types []string) bool {
	return slices.ContainsFunc(types, IsSuppressionAction)
}
