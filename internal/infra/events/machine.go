package events

import (
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
)

// MachineProperty is the key of the Event property that marks an open or click made by software
// (ADR 0053, GLOSSARY: Machine engagement). The Event's `machine` column holds the same fact for
// queries; the property is there for segment conditions.
const MachineProperty = "machine"

// ClickActions are the Events of a click on a link of a message, one per Channel that tracks them
// (ADR 0083): what a link report counts and what Attribution credits.
var ClickActions = []string{systemevent.EmailClicked, systemevent.TelegramClicked, systemevent.SmsClicked}

// engagementChannels are the opens and the clicks, the Events a machine can make, each with the
// Channel of the message it was made on: whose Destination's Engagement tracking consent decides
// whether it is recorded (ADR 0120).
var engagementChannels = map[string]channels.Channel{
	systemevent.EmailOpened:     channels.Email,
	systemevent.EmailClicked:    channels.Email,
	systemevent.SmsClicked:      channels.SMS,
	systemevent.TelegramClicked: channels.Telegram,
}

// IsEngagement reports whether action is an open or a click, the Events a machine can make.
func IsEngagement(action string) bool {
	_, ok := engagementChannels[action]
	return ok
}

// EngagementChannel is the Channel of the message an open or a click is made on, false for an
// action that is neither.
func EngagementChannel(action string) (channels.Channel, bool) {
	ch, ok := engagementChannels[action]
	return ch, ok
}

// HumanOnly narrows a query of Events to the ones not made by software, for every figure that
// counts human engagement: a machine Event stays in the log and only machine open figures count it.
func HumanOnly() predicate.Event { return event.Machine(false) }

// CapturedProperty is the key of the Event property that marks an email.* Event of a send
// through a sender that delivers nowhere outside (a Test inbox): captured, not delivered. The
// Event's `captured` column holds the same fact for queries.
const CapturedProperty = "captured"

// NotCaptured narrows a query of Events to the ones not about a captured send, for every figure
// of real deliverability: mail kept in a Test inbox reached no mailbox, so it moves no rate.
func NotCaptured() predicate.Event { return event.Captured(false) }
