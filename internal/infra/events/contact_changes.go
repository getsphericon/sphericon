package events

import (
	"context"
	"time"
	"unicode/utf8"

	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The System events of what happens to a Contact rather than what it does (#897): its Tags, its
// Custom fields and its Enrollments. Each is published in the transaction of the change it
// records, and only for a real change, so a Trigger, a Rule or a Segment that names one sees each
// change once.

// ContactTagChange is a Tag applied to a Contact that did not have it (contact.tagged) or removed
// from one that had it (contact.untagged). Tag is the Tag's name.
type ContactTagChange struct {
	Action      string `json:"action"` // contact.tagged|contact.untagged
	WorkspaceID int64  `json:"workspaceId"`
	ContactID   int64  `json:"contactId"`
	Email       string `json:"email,omitempty"`
	Tag         string `json:"tag"`
}

func (e *ContactTagChange) EventName() string { return e.Action }
func (*ContactTagChange) EventVersion() int   { return 1 }
func (e *ContactTagChange) Workspace() int64  { return e.WorkspaceID }
func (e *ContactTagChange) Project() Projection {
	return Projection{
		Subject: e.Email, Action: e.Action, Email: e.Email, ContactID: e.ContactID,
		Properties: map[string]any{tagProperty: e.Tag},
	}
}

// ContactFieldChanged is a Contact's Custom field taking a value it did not hold: set where it had
// none, changed, or cleared. Value is the new value; a cleared field has none, and the old value is
// never recorded.
type ContactFieldChanged struct {
	WorkspaceID int64  `json:"workspaceId"`
	ContactID   int64  `json:"contactId"`
	Email       string `json:"email,omitempty"`
	Key         string `json:"key"`
	Value       any    `json:"value,omitempty"`
}

func (*ContactFieldChanged) EventName() string  { return systemevent.ContactFieldChanged }
func (*ContactFieldChanged) EventVersion() int  { return 1 }
func (e *ContactFieldChanged) Workspace() int64 { return e.WorkspaceID }
func (e *ContactFieldChanged) Project() Projection {
	props := map[string]any{fieldKeyProperty: e.Key}
	if e.Value != nil {
		props["value"] = e.Value
	}
	return Projection{
		Subject: e.Email, Action: systemevent.ContactFieldChanged, Email: e.Email, ContactID: e.ContactID,
		Properties: props,
	}
}

// EnrollmentChange is a Contact's Enrollment in an Automation beginning (automation.enrolled) or
// ending completed, at its goal or exited. The Automation is the Event's automation_id, and its
// `automationId` property too, which a Rule's trigger leaf and the feeds read.
type EnrollmentChange struct {
	Action       string `json:"action"` // automation.enrolled|completed|goal_reached|exited
	WorkspaceID  int64  `json:"workspaceId"`
	ContactID    int64  `json:"contactId"`
	Email        string `json:"email,omitempty"`
	AutomationID int64  `json:"automationId"`
}

func (e *EnrollmentChange) EventName() string { return e.Action }
func (*EnrollmentChange) EventVersion() int   { return 1 }
func (e *EnrollmentChange) Workspace() int64  { return e.WorkspaceID }
func (e *EnrollmentChange) Project() Projection {
	return Projection{
		Subject: e.Email, Action: e.Action, Email: e.Email, ContactID: e.ContactID,
		AutomationID: e.AutomationID, Properties: map[string]any{"automationId": e.AutomationID},
	}
}

// BindingChange is a Binding becoming a Contact's (`<channel>.bound`) or leaving it for another
// (`<channel>.unbound`), recorded in the transaction that moved it: on Telegram the `/start`'s, and
// on any Channel a proven Identify's that hands a Visitor's Bindings over (ADR 0179). The
// Integration is the one the Binding is on, a property `integrationId` a Trigger, a Rule or a
// Segment may read. DedupID is unique per fact so that the same update's two events (one Contact's
// unbound, another's bound) both stand and a redelivery of the update records neither twice.
type BindingChange struct {
	Action        string `json:"action"` // <channel>.bound|<channel>.unbound: telegram.bound|telegram.unbound
	WorkspaceID   int64  `json:"workspaceId"`
	ContactID     int64  `json:"contactId"`
	Email         string `json:"email,omitempty"`
	IntegrationID int64  `json:"integrationId"`
	DedupID       string `json:"dedupId,omitempty"`
}

func (e *BindingChange) EventName() string { return e.Action }
func (*BindingChange) EventVersion() int   { return 1 }
func (e *BindingChange) Workspace() int64  { return e.WorkspaceID }
func (e *BindingChange) EventID() string   { return e.DedupID }
func (e *BindingChange) Project() Projection {
	return Projection{
		Subject: e.Email, Action: e.Action, Email: e.Email, ContactID: e.ContactID,
		Properties: map[string]any{"integrationId": e.IntegrationID},
	}
}

// MaxReceivedText is the most of a message a received Event (TelegramReceived, SmsReceived)
// keeps, in bytes (1 KiB).
const MaxReceivedText = 1024

// tagProperty is the key of the property naming the Tag of a ContactTagChange, by its name.
const tagProperty = "tag"

// fieldKeyProperty is the key of the property naming the Custom field of a ContactFieldChanged, by
// its key.
const fieldKeyProperty = "key"

// outboundMessageIDProperty is the key of the Event property naming the Outbound message an Event
// of a send is about.
const outboundMessageIDProperty = "outboundMessageId"

// sendingSourceProperty is the key of the Event property naming the kind of the Sending source a
// send was made under, or an email opt-out left.
const sendingSourceProperty = "sendingSource"

// ReceivedText is a message's text as a received Event keeps it: cut at MaxReceivedText bytes,
// never inside a character.
func ReceivedText(s string) string {
	n := MaxReceivedText
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// TelegramReceived is a message a Contact sent a bot from a chat Bound to it (telegram.received),
// recorded in the transaction of the Ingest request. Text is the message cut at MaxReceivedText;
// the Integration is the bot, a property `integrationId` next to `text` that a Trigger, a Rule or
// a Segment may read. DedupID is the update's key, so a redelivery records nothing twice.
type TelegramReceived struct {
	WorkspaceID   int64  `json:"workspaceId"`
	ContactID     int64  `json:"contactId"`
	Email         string `json:"email,omitempty"`
	IntegrationID int64  `json:"integrationId"`
	Text          string `json:"text"`
	DedupID       string `json:"dedupId,omitempty"`
}

func (*TelegramReceived) EventName() string  { return systemevent.TelegramReceived }
func (*TelegramReceived) EventVersion() int  { return 1 }
func (e *TelegramReceived) Workspace() int64 { return e.WorkspaceID }
func (e *TelegramReceived) EventID() string  { return e.DedupID }
func (e *TelegramReceived) Project() Projection {
	return Projection{
		Subject: e.Email, Action: systemevent.TelegramReceived, Email: e.Email, ContactID: e.ContactID,
		Properties: map[string]any{"integrationId": e.IntegrationID, "text": e.Text},
	}
}

// messageSent is an Outbound send a Channel's provider accepted, recorded with the Outbound message
// in one transaction. Destination is where the Channel sent it; the Broadcast or Automation it came
// from is named when there is one. Each Channel's send is its own Event on these facts: SmsSent,
// TelegramSent.
type messageSent struct {
	WorkspaceID       int64              `json:"workspaceId"`
	ContactID         int64              `json:"contactId"`
	Email             string             `json:"email,omitempty"`
	IntegrationID     int64              `json:"integrationId,omitempty"`
	Destination       string             `json:"destination"`
	BroadcastID       int64              `json:"broadcastId,omitempty"`
	AutomationID      int64              `json:"automationId,omitempty"`
	OutboundMessageID int64              `json:"outboundMessageId"`
	Surface           string             `json:"surface,omitempty"`
	SendingSource     sendingsource.Kind `json:"sendingSource,omitempty"`
	DedupID           string             `json:"dedupId,omitempty"`
}

// project is the send's Event row, as the action names it.
func (e *messageSent) project(action string) Projection {
	props := map[string]any{"destination": e.Destination, outboundMessageIDProperty: e.OutboundMessageID}
	setNonZero(props, "integrationId", e.IntegrationID)
	setNonZero(props, "broadcastId", e.BroadcastID)
	setNonZero(props, "automationId", e.AutomationID)
	setNonZero(props, "surface", e.Surface)
	setNonZero(props, sendingSourceProperty, e.SendingSource)
	return Projection{
		Subject: e.Email, Action: action, Email: e.Email, ContactID: e.ContactID,
		AutomationID: e.AutomationID, BroadcastID: e.BroadcastID, Properties: props,
	}
}

// TelegramSent is an Outbound send a bot's Telegram accepted (telegram.sent). Destination is the
// Telegram user id of the first Binding that accepted it.
type TelegramSent messageSent

func (*TelegramSent) EventName() string  { return systemevent.TelegramSent }
func (*TelegramSent) EventVersion() int  { return 1 }
func (e *TelegramSent) Workspace() int64 { return e.WorkspaceID }
func (e *TelegramSent) EventID() string  { return e.DedupID }
func (e *TelegramSent) Project() Projection {
	return (*messageSent)(e).project(systemevent.TelegramSent)
}

// SmsSent is an Outbound send the SMS provider accepted (sms.sent). Destination is the number in
// E.164.
type SmsSent messageSent

func (*SmsSent) EventName() string     { return systemevent.SmsSent }
func (*SmsSent) EventVersion() int     { return 1 }
func (e *SmsSent) Workspace() int64    { return e.WorkspaceID }
func (e *SmsSent) EventID() string     { return e.DedupID }
func (e *SmsSent) Project() Projection { return (*messageSent)(e).project(systemevent.SmsSent) }

// SmsDelivery is the SMS provider's final report of a text it accepted (sms.delivered,
// sms.undelivered, ADR 0079), recorded in the transaction of the Ingest request that stamped the
// Outbound message: only the report that moved the message records one, so a redelivered or late
// report records nothing. Destination is the number in E.164; ErrorCode is the provider's code of
// an undelivered text (Twilio's ErrorCode), "" when it gave none. The Broadcast or Automation the
// text came from is named when there is one.
type SmsDelivery struct {
	Action            string             `json:"action"` // sms.delivered|sms.undelivered
	WorkspaceID       int64              `json:"workspaceId"`
	ContactID         int64              `json:"contactId"`
	Email             string             `json:"email,omitempty"`
	IntegrationID     int64              `json:"integrationId,omitempty"`
	Destination       string             `json:"destination"`
	ErrorCode         string             `json:"errorCode,omitempty"`
	BroadcastID       int64              `json:"broadcastId,omitempty"`
	AutomationID      int64              `json:"automationId,omitempty"`
	OutboundMessageID int64              `json:"outboundMessageId"`
	Surface           string             `json:"surface,omitempty"`
	SendingSource     sendingsource.Kind `json:"sendingSource,omitempty"`
	DedupID           string             `json:"dedupId,omitempty"`
}

func (e *SmsDelivery) EventName() string { return e.Action }
func (*SmsDelivery) EventVersion() int   { return 1 }
func (e *SmsDelivery) Workspace() int64  { return e.WorkspaceID }
func (e *SmsDelivery) EventID() string   { return e.DedupID }
func (e *SmsDelivery) Project() Projection {
	props := map[string]any{"destination": e.Destination, outboundMessageIDProperty: e.OutboundMessageID}
	setNonZero(props, "errorCode", e.ErrorCode)
	setNonZero(props, "surface", e.Surface)
	setNonZero(props, sendingSourceProperty, e.SendingSource)
	setNonZero(props, "integrationId", e.IntegrationID)
	setNonZero(props, "broadcastId", e.BroadcastID)
	setNonZero(props, "automationId", e.AutomationID)
	return Projection{
		Subject: e.Email, Action: e.Action, Email: e.Email, ContactID: e.ContactID,
		AutomationID: e.AutomationID, BroadcastID: e.BroadcastID, Properties: props,
	}
}

// LinkClick is a click on a short tracked link of a message that is not an email (ADR 0083): the
// URL it led to and the Broadcast or Automation and Outbound message it came from, with an
// Automation message's version and Step id (ADR 0122). Machine is set on
// a hit made by software (a messaging app fetching the link for its preview, a carrier's filter):
// it stays in the log and counts toward no figure, no rollup, no Trigger and no Attribution.
// Destination is the one the message went to, as the Outbound message holds it (the number in
// E.164, the Telegram user id), never the Contact's current address (ADR 0120). Each Channel's
// click is its own Event on these facts: SmsClicked, TelegramClicked.
type LinkClick struct {
	ObservedAt        time.Time `json:"observedAt,omitzero"`
	WorkspaceID       int64     `json:"workspaceId"`
	ContactID         int64     `json:"contactId"`
	Destination       string    `json:"destination"`
	IntegrationID     int64     `json:"integrationId,omitempty"`
	URL               string    `json:"url"`
	BroadcastID       int64     `json:"broadcastId,omitempty"`
	AutomationID      int64     `json:"automationId,omitempty"`
	OutboundMessageID int64     `json:"outboundMessageId"`
	Machine           bool      `json:"machine,omitempty"`
	DedupID           string    `json:"dedupId,omitempty"`
	// The version and the Step of the Automation message, as EmailEngagement's.
	AutomationStep *automationstep.Sent `json:"automationStep,omitempty"`
}

// project is the click's Event row, as the action names it.
func (e *LinkClick) project(action string) Projection {
	props := map[string]any{"url": e.URL, "destination": e.Destination, outboundMessageIDProperty: e.OutboundMessageID}
	setNonZero(props, "integrationId", e.IntegrationID)
	setNonZero(props, "broadcastId", e.BroadcastID)
	setNonZero(props, "automationId", e.AutomationID)
	step := setAutomationStep(props, e.AutomationStep)
	setNonZero(props, MachineProperty, e.Machine)
	return Projection{
		OccurredAt: e.ObservedAt,
		Action:     action, ContactID: e.ContactID,
		AutomationID: e.AutomationID, AutomationStep: step,
		BroadcastID: e.BroadcastID, URL: e.URL, Machine: e.Machine, Properties: props,
	}
}

// SmsClicked is a click on a short tracked link of an SMS (sms.clicked).
type SmsClicked LinkClick

func (*SmsClicked) EventName() string  { return systemevent.SmsClicked }
func (*SmsClicked) EventVersion() int  { return 1 }
func (e *SmsClicked) Workspace() int64 { return e.WorkspaceID }
func (e *SmsClicked) EventID() string  { return e.DedupID }

// Project is the click's Event row, its number as the row's phone, as an SMS Event's.
func (e *SmsClicked) Project() Projection {
	p := (*LinkClick)(e).project(systemevent.SmsClicked)
	p.Phone = e.Destination
	return p
}

// TelegramClicked is a click on a short tracked link of a Telegram message (telegram.clicked);
// Telegram's link-preview fetcher is among the machine hits.
type TelegramClicked LinkClick

func (*TelegramClicked) EventName() string  { return systemevent.TelegramClicked }
func (*TelegramClicked) EventVersion() int  { return 1 }
func (e *TelegramClicked) Workspace() int64 { return e.WorkspaceID }
func (e *TelegramClicked) EventID() string  { return e.DedupID }
func (e *TelegramClicked) Project() Projection {
	return (*LinkClick)(e).project(systemevent.TelegramClicked)
}

// Ways a Contact stops marketing on a Channel, the `via` property of email.unsubscribed,
// telegram.unsubscribed and sms.unsubscribed.
const (
	// UnsubscribedByKeyword is `/stop` or a STOP keyword.
	UnsubscribedByKeyword = "keyword"
	// UnsubscribedByButton is a press on a message's unsubscribe button.
	UnsubscribedByButton = "button"
	// UnsubscribedByBlock is the person blocking the bot, which Telegram reported by an update or
	// by refusing a send.
	UnsubscribedByBlock = "block"
	// UnsubscribedByLink is a click on the `unsubscribe_url` link of a message, scoped to its source:
	// on email the opt-out made on the page that link leads to.
	UnsubscribedByLink = "link"
	// UnsubscribedByOneClick is a mailbox provider's one-click request on an email's
	// `List-Unsubscribe` link (`List-Unsubscribe-Post`, RFC 8058).
	UnsubscribedByOneClick = "one_click"
	// UnsubscribedByManual is an opt-out recorded by hand, through the app or the API.
	UnsubscribedByManual = "manual"
	// UnsubscribedByImported is an opt-out an import brought from another platform (ADR 0138).
	UnsubscribedByImported = "imported"
	// UnsubscribedByRefusedSend is a provider refusing a send because the number opted out.
	UnsubscribedByRefusedSend = "refused_send"
)

// TelegramUnsubscribed is a Contact's Channel-wide Telegram opt-out (telegram.unsubscribed), recorded
// with the opt-out in one transaction. Via says how, IntegrationID names the bot it came through (a
// link's, the bot its message went out through), and the Broadcast or Automation of the message a
// button was pressed on is named when it resolves.
// Destination is the Telegram user id the opt-out is of, as sms.unsubscribed carries the number.
// DedupID is unique per Contact, so a redelivery records nothing twice.
type TelegramUnsubscribed struct {
	WorkspaceID   int64  `json:"workspaceId"`
	ContactID     int64  `json:"contactId"`
	Email         string `json:"email,omitempty"`
	Destination   string `json:"destination"`
	IntegrationID int64  `json:"integrationId,omitempty"`
	Via           string `json:"via"`
	BroadcastID   int64  `json:"broadcastId,omitempty"`
	AutomationID  int64  `json:"automationId,omitempty"`
	DedupID       string `json:"dedupId,omitempty"`
}

func (*TelegramUnsubscribed) EventName() string  { return systemevent.TelegramUnsubscribed }
func (*TelegramUnsubscribed) EventVersion() int  { return 1 }
func (e *TelegramUnsubscribed) Workspace() int64 { return e.WorkspaceID }
func (e *TelegramUnsubscribed) EventID() string  { return e.DedupID }
func (e *TelegramUnsubscribed) Project() Projection {
	props := map[string]any{"via": e.Via, DestinationProperty: e.Destination}
	setNonZero(props, "integrationId", e.IntegrationID)
	setNonZero(props, "broadcastId", e.BroadcastID)
	setNonZero(props, "automationId", e.AutomationID)
	return Projection{
		Subject: e.Email, Action: systemevent.TelegramUnsubscribed, Email: e.Email, ContactID: e.ContactID,
		AutomationID: e.AutomationID, BroadcastID: e.BroadcastID, Properties: props,
	}
}

// SmsUnsubscribed is the Channel-wide SMS opt-out of a Contact's number (sms.unsubscribed),
// recorded with the opt-out in one transaction, only when the opt-out is new: a stop of a number
// already opted out records nothing (ADR 0114). Via says how. Only the unsubscribe link of a text
// the number received names that text's Broadcast or Automation (ADR 0115). DedupID names the
// opt-out, not the number, so a redelivery records nothing twice, a stop after a START records
// again, and an erased Event's source id keeps no number.
type SmsUnsubscribed struct {
	WorkspaceID  int64  `json:"workspaceId"`
	ContactID    int64  `json:"contactId"`
	Email        string `json:"email,omitempty"`
	Phone        string `json:"phone"`
	Via          string `json:"via"`
	BroadcastID  int64  `json:"broadcastId,omitempty"`
	AutomationID int64  `json:"automationId,omitempty"`
	DedupID      string `json:"dedupId,omitempty"`
}

func (*SmsUnsubscribed) EventName() string  { return systemevent.SmsUnsubscribed }
func (*SmsUnsubscribed) EventVersion() int  { return 1 }
func (e *SmsUnsubscribed) Workspace() int64 { return e.WorkspaceID }
func (e *SmsUnsubscribed) EventID() string  { return e.DedupID }
func (e *SmsUnsubscribed) Project() Projection {
	props := map[string]any{"via": e.Via}
	setNonZero(props, "broadcastId", e.BroadcastID)
	setNonZero(props, "automationId", e.AutomationID)
	return Projection{
		Subject: e.Email, Action: systemevent.SmsUnsubscribed, Email: e.Email, Phone: e.Phone, ContactID: e.ContactID,
		AutomationID: e.AutomationID, BroadcastID: e.BroadcastID, Properties: props,
	}
}

type causeKey struct{}

// CausedBy returns ctx for the work of a Rule's Action: an event published in it carries cause
// as its envelope's CausedBy, and the Rules consumer skips it, so Rules never chain (ADR 0054).
// It is not carried into the jobs the work queues: the steps of an Enrollment a Rule made are the
// Automation's, not the Rule's.
func CausedBy(ctx context.Context, cause string) context.Context {
	return context.WithValue(ctx, causeKey{}, cause)
}

// causeOf is the cause ctx carries, "" outside the work of a Rule's Action.
func causeOf(ctx context.Context) string {
	cause, _ := ctx.Value(causeKey{}).(string)
	return cause
}

type sendLockKey struct{}

// SendLocked returns ctx for a write made through an Agent connection without mcp:send (ADR 0132): an
// event published in it carries the mark on its envelope (Envelope.SendLocked), and a marked Event
// enrolls no one and fires no Rule, so what such an Agent connection writes starts nothing that sends. Like
// CausedBy, it is not carried into the jobs the write queues.
func SendLocked(ctx context.Context) context.Context {
	return context.WithValue(ctx, sendLockKey{}, true)
}

// IsSendLocked reports whether ctx is that of a write made through an Agent connection without mcp:send
// (SendLocked): what is written in it is marked, the Contact as the events it publishes.
func IsSendLocked(ctx context.Context) bool {
	locked, _ := ctx.Value(sendLockKey{}).(bool)
	return locked
}
