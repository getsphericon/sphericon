// Package systemevent names the System events (GLOSSARY: System event): the actions sphericon itself
// records as Events of a Workspace, generated from the contract's SystemEventAction enum
// (actions_gen.go, written by tools/scopegen), and the properties their Events carry that the core
// reads by name. Each action is also the bus type of the event that records it; a customer's own
// action is never one of them. It is a leaf, so the ent schema builds the retention predicate of
// the Events with it.
package systemevent

import (
	"encoding/json"
	"maps"
	"slices"

	"github.com/getsphericon/sphericon/internal/kernel/publicid"
)

// BounceKindProperty is the property of an email.bounced Event that says which kind of bounce it
// was, one of the two below. The Suppressions module interprets hard bounces and runs of recipient-side soft bounces.
const (
	StatusCodeProperty = "statusCode" // RFC 3463 enhanced status code of a bounce.
	BounceKindProperty = "bounceKind"
	BounceKindHard     = "hard"
	BounceKindSoft     = "soft"
)

// The properties a message's System event carries for what sent the message (MessageActions): the
// Broadcast, or the Automation, by its key. A message sent by neither carries none. An open and a
// click of an Automation's message also name the version, by its number as the contract names a
// version, and the Step id that sent it (ADR 0122), so a reader tells which Step earned them (ADR
// 0191).
const (
	BroadcastIDProperty       = "broadcastId"
	AutomationIDProperty      = "automationId"
	AutomationVersionProperty = "automationVersion"
	AutomationStepIDProperty  = "automationStepId"
)

// MessageActions are the System events about one message the Workspace sent (ADR 0153): its send,
// what became of its delivery, and how its recipient engaged with it (an open, a click, an
// unsubscribe from it), on every Channel. Each carries what sent the message, so an Event filter
// may name it (a sent-by test). Web push joins them when it is built.
var MessageActions = []string{
	EmailSent, EmailDelivered, EmailDelayed, EmailDropped, EmailBounced, EmailComplained,
	EmailOpened, EmailClicked, EmailUnsubscribed,
	SmsSent, SmsDelivered, SmsUndelivered, SmsClicked, SmsUnsubscribed,
	TelegramSent, TelegramClicked, TelegramUnsubscribed,
}

// ClickActions are the Events of a click on a link of a message, one per Channel that tracks them
// (ADR 0083): what a link report counts and what Attribution credits. A click of an Automation's
// message names the version and the Step that sent it (ADR 0191), which the events check requires.
var ClickActions = []string{EmailClicked, TelegramClicked, SmsClicked}

// KeptActions are the evidentiary System events Event retention never deletes by age (ADR 0019):
// consent proof, Engagement tracking consent, complaints, unsubscribes and the returns that lift them. A hard bounce is kept
// too, which its bounceKind says (BounceKindProperty), so email.bounced as an action is not.
var KeptActions = []string{
	MarketingConfirmed, SmsConfirmed, EmailComplained, EmailUnsubscribed, EmailResubscribed,
	EmailEngagementTrackingGranted, EmailEngagementTrackingDenied,
	SmsEngagementTrackingGranted, SmsEngagementTrackingDenied,
	TelegramEngagementTrackingGranted, TelegramEngagementTrackingDenied,
}

// KeyProperties are the properties of a System event that hold a primary key: what the Event is
// about (an Automation, a Broadcast, an Integration), the message it came from, who asked.
var KeyProperties = []string{AutomationIDProperty, BroadcastIDProperty, "integrationId", "outboundMessageId", "requesterId"}

// PublicProperties is the properties of an Event of action as a client sees them (ADR 0142): a
// System event's KeyProperties by their public form (publicid). A customer's own Event is its
// own data, whatever its keys are called, and stays as it was.
func PublicProperties(action string, props map[string]any) map[string]any {
	if props == nil || !slices.Contains(Actions, action) {
		return props
	}
	out := maps.Clone(props)
	for _, key := range KeyProperties {
		if id, ok := keyOf(out[key]); ok {
			out[key] = publicid.Encode(id)
		}
	}
	return out
}

// keyOf is a stored key property, a JSON number however it was decoded.
func keyOf(v any) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case float64:
		return int64(n), n == float64(int64(n))
	case json.Number:
		id, err := n.Int64()
		return id, err == nil
	default:
		return 0, false
	}
}
