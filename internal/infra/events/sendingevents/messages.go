package sendingevents

import (
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// SmsReceived is a text a Contact sent from its phone to an SMS Integration's sender
// (sms.received), recorded in the transaction of the Ingest request. Phone is the sender's number
// in E.164, the Contact's phone; Text is the message cut by events.ReceivedText; the Integration is the
// one the text reached, a property `integrationId` next to `text` that a Trigger, a Rule or a
// Segment may read. DedupID is the message's key, so a redelivery records nothing twice.
type SmsReceived struct {
	WorkspaceID   int64  `json:"workspaceId"`
	ContactID     int64  `json:"contactId"`
	Email         string `json:"email,omitempty"`
	Phone         string `json:"phone"`
	IntegrationID int64  `json:"integrationId"`
	Text          string `json:"text"`
	DedupID       string `json:"dedupId,omitempty"`
}

func (*SmsReceived) EventName() string  { return systemevent.SmsReceived }
func (*SmsReceived) EventVersion() int  { return 1 }
func (e *SmsReceived) Workspace() int64 { return e.WorkspaceID }
func (e *SmsReceived) EventID() string  { return e.DedupID }
func (e *SmsReceived) Project() events.Projection {
	return events.Projection{
		Subject: e.Email, Action: systemevent.SmsReceived, Email: e.Email, Phone: e.Phone, ContactID: e.ContactID,
		Properties: map[string]any{"integrationId": e.IntegrationID, "text": e.Text},
	}
}

type smsReceivedData struct {
	ContactID     string  `json:"contactId"`
	Email         *string `json:"email"`
	Phone         string  `json:"phone"`
	IntegrationID string  `json:"integrationId"`
	Text          string  `json:"text"`
}

func (e *SmsReceived) WebhookShape() any {
	return smsReceivedData{
		ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), Phone: e.Phone,
		IntegrationID: events.PublicID(e.IntegrationID), Text: e.Text,
	}
}

func (e *SmsReceived) WebhookSample(s events.Sample) events.DomainEvent {
	*e = SmsReceived{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, Phone: events.SamplePhone,
		IntegrationID: events.SampleIntegration, Text: "Hello",
	}
	return e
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
func (e *messageSent) project(action string) events.Projection {
	props := map[string]any{"destination": e.Destination, events.OutboundMessageIDProperty: e.OutboundMessageID}
	events.SetNonZero(props, "integrationId", e.IntegrationID)
	events.SetNonZero(props, "broadcastId", e.BroadcastID)
	events.SetNonZero(props, "automationId", e.AutomationID)
	events.SetNonZero(props, "surface", e.Surface)
	events.SetNonZero(props, events.SendingSourceProperty, e.SendingSource)
	return events.Projection{
		Subject: e.Email, Action: action, Email: e.Email, ContactID: e.ContactID,
		AutomationID: e.AutomationID, BroadcastID: e.BroadcastID, Properties: props,
	}
}

// messageSentData is the data of telegram.sent and sms.sent, and with ErrorCode of sms.delivered
// and sms.undelivered.
type messageSentData struct {
	ContactID         string              `json:"contactId"`
	Email             *string             `json:"email"`
	IntegrationID     *string             `json:"integrationId"`
	Destination       string              `json:"destination"`
	BroadcastID       *string             `json:"broadcastId"`
	AutomationID      *string             `json:"automationId"`
	OutboundMessageID string              `json:"outboundMessageId"`
	Surface           *string             `json:"surface"`
	SendingSource     *sendingsource.Kind `json:"sendingSource"`
}

func (e *messageSent) data() messageSentData {
	return messageSentData{
		ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), IntegrationID: events.PublicIDOrNull(e.IntegrationID),
		Destination: e.Destination, BroadcastID: events.PublicIDOrNull(e.BroadcastID), AutomationID: events.PublicIDOrNull(e.AutomationID),
		OutboundMessageID: events.PublicID(e.OutboundMessageID), Surface: events.TextOrNull(e.Surface), SendingSource: events.TextOrNull(e.SendingSource),
	}
}

