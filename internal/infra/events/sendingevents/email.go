package sendingevents

import (
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// EmailEngagement is emitted when one of our emails is sent to a recipient, or
// when the recipient opens, clicks, or unsubscribes from a broadcast email.
// Action is the specific name; URL is set for clicks only. DedupID, when set,
// makes a second publish of the same send a repeat that is dropped — the
// send path sets it (a deterministic per-recipient/per-step key) so a job retry
// can't write a second email.sent row; open/click/unsubscribe leave it empty and
// fall back to the envelope ULID.
type EmailEngagement struct {
	ObservedAt  time.Time `json:"observedAt,omitzero"`
	Action      string    `json:"action"` // email.opened|email.unsubscribed
	WorkspaceID int64     `json:"workspaceId"`
	ContactID   int64     `json:"contactId"`
	Email       string    `json:"email"`
	BroadcastID int64     `json:"broadcastId"`
	URL         string    `json:"url,omitempty"`
	DedupID     string    `json:"dedupId,omitempty"`
	// Machine is set on an open or click made by software (ADR 0053): it stays in the Event log
	// and only a machine open figure counts it. It sets no rollup and starts no Automation.
	Machine bool `json:"machine,omitempty"`

	// The envelope an Outbound send stamps on email.sent (ADR 0015, ADR 0011):
	// which surface sent it, under which Sending source and Sending domain, and the
	// ids that tie the Event back to the Outbound message and the provider's copy.
	Surface           messagesurface.Surface `json:"surface,omitempty"`
	SendingSource     sendingsource.Kind     `json:"sendingSource,omitempty"`
	SendingDomain     string                 `json:"sendingDomain,omitempty"`
	AutomationID      int64                  `json:"automationId,omitempty"`
	OutboundMessageID int64                  `json:"outboundMessageId,omitempty"`
	ProviderMessageID string                 `json:"providerMessageId,omitempty"`
	// The version and the Step of the Automation message an open or a click is about (ADR 0122),
	// as the message holds them: a credit the click earns names its Step (ADR 0191).
	AutomationStep *automationstep.Sent `json:"automationStep,omitempty"`
	// Captured is set when the send went through a sender that delivers nowhere outside (a
	// Test inbox): Activity says "captured, not delivered".
	Captured bool `json:"captured,omitempty"`
	// Via is how the person unsubscribed, on email.unsubscribed: one of UnsubscribedBy*, as the
	// opt-out's row says.
	Via string `json:"via,omitempty"`
}

func (e *EmailEngagement) EventName() string { return e.Action }
func (*EmailEngagement) EventVersion() int   { return 1 }
func (e *EmailEngagement) Workspace() int64  { return e.WorkspaceID }
func (e *EmailEngagement) EventID() string   { return e.DedupID }
func (e *EmailEngagement) Project() events.Projection {
	props := map[string]any{}
	// Automation sends carry no broadcast, so omit broadcastId rather than write 0 —
	// otherwise a "broadcastId = 0" segment filter would select every automation send.
	events.SetNonZero(props, "broadcastId", e.BroadcastID)
	events.SetNonZero(props, "url", e.URL)
	events.SetNonZero(props, "surface", e.Surface)
	events.SetNonZero(props, events.SendingSourceProperty, e.SendingSource)
	events.SetNonZero(props, "sendingDomain", e.SendingDomain)
	events.SetNonZero(props, "providerMessageId", e.ProviderMessageID)
	events.SetNonZero(props, "automationId", e.AutomationID)
	step := setAutomationStep(props, e.AutomationStep)
	events.SetNonZero(props, events.OutboundMessageIDProperty, e.OutboundMessageID)
	events.SetNonZero(props, events.CapturedProperty, e.Captured)
	events.SetNonZero(props, events.MachineProperty, e.Machine)
	events.SetNonZero(props, "via", e.Via)
	return events.Projection{
		OccurredAt: e.ObservedAt,
		Subject:    e.Email, Action: e.Action, Email: e.Email, Properties: props, ContactID: e.ContactID,
		AutomationID: e.AutomationID, AutomationStep: step,
		BroadcastID: e.BroadcastID, URL: e.URL, Machine: e.Machine, Captured: e.Captured,
	}
}

// MessageDelivery is emitted when a provider reports what became of one of our sends: a
// Delivery notice (ADR 0053) ingested from a provider callback, e.g. SES via SNS. Action is
// the specific name. BounceKind distinguishes a hard bounce from a soft one and from a Sender rejection and is empty for
// the other kinds. EmailRunAt orders the evidence of a Soft bounce run (ADR 0186). ContactID is 0 when
// the address has no contact in the workspace; OutboundMessageID is 0 when the notice named no
// message or none matched, and the Event then stays at the level of the address.
type MessageDelivery struct {
	ReactionSuppressed bool                 `json:"reactionSuppressed,omitempty"`
	AutomationStep     *automationstep.Sent `json:"automationStep,omitempty"`
	EnrollmentID       int64                `json:"enrollmentId,omitempty"`
	Channel            channels.Channel     `json:"channel,omitempty"`
	Destination        string               `json:"destination,omitempty"`
	IntegrationID      int64                `json:"integrationId,omitempty"`
	ErrorCode          string               `json:"errorCode,omitempty"`
	EmailRunAt         time.Time            `json:"emailRunAt,omitzero"`
	// InComplaintRate says whether the Complaint rate counts the Event: its source reported both
	// complaints and deliveries when the notice arrived (ADR 0232). Only a delivery or a
	// complaint is ever counted.
	InComplaintRate bool                   `json:"inComplaintRate,omitempty"`
	ObservedAt      time.Time              `json:"observedAt,omitzero"`
	Action          string                 `json:"action"`
	WorkspaceID     int64                  `json:"workspaceId"`
	ContactID       int64                  `json:"contactId,omitempty"`
	Email           string                 `json:"email"`
	StatusCode      string                 `json:"statusCode,omitempty"` // RFC 3463 (bounces only)
	BounceKind      systemevent.BounceKind `json:"bounceKind,omitempty"` // bounces only
	Provider        string                 `json:"provider,omitempty"`   // ses, ...
	// SendingDomain is the domain the failed message was sent from (ADR 0011), so the
	// complaint/bounce rate can be grained per Sending domain.
	SendingDomain string `json:"sendingDomain,omitempty"`
	// Reason is the provider's short explanation of a bounce, delay or drop, at most
	// 500 characters.
	Reason string `json:"reason,omitempty"`
	// ProviderMessageID is the id the notice named, kept even when no Outbound message
	// matched it.
	ProviderMessageID string `json:"providerMessageId,omitempty"`
	// The Outbound message the notice was linked to, and where that message came from.
	OutboundMessageID int64                  `json:"outboundMessageId,omitempty"`
	Surface           messagesurface.Surface `json:"surface,omitempty"`
	SendingSource     sendingsource.Kind     `json:"sendingSource,omitempty"`
	BroadcastID       int64                  `json:"broadcastId,omitempty"`
	AutomationID      int64                  `json:"automationId,omitempty"`
	// DedupID is the stable upstream id (e.g. SNS messageId + recipient) used as
	// part of the Event's namespaced source identity, so a provider redelivery is a repeat.
	DedupID string `json:"dedupId,omitempty"`
	// Captured is set when the message went through a sender that delivers nowhere outside.
	Captured bool `json:"captured,omitempty"`
}

func (e *MessageDelivery) EventName() string { return e.Action }
func (*MessageDelivery) EventVersion() int   { return 1 }
func (e *MessageDelivery) Workspace() int64  { return e.WorkspaceID }
func (e *MessageDelivery) EventID() string   { return e.DedupID }
func (e *MessageDelivery) Project() events.Projection {
	props := map[string]any{}
	if e.shared() {
		props["channel"] = string(e.deliveryChannel())
		events.SetNonZero(props, "destination", e.Destination)
		events.SetNonZero(props, "integrationId", e.IntegrationID)
		events.SetNonZero(props, "errorCode", e.ErrorCode)
	}
	events.SetNonZero(props, systemevent.BounceKindProperty, e.BounceKind)
	events.SetNonZero(props, systemevent.StatusCodeProperty, e.StatusCode)
	events.SetNonZero(props, systemevent.ProviderProperty, e.Provider)
	events.SetNonZero(props, "sendingDomain", e.SendingDomain)
	events.SetNonZero(props, systemevent.ReasonProperty, e.Reason)
	events.SetNonZero(props, "providerMessageId", e.ProviderMessageID)
	events.SetNonZero(props, systemevent.SurfaceProperty, e.Surface)
	events.SetNonZero(props, events.SendingSourceProperty, e.SendingSource)
	events.SetNonZero(props, events.OutboundMessageIDProperty, e.OutboundMessageID)
	events.SetNonZero(props, "broadcastId", e.BroadcastID)
	events.SetNonZero(props, "automationId", e.AutomationID)
	events.SetNonZero(props, events.CapturedProperty, e.Captured)
	step := setAutomationStep(props, e.AutomationStep)
	events.SetNonZero(props, "enrollmentId", e.EnrollmentID)
	return events.Projection{
		EmailRunAt: e.EmailRunAt, EmailInComplaintRate: e.InComplaintRate, ReactionSuppressed: e.ReactionSuppressed,
		OccurredAt: e.ObservedAt,
		Subject:    e.Email, Action: e.Action, Email: e.Email, Properties: props, ContactID: e.ContactID,
		AutomationID: e.AutomationID, AutomationStep: step, BroadcastID: e.BroadcastID, Captured: e.Captured,
	}
}

func (e *EmailEngagement) WebhookShape() any {
	return emailEngagementWebhookData{
		ObservedAt: events.TimeOrNull(e.ObservedAt), ContactID: events.PublicIDOrNull(e.ContactID), Email: e.Email,
		BroadcastID: events.PublicIDOrNull(e.BroadcastID), AutomationID: events.PublicIDOrNull(e.AutomationID),
		AutomationStep: automationStepOrNull(e.AutomationStep), OutboundMessageID: events.PublicIDOrNull(e.OutboundMessageID),
		ProviderMessageID: events.TextOrNull(e.ProviderMessageID), URL: events.TextOrNull(e.URL), Machine: e.Machine,
		Surface: events.TextOrNull(e.Surface), SendingSource: events.TextOrNull(e.SendingSource),
		SendingDomain: events.TextOrNull(e.SendingDomain), Captured: e.Captured, Via: events.TextOrNull(e.Via),
	}
}

func (e *EmailEngagement) WebhookSample(s events.Sample) events.DomainEvent {
	*e = EmailEngagement{
		ObservedAt: s.At, Action: s.Name, WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail,
		BroadcastID: events.SampleBroadcastID, URL: sampleURL, Machine: false, Surface: messagesurface.Broadcast,
		SendingSource: sendingsource.KindBroadcasts, SendingDomain: "mail.example.com", AutomationID: events.SampleAutomationID,
		OutboundMessageID: events.SampleMessageID, ProviderMessageID: "provider-message-1", AutomationStep: s.Step, Via: events.UnsubscribedByLink,
	}
	return e
}

func (e *MessageDelivery) shared() bool {
	return e.Action == systemevent.MessageDelivered || e.Action == systemevent.MessageUndelivered
}

func (e *MessageDelivery) deliveryChannel() channels.Channel {
	if e.Channel == "" {
		return channels.Email
	}
	return e.Channel
}

func (e *MessageDelivery) WebhookShape() any {
	if e.shared() {
		return messageDeliveryWebhookData{
			Channel: e.deliveryChannel(), ObservedAt: events.TimeOrNull(e.ObservedAt),
			AutomationStep: automationStepOrNull(e.AutomationStep), EnrollmentID: events.PublicIDOrNull(e.EnrollmentID),
			ProviderMessageID: events.TextOrNull(e.ProviderMessageID),
			ContactID:         events.PublicIDOrNull(e.ContactID), Email: events.TextOrNull(e.Email),
			Destination: events.TextOrNull(e.Destination), IntegrationID: events.PublicIDOrNull(e.IntegrationID),
			OutboundMessageID: events.PublicIDOrNull(e.OutboundMessageID), BroadcastID: events.PublicIDOrNull(e.BroadcastID),
			AutomationID: events.PublicIDOrNull(e.AutomationID), Surface: events.TextOrNull(e.Surface),
			SendingSource: events.TextOrNull(e.SendingSource), SendingDomain: events.TextOrNull(e.SendingDomain),
			Reason: events.TextOrNull(e.Reason), ErrorCode: events.TextOrNull(e.ErrorCode), Captured: e.Captured,
		}
	}
	return emailDeliveryWebhookData{
		ObservedAt: events.TimeOrNull(e.ObservedAt), ContactID: events.PublicIDOrNull(e.ContactID), Email: e.Email,
		StatusCode: events.TextOrNull(e.StatusCode), BounceKind: events.TextOrNull(e.BounceKind), Provider: events.TextOrNull(e.Provider),
		Reason: events.TextOrNull(e.Reason), ProviderMessageID: events.TextOrNull(e.ProviderMessageID),
		OutboundMessageID: events.PublicIDOrNull(e.OutboundMessageID), BroadcastID: events.PublicIDOrNull(e.BroadcastID),
		AutomationID: events.PublicIDOrNull(e.AutomationID), Surface: events.TextOrNull(e.Surface),
		SendingSource: events.TextOrNull(e.SendingSource), SendingDomain: events.TextOrNull(e.SendingDomain), Captured: e.Captured,
	}
}

func (e *MessageDelivery) WebhookSample(s events.Sample) events.DomainEvent {
	if s.Name == systemevent.MessageDelivered || s.Name == systemevent.MessageUndelivered {
		*e = MessageDelivery{
			ObservedAt: s.At, Action: s.Name, WorkspaceID: s.WorkspaceID,
			ContactID: events.SampleContactID, Email: events.SampleEmail, Channel: channels.Email,
			SendingDomain: "mail.example.com", OutboundMessageID: events.SampleMessageID,
			Surface: messagesurface.Broadcast, SendingSource: sendingsource.KindBroadcasts, BroadcastID: events.SampleBroadcastID,
		}
		var phone channels.Channel
		if s.Name == systemevent.MessageUndelivered {
			phone = channels.SMS
		}
		switch s.Channel {
		case channels.SMS, channels.WhatsApp:
			phone = s.Channel
		case channels.Email, channels.Telegram:
		}
		if phone != "" {
			e.Channel, e.Destination, e.IntegrationID, e.SendingDomain = phone, events.SamplePhone, events.SampleIntegrationID, ""
		}
		if s.Name == systemevent.MessageUndelivered {
			e.ErrorCode, e.Reason = "30003", "unknown"
		}
		return e
	}
	*e = MessageDelivery{
		ObservedAt: s.At, Action: s.Name, WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail,
		StatusCode: "5.1.1", BounceKind: systemevent.BounceKindHard, Provider: "example-mail", SendingDomain: "mail.example.com",
		Reason: "mailbox does not exist", ProviderMessageID: "provider-message-1", OutboundMessageID: events.SampleMessageID,
		Surface: messagesurface.Broadcast, SendingSource: sendingsource.KindBroadcasts, BroadcastID: events.SampleBroadcastID,
		AutomationID: events.SampleAutomationID,
	}
	return e
}
