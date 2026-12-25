package events

import (
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// MachineProperty is the key of the Event property that marks a machine observation: an open or
// click made by software (ADR 0053, GLOSSARY: Machine engagement), whose fact the Event's `machine`
// column also holds for queries, and a Telegram chat lost because Telegram no longer reaches it
// (telegram.unbound gone, ADR 0301), a record no reaction selects, which leaves the column unset
// so History shows it.
const MachineProperty = "machine"

// IsEngagement reports whether action is an open or a click, the Events a machine can make.
func IsEngagement(action string) bool {
	return action == systemevent.EmailOpened || action == systemevent.MessageClicked
}

// HumanOnly narrows a query of Events to the ones not made by software, for every figure that
// counts human engagement: a machine Event stays in the log and only machine open figures count it.
func HumanOnly() predicate.Event { return event.Machine(false) }

// CapturedProperty is the key of the Event property that marks an email.* Event of a send
// through a sender that delivers nowhere outside (a Test inbox): captured, not delivered, and of a
// consent Event recorded through a link of such a message. The
// Event's `captured` column holds the same fact for queries.
const CapturedProperty = "captured"

// NotCaptured narrows a query of Events to the ones not about a captured send, for every figure
// of real deliverability: mail kept in a Test inbox reached no mailbox, so it moves no rate.
func NotCaptured() predicate.Event { return event.Captured(false) }