func sampleSent(ws int64, destination string) messageSent {
	return messageSent{
		WorkspaceID: ws, ContactID: events.SampleContactID, Email: events.SampleEmail, IntegrationID: events.SampleIntegration,
		Destination: destination, BroadcastID: events.SampleBroadcastID, AutomationID: events.SampleAutomation,
		OutboundMessageID: events.SampleMessageID, Surface: "broadcast", SendingSource: sendingsource.KindBroadcasts,
	}
}

// TelegramSent is an Outbound send a bot's Telegram accepted (telegram.sent). Destination is the
// Telegram user id of the first Binding that accepted it.
type TelegramSent messageSent

func (*TelegramSent) EventName() string  { return systemevent.TelegramSent }
func (*TelegramSent) EventVersion() int  { return 1 }
func (e *TelegramSent) Workspace() int64 { return e.WorkspaceID }
func (e *TelegramSent) EventID() string  { return e.DedupID }
func (e *TelegramSent) Project() events.Projection {
	return (*messageSent)(e).project(systemevent.TelegramSent)
}
func (e *TelegramSent) WebhookShape() any { return (*messageSent)(e).data() }
func (e *TelegramSent) WebhookSample(s events.Sample) events.DomainEvent {
	*e = TelegramSent(sampleSent(s.WorkspaceID, "123456789"))
	return e
}
func (*TelegramSent) KeptOnErasure() {}

// SmsSent is an Outbound send the SMS provider accepted (sms.sent). Destination is the number in
// E.164.
type SmsSent messageSent

func (*SmsSent) EventName() string            { return systemevent.SmsSent }
func (*SmsSent) EventVersion() int            { return 1 }
func (e *SmsSent) Workspace() int64           { return e.WorkspaceID }
func (e *SmsSent) EventID() string            { return e.DedupID }
func (e *SmsSent) Project() events.Projection { return (*messageSent)(e).project(systemevent.SmsSent) }
func (e *SmsSent) WebhookShape() any          { return (*messageSent)(e).data() }
func (e *SmsSent) WebhookSample(s events.Sample) events.DomainEvent {
	*e = SmsSent(sampleSent(s.WorkspaceID, events.SamplePhone))
	return e
}
func (*SmsSent) KeptOnErasure() {}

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
func (e *SmsDelivery) Project() events.Projection {
	props := map[string]any{"destination": e.Destination, events.OutboundMessageIDProperty: e.OutboundMessageID}
	events.SetNonZero(props, "errorCode", e.ErrorCode)
	events.SetNonZero(props, "surface", e.Surface)
	events.SetNonZero(props, events.SendingSourceProperty, e.SendingSource)
	events.SetNonZero(props, "integrationId", e.IntegrationID)
	events.SetNonZero(props, "broadcastId", e.BroadcastID)
	events.SetNonZero(props, "automationId", e.AutomationID)
	return events.Projection{
		Subject: e.Email, Action: e.Action, Email: e.Email, ContactID: e.ContactID,
		AutomationID: e.AutomationID, BroadcastID: e.BroadcastID, Properties: props,
	}
}

type smsDeliveryData struct {
	messageSentData

	ErrorCode *string `json:"errorCode"`
}

func (e *SmsDelivery) WebhookShape() any {
	sent := messageSent{
		ContactID: e.ContactID, Email: e.Email, IntegrationID: e.IntegrationID, Destination: e.Destination,
		BroadcastID: e.BroadcastID, AutomationID: e.AutomationID, OutboundMessageID: e.OutboundMessageID,
		Surface: e.Surface, SendingSource: e.SendingSource,
	}
	return smsDeliveryData{messageSentData: sent.data(), ErrorCode: events.TextOrNull(e.ErrorCode)}
}

func (e *SmsDelivery) WebhookSample(s events.Sample) events.DomainEvent {
	sent := sampleSent(s.WorkspaceID, events.SamplePhone)
	*e = SmsDelivery{
		Action: s.Name, WorkspaceID: s.WorkspaceID, ContactID: sent.ContactID, Email: sent.Email, IntegrationID: sent.IntegrationID,
		Destination: sent.Destination, ErrorCode: "30003", BroadcastID: sent.BroadcastID, AutomationID: sent.AutomationID,
		OutboundMessageID: sent.OutboundMessageID, Surface: sent.Surface, SendingSource: sent.SendingSource,
	}
	return e
}

