// Package systemevent names the System events (GLOSSARY: System event): the actions sphericon itself
// records as Events of a Workspace, generated from the contract's SystemEventAction enum
// (actions_gen.go, written by tools/scopegen), and the properties their Events carry that the core
// reads by name. Each action is also the bus type of the event that records it; a customer's own
// action is never one of them. It is a leaf, so the ent schema builds the retention predicate of
// the Events with it.
package systemevent

import "slices"

// BounceKindProperty is the property of an email.bounced Event that says which kind of bounce it
// was, one of the two below. The Suppressions module interprets hard bounces and runs of recipient-side soft bounces.
const (
	StatusCodeProperty = "statusCode" // RFC 3463 enhanced status code of a bounce.
	BounceKindProperty = "bounceKind"
	BounceKindHard     = "hard"
	BounceKindSoft     = "soft"
)

// ProviderProperty is the property of an email delivery Event that names the Preset its Delivery
// notice came through. An Event that came through no Preset carries none.
const ProviderProperty = "provider"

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
var MessageActions = slices.Concat(EmailDeliveryActions, []string{
	EmailOpened, EmailClicked, EmailUnsubscribed,
	SmsSent, SmsDelivered, SmsUndelivered, SmsClicked, SmsUnsubscribed,
	TelegramSent, TelegramClicked, TelegramUnsubscribed,
})

// EmailDeliveryActions are the System events of an email's send and of what became of its
// delivery (a Delivery notice on email, ADR 0053): the Events whose recipient addresses name the
// domains a Mailbox provider is looked up for (ADR 0185).
var EmailDeliveryActions = []string{
	EmailSent, EmailDelivered, EmailDelayed, EmailDropped, EmailBounced, EmailComplained,
}

// ClickActions are the Events of a click on a link of a message, one per Channel that tracks them
// (ADR 0083): what a link report counts and what Attribution credits. A click of an Automation's
// message names the version and the Step that sent it (ADR 0191).
var ClickActions = []string{EmailClicked, TelegramClicked, SmsClicked}

// ConsentFactActions are the actions of the evidentiary consent Events a Destination's Consent
// history is read from (ADR 0141): its Confirmations, opt-outs, returns, Engagement tracking
// decisions, and the observations that changed nothing (ADR 0154). The partial indexes that find
// them by Destination are declared over this list (ent/schema.ConsentFactEventPredicate).
var ConsentFactActions = []string{
	MarketingConfirmed, SmsConfirmed,
	EmailUnsubscribed, SmsUnsubscribed, TelegramUnsubscribed,
	EmailResubscribed, TelegramResubscribed,
	EmailEngagementTrackingGranted, EmailEngagementTrackingDenied,
	SmsEngagementTrackingGranted, SmsEngagementTrackingDenied,
	TelegramEngagementTrackingGranted, TelegramEngagementTrackingDenied,
	ContactConsentSuperseded,
}

// KeptActions are the evidentiary System events Event retention never deletes by age (ADR 0019):
// consent proof, Engagement tracking consent, complaints, unsubscribes and the returns that lift them,
// on every Channel, with the Telegram Bindings: the flow of Subscribed people is read from them
// (ADR 0211). A hard bounce is kept too, which its bounceKind says (BounceKindProperty), so
// email.bounced as an action is not.
var KeptActions = []string{
	MarketingConfirmed, SmsConfirmed, EmailComplained, EmailUnsubscribed, EmailResubscribed,
	SmsUnsubscribed, TelegramUnsubscribed, TelegramBound, TelegramResubscribed,
	EmailEngagementTrackingGranted, EmailEngagementTrackingDenied,
	SmsEngagementTrackingGranted, SmsEngagementTrackingDenied,
	TelegramEngagementTrackingGranted, TelegramEngagementTrackingDenied,
}
