// Package systemevent names the System events (GLOSSARY: System event): the actions sphericon itself
// records as Events of a Workspace, generated from the contract's SystemEventAction enum
// (actions_gen.go, written by tools/scopegen), and the properties their Events carry that the core
// reads by name. Each action is also the bus type of the event that records it; a customer's own
// action is never one of them.
package systemevent

import (
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// InstanceActivityPrefix is reserved for the Events recorded by the Instance activity projection.
const InstanceActivityPrefix = "instance_activity."

// reservedPrefixes names the namespaces supplied by the system, including explicit Webhook
// subscriptions and message outcomes. Intake reserves the entire namespace so a customer
// action cannot impersonate a current or future System event.
var reservedPrefixes = []string{
	"email.", "marketing.", "contact.", "automation.", "telegram.", "sms.",
	"message.", "onsite_form.", "audit.", "needs_attention.", "suppression.",
	InstanceActivityPrefix,
}

// ReservedAction reports whether action belongs to the system and is refused from a
// customer's Event.
func ReservedAction(action string) bool {
	a := strings.ToLower(strings.TrimSpace(action))
	return slices.ContainsFunc(reservedPrefixes, func(prefix string) bool { return strings.HasPrefix(a, prefix) })
}

// IsInstanceActivity reports whether the Instance owns this declared activity action.
func IsInstanceActivity(action string) bool {
	return slices.Contains(ActivityKinds, ActivityKind(action))
}

// BounceKindProperty is the property of an email.bounced Event that says which kind of bounce it
// was, one of the three below. The Suppressions module interprets hard bounces and runs of recipient-side soft bounces.
// A Sender rejection (ADR 0267) is a bounce in which the receiving side refused the sender or the
// message, not the address; the core decides it from the status code, and it suppresses no one.
const (
	StatusCodeProperty = "statusCode" // RFC 3463 enhanced status code of a bounce.
	BounceKindProperty = "bounceKind"
)

// BounceKind is the kind of a bounce, the bounceKind property of email.bounced.
type BounceKind string

const (
	BounceKindHard   BounceKind = "hard"
	BounceKindSoft   BounceKind = "soft"
	BounceKindSender BounceKind = "sender"
)

// TelegramUnboundVia is why a Contact lost a Telegram chat, the via property of telegram.unbound
// (ADR 0301): the chat proved to be another Contact's by a start link, or Telegram no longer
// reaches it (a deactivated user, a chat that does not exist), a machine observation.
type TelegramUnboundVia string

const (
	TelegramUnboundMoved TelegramUnboundVia = "moved"
	TelegramUnboundGone  TelegramUnboundVia = "gone"
)

// ProviderProperty is the property of an email delivery Event that names the Inbound adapter its Delivery
// notice came through. An Event that came through no adapter carries none.
const ProviderProperty = "provider"

// ReasonProperty is the property of an email delivery Event that holds the provider's answer, and
// SurfaceProperty the one that says what sent the mail: a Test send's is "test" (ADR 0267).
const (
	ReasonProperty  = "reason"
	SurfaceProperty = "surface"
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
var MessageActions = slices.Concat(EmailDeliveryActions, MessageOutcomeActions, []string{
	EmailOpened, MessageClicked, EmailUnsubscribed,
	MessageDelivered, MessageUndelivered, SmsUnsubscribed,
	TelegramUnsubscribed,
})

// MessageOutcomeActions are the mutually exclusive final results of a logical Outbound message.
var MessageOutcomeActions = []string{MessageSent, MessageSkipped, MessageFailed, MessageUnconfirmed}

// EmailDeliveryActions are the System events of what became of an email's
// delivery (ADR 0053). The cross-Channel delivery action is selected separately by Channel.
var EmailDeliveryActions = []string{
	EmailDelayed, EmailDropped, EmailBounced, EmailComplained,
}

// UnsubscribedActions is the Event of an opt-out on each Channel: `<channel>.unsubscribed`.
var UnsubscribedActions = map[channels.Channel]string{
	channels.Email: EmailUnsubscribed, channels.SMS: SmsUnsubscribed, channels.Telegram: TelegramUnsubscribed,
}

// EngagementTrackingGrantedActions and EngagementTrackingDeniedActions are the Event of an Engagement
// tracking decision on each Channel: `<channel>.engagement_tracking_granted` and
// `<channel>.engagement_tracking_denied`.
var (
	EngagementTrackingGrantedActions = map[channels.Channel]string{
		channels.Email: EmailEngagementTrackingGranted, channels.SMS: SmsEngagementTrackingGranted, channels.Telegram: TelegramEngagementTrackingGranted,
	}
	EngagementTrackingDeniedActions = map[channels.Channel]string{
		channels.Email: EmailEngagementTrackingDenied, channels.SMS: SmsEngagementTrackingDenied, channels.Telegram: TelegramEngagementTrackingDenied,
	}
)

// ConsentFactActions are the actions of the evidentiary consent Events a Destination's Consent
// history is read from (ADR 0141): its Confirmations, opt-outs, returns, Engagement tracking
// decisions, and the observations that changed nothing (ADR 0154). The partial indexes that find
// them by Destination are declared over this list (ConsentFactPredicate).
var ConsentFactActions = []string{
	EmailConfirmed, SmsConfirmed,
	EmailUnsubscribed, SmsUnsubscribed, TelegramUnsubscribed,
	EmailResubscribed, TelegramResubscribed,
	EmailEngagementTrackingGranted, EmailEngagementTrackingDenied,
	SmsEngagementTrackingGranted, SmsEngagementTrackingDenied,
	TelegramEngagementTrackingGranted, TelegramEngagementTrackingDenied,
	ContactConsentSuperseded,
}

// ConsentFactPredicate selects the consent Events (ConsentFactActions) a Destination's Consent
// history is read from (ADR 0141). It is the single source of truth for the partial indexes on
// their email and phone, which ent/schema declares over it, and for the history's read
// (internal/domain/contacts/contactconsent's isConsentFact), so the read can always use them.
var ConsentFactPredicate = "action IN ('" + strings.Join(ConsentFactActions, "', '") + "')"