func (*SmsDelivery) KeptOnErasure() {}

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
func (e *LinkClick) project(action string) events.Projection {
	props := map[string]any{"url": e.URL, "destination": e.Destination, events.OutboundMessageIDProperty: e.OutboundMessageID}
	events.SetNonZero(props, "integrationId", e.IntegrationID)
	events.SetNonZero(props, "broadcastId", e.BroadcastID)
	events.SetNonZero(props, "automationId", e.AutomationID)
	step := setAutomationStep(props, e.AutomationStep)
	events.SetNonZero(props, events.MachineProperty, e.Machine)
	return events.Projection{
		OccurredAt: e.ObservedAt,
		Action:     action, ContactID: e.ContactID,
		AutomationID: e.AutomationID, AutomationStep: step,
		BroadcastID: e.BroadcastID, URL: e.URL, Machine: e.Machine, Properties: props,
	}
}

type linkClickData struct {
	ObservedAt        *time.Time          `json:"observedAt"`
	ContactID         string              `json:"contactId"`
	Destination       string              `json:"destination"`
	IntegrationID     *string             `json:"integrationId"`
	URL               string              `json:"url"`
	BroadcastID       *string             `json:"broadcastId"`
	AutomationID      *string             `json:"automationId"`
	AutomationStep    *automationStepData `json:"automationStep"`
	OutboundMessageID string              `json:"outboundMessageId"`
	Machine           bool                `json:"machine"`
}

func (e *LinkClick) data() linkClickData {
	return linkClickData{
		ObservedAt: events.TimeOrNull(e.ObservedAt), ContactID: events.PublicID(e.ContactID), Destination: e.Destination,
		IntegrationID: events.PublicIDOrNull(e.IntegrationID), URL: e.URL, BroadcastID: events.PublicIDOrNull(e.BroadcastID),
		AutomationID: events.PublicIDOrNull(e.AutomationID), AutomationStep: automationStepOrNull(e.AutomationStep),
		OutboundMessageID: events.PublicID(e.OutboundMessageID), Machine: e.Machine,
	}
}

func sampleClick(s events.Sample, destination string) LinkClick {
	return LinkClick{
		ObservedAt: s.At, WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Destination: destination, IntegrationID: events.SampleIntegration,
		URL: events.SampleURL, BroadcastID: events.SampleBroadcastID, AutomationID: events.SampleAutomation, OutboundMessageID: events.SampleMessageID,
		AutomationStep: s.Step,
	}
}

// SmsClicked is a click on a short tracked link of an SMS (sms.clicked).
type SmsClicked LinkClick

func (*SmsClicked) EventName() string  { return systemevent.SmsClicked }
func (*SmsClicked) EventVersion() int  { return 1 }
func (e *SmsClicked) Workspace() int64 { return e.WorkspaceID }
func (e *SmsClicked) EventID() string  { return e.DedupID }

// Project is the click's Event row, its number as the row's phone, as an SMS Event's.
func (e *SmsClicked) Project() events.Projection {
	p := (*LinkClick)(e).project(systemevent.SmsClicked)
	p.Phone = e.Destination
	return p
}
func (e *SmsClicked) WebhookShape() any { return (*LinkClick)(e).data() }
func (e *SmsClicked) WebhookSample(s events.Sample) events.DomainEvent {
	*e = SmsClicked(sampleClick(s, events.SamplePhone))
	return e
}
func (*SmsClicked) KeptOnErasure() {}

// TelegramClicked is a click on a short tracked link of a Telegram message (telegram.clicked);
// Telegram's link-preview fetcher is among the machine hits.
type TelegramClicked LinkClick

func (*TelegramClicked) EventName() string  { return systemevent.TelegramClicked }
func (*TelegramClicked) EventVersion() int  { return 1 }
func (e *TelegramClicked) Workspace() int64 { return e.WorkspaceID }
func (e *TelegramClicked) EventID() string  { return e.DedupID }
func (e *TelegramClicked) Project() events.Projection {
	return (*LinkClick)(e).project(systemevent.TelegramClicked)
}
func (e *TelegramClicked) WebhookShape() any { return (*LinkClick)(e).data() }
func (e *TelegramClicked) WebhookSample(s events.Sample) events.DomainEvent {
	*e = TelegramClicked(sampleClick(s, "123456789"))
	return e
}
func (*TelegramClicked) KeptOnErasure() {}
