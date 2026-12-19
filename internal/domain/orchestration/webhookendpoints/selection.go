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
	// unreadable is a stored suffix that named something that is no Channel: the selection keeps
	// none of its Channels, so no reader takes the rest for a narrower or a wider subscription,
	// and it is never valid.
	unreadable bool
}

// Unreadable reports whether the stored value named a Channel that does not exist. Such a
// selection is neither shown nor matched.
func (s Selection) Unreadable() bool { return s.unreadable }

func (s Selection) valid() bool {
	return !s.unreadable && eventmatcher.Selection{Kind: s.Kind, Action: s.Action, Channels: s.Channels}.Valid(systemevent.UseWebhook)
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
			for name := range strings.SplitSeq(suffix, ",") {
				channel, ok := channels.Parse(name)
				if !ok {
					return Selection{Kind: eventmatcher.SelectionSystem, Action: action, unreadable: true}
				}
				s.Channels = append(s.Channels, channel)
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
