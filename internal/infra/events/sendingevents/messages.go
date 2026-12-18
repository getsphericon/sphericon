package sendingevents

import (
	"github.com/getsphericon/sphericon/internal/infra/events"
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
		IntegrationID: sampleIntegration, Text: "Hello",
	}
	return e
}

// messageSent holds the send references of an SMS delivery notice.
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
}

// messageSentData holds the send references of an SMS delivery webhook.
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
		WorkspaceID: ws, ContactID: events.SampleContactID, Email: events.SampleEmail, IntegrationID: sampleIntegration,
		Destination: destination, BroadcastID: sampleBroadcastID, AutomationID: sampleAutomation,
		OutboundMessageID: sampleMessageID, Surface: "broadcast", SendingSource: sendingsource.KindBroadcasts,
	}
}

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
