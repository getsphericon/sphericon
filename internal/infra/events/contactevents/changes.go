package contactevents

import (
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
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
func (e *ContactTagChange) Project() events.Projection {
	return events.Projection{
		Subject: e.Email, Action: e.Action, Email: e.Email, ContactID: e.ContactID,
		Properties: map[string]any{events.TagProperty: e.Tag},
	}
}

// ContactFieldChanged is a Contact's profile field taking a value it did not hold: set where it had
// none, changed, or cleared. Value is the new value; a cleared field has none, and the old value is
// never recorded.
type ContactFieldChanged struct {
	WorkspaceID int64  `json:"workspaceId"`
	ContactID   int64  `json:"contactId"`
	Email       string `json:"email,omitempty"`
	Key         string `json:"key,omitempty"`
	CoreField   string `json:"coreField,omitempty"`
	Value       any    `json:"value,omitempty"`
}

func (*ContactFieldChanged) EventName() string  { return systemevent.ContactFieldChanged }
func (*ContactFieldChanged) EventVersion() int  { return 1 }
func (e *ContactFieldChanged) Workspace() int64 { return e.WorkspaceID }
func (e *ContactFieldChanged) Project() events.Projection {
	return events.Projection{
		Subject: e.Email, Action: systemevent.ContactFieldChanged, Email: e.Email, ContactID: e.ContactID,
		Properties: e.fieldProperties(),
	}
}

func (e *ContactFieldChanged) fieldProperties() map[string]any {
	props := map[string]any{"operation": "cleared"}
	if e.CoreField != "" {
		props["fieldKind"] = "core"
		props["coreField"] = e.CoreField
	} else {
		props["fieldKind"] = "custom"
		props[events.FieldKeyProperty] = e.Key
	}
	if e.Value != nil {
		props["operation"] = "set"
		props["newValue"] = e.Value
	}
	return props
}

// BindingChange is a Binding becoming a Contact's (`<channel>.bound`), recorded in the transaction
// that moved it: on Telegram the `/start`'s, and on any Channel a proven Identify's that hands a
// Visitor's Bindings over (ADR 0179). The Integration is the one the Binding is on, a property
// `integrationId` a Trigger, a Rule or a Segment may read. DedupID is unique per fact so that the
// same update's two events (one Contact's unbound, another's bound) both stand and a redelivery of
// the update records neither twice.
type BindingChange struct {
	Action        string `json:"action"` // <channel>.bound: telegram.bound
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
func (e *BindingChange) Project() events.Projection {
	return events.Projection{
		Subject: e.Email, Action: e.Action, Email: e.Email, ContactID: e.ContactID,
		Properties: map[string]any{"integrationId": e.IntegrationID},
	}
}

// TelegramUnbound is a Telegram chat leaving a Contact (telegram.unbound), recorded in the
// transaction that took it: the chat moved to another Contact by a `/start` (Via moved), or
// Telegram no longer reaches it (Via gone). It is a record, not a reaction (ADR 0301): History, a
// Segment's count and a webhook read it, and no Rule or Automation selects it. A gone chat is a
// machine observation, flagged for the receivers; the Event's machine column stays an open's or a
// click's (Projection.Machine), so History shows it. DedupID is unique per fact.
type TelegramUnbound struct {
	WorkspaceID   int64                          `json:"workspaceId"`
	ContactID     int64                          `json:"contactId"`
	Email         string                         `json:"email,omitempty"`
	IntegrationID int64                          `json:"integrationId"`
	Via           systemevent.TelegramUnboundVia `json:"via"`
	DedupID       string                         `json:"dedupId,omitempty"`
}

func (*TelegramUnbound) EventName() string  { return systemevent.TelegramUnbound }
func (*TelegramUnbound) EventVersion() int  { return 1 }
func (e *TelegramUnbound) Workspace() int64 { return e.WorkspaceID }
func (e *TelegramUnbound) EventID() string  { return e.DedupID }
func (e *TelegramUnbound) Project() events.Projection {
	return events.Projection{
		Subject: e.Email, Action: systemevent.TelegramUnbound, Email: e.Email, ContactID: e.ContactID,
		Properties: map[string]any{"integrationId": e.IntegrationID, events.ViaProperty: string(e.Via), events.MachineProperty: e.machine()},
	}
}

// machine reports whether the loss is a machine observation: Telegram no longer reaching the chat.
func (e *TelegramUnbound) machine() bool { return e.Via == systemevent.TelegramUnboundGone }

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
func (e *TelegramReceived) Project() events.Projection {
	return events.Projection{
		Subject: e.Email, Action: systemevent.TelegramReceived, Email: e.Email, ContactID: e.ContactID,
		Properties: map[string]any{"integrationId": e.IntegrationID, "text": e.Text},
	}
}

// TelegramUnsubscribed is a Contact's Telegram opt-out (telegram.unsubscribed), recorded
// with the opt-out in one transaction. Via says how, IntegrationID names the bot it came through (a
// link's, the bot its message went out through), and the Broadcast or Automation of the message a
// button was pressed on is named when it resolves.
// Destination is the Telegram user id the opt-out is of, as sms.unsubscribed carries the number.
// DedupID is unique per Contact, so a redelivery records nothing twice.
type TelegramUnsubscribed struct {
	ObservedAt    time.Time `json:"observedAt,omitzero"`
	WorkspaceID   int64     `json:"workspaceId"`
	ContactID     int64     `json:"contactId"`
	Email         string    `json:"email,omitempty"`
	Destination   string    `json:"destination"`
	IntegrationID int64     `json:"integrationId,omitempty"`
	Via           string    `json:"via"`
	Scope         string    `json:"scope,omitempty"`
	BroadcastID   int64     `json:"broadcastId,omitempty"`
	AutomationID  int64     `json:"automationId,omitempty"`
	DedupID       string    `json:"dedupId,omitempty"`
}

func (*TelegramUnsubscribed) EventName() string  { return systemevent.TelegramUnsubscribed }
func (*TelegramUnsubscribed) EventVersion() int  { return 1 }
func (e *TelegramUnsubscribed) Workspace() int64 { return e.WorkspaceID }
func (e *TelegramUnsubscribed) EventID() string  { return e.DedupID }
func (e *TelegramUnsubscribed) Project() events.Projection {
	props := map[string]any{events.ViaProperty: e.Via, events.DestinationProperty: e.Destination}
	events.SetNonZero(props, "integrationId", e.IntegrationID)
	events.SetNonZero(props, events.OptOutScopeProperty, e.Scope)
	events.SetNonZero(props, "broadcastId", e.BroadcastID)
	events.SetNonZero(props, "automationId", e.AutomationID)
	return events.Projection{
		Subject: e.Email, OccurredAt: e.ObservedAt, Action: systemevent.TelegramUnsubscribed, Email: e.Email, ContactID: e.ContactID,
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
	ObservedAt   time.Time `json:"observedAt,omitzero"`
	WorkspaceID  int64     `json:"workspaceId"`
	ContactID    int64     `json:"contactId"`
	Email        string    `json:"email,omitempty"`
	Phone        string    `json:"phone"`
	Via          string    `json:"via"`
	BroadcastID  int64     `json:"broadcastId,omitempty"`
	AutomationID int64     `json:"automationId,omitempty"`
	DedupID      string    `json:"dedupId,omitempty"`
}

func (*SmsUnsubscribed) EventName() string  { return systemevent.SmsUnsubscribed }
func (*SmsUnsubscribed) EventVersion() int  { return 1 }
func (e *SmsUnsubscribed) Workspace() int64 { return e.WorkspaceID }
func (e *SmsUnsubscribed) EventID() string  { return e.DedupID }
func (e *SmsUnsubscribed) Project() events.Projection {
	props := map[string]any{events.ViaProperty: e.Via}
	events.SetNonZero(props, "broadcastId", e.BroadcastID)
	events.SetNonZero(props, "automationId", e.AutomationID)
	return events.Projection{
		Subject: e.Email, OccurredAt: e.ObservedAt, Action: systemevent.SmsUnsubscribed, Email: e.Email, Phone: e.Phone, ContactID: e.ContactID,
		AutomationID: e.AutomationID, BroadcastID: e.BroadcastID, Properties: props,
	}
}
