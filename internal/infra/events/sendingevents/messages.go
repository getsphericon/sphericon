package sendingevents

import (
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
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

func (e *SmsReceived) WebhookShape() any {
	return smsReceivedWebhookData{
		ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), Phone: e.Phone,
		IntegrationID: events.PublicID(e.IntegrationID), Text: e.Text,
	}
}

func (e *SmsReceived) WebhookSample(s events.Sample) events.DomainEvent {
	*e = SmsReceived{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, Phone: events.SamplePhone,
		IntegrationID: events.SampleIntegrationID, Text: "Hello",
	}
	return e
}

// WhatsAppReceived is a message a Contact sent from its number to a WhatsApp Integration's number
// (whatsapp.received), recorded in the transaction of the Ingest request. It reads as SmsReceived.
type WhatsAppReceived struct {
	WorkspaceID   int64  `json:"workspaceId"`
	ContactID     int64  `json:"contactId"`
	Email         string `json:"email,omitempty"`
	Phone         string `json:"phone"`
	IntegrationID int64  `json:"integrationId"`
	Text          string `json:"text"`
	DedupID       string `json:"dedupId,omitempty"`
}

func (*WhatsAppReceived) EventName() string  { return systemevent.WhatsappReceived }
func (*WhatsAppReceived) EventVersion() int  { return 1 }
func (e *WhatsAppReceived) Workspace() int64 { return e.WorkspaceID }
func (e *WhatsAppReceived) EventID() string  { return e.DedupID }
func (e *WhatsAppReceived) Project() events.Projection {
	return events.Projection{
		Subject: e.Email, Action: systemevent.WhatsappReceived, Email: e.Email, Phone: e.Phone, ContactID: e.ContactID,
		Properties: map[string]any{"integrationId": e.IntegrationID, "text": e.Text},
	}
}

func (e *WhatsAppReceived) WebhookShape() any {
	return whatsAppReceivedWebhookData{
		ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), Phone: e.Phone,
		IntegrationID: events.PublicID(e.IntegrationID), Text: e.Text,
	}
}

func (e *WhatsAppReceived) WebhookSample(s events.Sample) events.DomainEvent {
	*e = WhatsAppReceived{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, Phone: events.SamplePhone,
		IntegrationID: events.SampleIntegrationID, Text: "Hello",
	}
	return e
}

// WhatsAppRead is a person's read of a WhatsApp message (whatsapp.read, ADR 0079). It is no open:
// a read is counted in WhatsApp's figures alone.
type WhatsAppRead struct {
	WorkspaceID       int64                  `json:"workspaceId"`
	ContactID         int64                  `json:"contactId,omitempty"`
	Email             string                 `json:"email,omitempty"`
	Destination       string                 `json:"destination,omitempty"`
	IntegrationID     int64                  `json:"integrationId"`
	OutboundMessageID int64                  `json:"outboundMessageId"`
	ProviderMessageID string                 `json:"providerMessageId,omitempty"`
	Surface           messagesurface.Surface `json:"surface,omitempty"`
	SendingSource     sendingsource.Kind     `json:"sendingSource,omitempty"`
	BroadcastID       int64                  `json:"broadcastId,omitempty"`
	AutomationID      int64                  `json:"automationId,omitempty"`
	AutomationStep    *automationstep.Sent   `json:"automationStep,omitempty"`
	EnrollmentID      int64                  `json:"enrollmentId,omitempty"`
	ObservedAt        time.Time              `json:"observedAt,omitzero"`
	DedupID           string                 `json:"dedupId,omitempty"`
}

func (*WhatsAppRead) EventName() string  { return systemevent.WhatsappRead }
func (*WhatsAppRead) EventVersion() int  { return 1 }
func (e *WhatsAppRead) Workspace() int64 { return e.WorkspaceID }
func (e *WhatsAppRead) EventID() string  { return e.DedupID }
func (e *WhatsAppRead) Project() events.Projection {
	props := map[string]any{}
	events.SetNonZero(props, "destination", e.Destination)
	events.SetNonZero(props, "integrationId", e.IntegrationID)
	events.SetNonZero(props, "providerMessageId", e.ProviderMessageID)
	events.SetNonZero(props, systemevent.SurfaceProperty, e.Surface)
	events.SetNonZero(props, events.SendingSourceProperty, e.SendingSource)
	events.SetNonZero(props, events.OutboundMessageIDProperty, e.OutboundMessageID)
	events.SetNonZero(props, "broadcastId", e.BroadcastID)
	events.SetNonZero(props, "automationId", e.AutomationID)
	step := setAutomationStep(props, e.AutomationStep)
	events.SetNonZero(props, "enrollmentId", e.EnrollmentID)
	return events.Projection{
		OccurredAt: e.ObservedAt, Subject: e.Email, Action: systemevent.WhatsappRead, Email: e.Email, Properties: props,
		ContactID: e.ContactID, AutomationID: e.AutomationID, AutomationStep: step, BroadcastID: e.BroadcastID,
	}
}

func (e *WhatsAppRead) WebhookShape() any {
	return whatsAppReadWebhookData{
		ObservedAt: events.TimeOrNull(e.ObservedAt), ContactID: events.PublicIDOrNull(e.ContactID), Email: events.TextOrNull(e.Email),
		Destination: events.TextOrNull(e.Destination), IntegrationID: events.PublicID(e.IntegrationID),
		OutboundMessageID: events.PublicID(e.OutboundMessageID), ProviderMessageID: events.TextOrNull(e.ProviderMessageID),
		BroadcastID: events.PublicIDOrNull(e.BroadcastID), AutomationID: events.PublicIDOrNull(e.AutomationID),
		AutomationStep: automationStepOrNull(e.AutomationStep), EnrollmentID: events.PublicIDOrNull(e.EnrollmentID),
		Surface: events.TextOrNull(e.Surface), SendingSource: events.TextOrNull(e.SendingSource),
	}
}

func (e *WhatsAppRead) WebhookSample(s events.Sample) events.DomainEvent {
	*e = WhatsAppRead{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, Destination: events.SamplePhone,
		IntegrationID: events.SampleIntegrationID, OutboundMessageID: events.SampleMessageID, ProviderMessageID: "provider-message-1",
		Surface: messagesurface.Broadcast, SendingSource: sendingsource.KindBroadcasts, BroadcastID: events.SampleBroadcastID,
		ObservedAt: s.At,
	}
	return e
}
