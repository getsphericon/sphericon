package sendingevents

import (
	"strconv"
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// MessageOutcome is the final result of a logical Outbound message. Failure details from
// the provider stay on the Outbound message. Reason is a controlled code chosen by the sender.
type MessageOutcome struct {
	AutomationStep    *automationstep.Sent `json:"automationStep,omitempty"`
	EnrollmentID      int64                `json:"enrollmentId,omitempty"`
	Action            string               `json:"action"`
	ObservedAt        time.Time            `json:"observedAt,omitzero"`
	Channel           channels.Channel     `json:"channel"`
	WorkspaceID       int64                `json:"workspaceId"`
	ContactID         int64                `json:"contactId,omitempty"`
	Email             string               `json:"email,omitempty"`
	Destination       string               `json:"destination,omitempty"`
	IntegrationID     int64                `json:"integrationId,omitempty"`
	BroadcastID       int64                `json:"broadcastId,omitempty"`
	AutomationID      int64                `json:"automationId,omitempty"`
	OutboundMessageID int64                `json:"outboundMessageId"`
	Surface           string               `json:"surface"`
	SendingSource     sendingsource.Kind   `json:"sendingSource,omitempty"`
	SendingDomain     string               `json:"sendingDomain,omitempty"`
	ProviderMessageID string               `json:"providerMessageId,omitempty"`
	Reason            string               `json:"reason,omitempty"`
	Captured          bool                 `json:"captured,omitempty"`
}

func (e *MessageOutcome) EventName() string       { return e.Action }
func (*MessageOutcome) EventNames() []string      { return systemevent.MessageOutcomeActions }
func (*MessageOutcome) EventVersion() int         { return 1 }
func (e *MessageOutcome) Workspace() int64        { return e.WorkspaceID }
func (e *MessageOutcome) EventID() string         { return strconv.FormatInt(e.OutboundMessageID, 10) }
func (*MessageOutcome) OnErasure() events.Erasure { return events.ErasureKept }

func (e *MessageOutcome) Project() events.Projection {
	props := map[string]any{
		"channel": string(e.Channel), "surface": e.Surface, events.OutboundMessageIDProperty: e.OutboundMessageID,
	}
	events.SetNonZero(props, "destination", e.Destination)
	events.SetNonZero(props, "integrationId", e.IntegrationID)
	events.SetNonZero(props, "broadcastId", e.BroadcastID)
	events.SetNonZero(props, "automationId", e.AutomationID)
	events.SetNonZero(props, events.SendingSourceProperty, e.SendingSource)
	events.SetNonZero(props, "sendingDomain", e.SendingDomain)
	events.SetNonZero(props, "providerMessageId", e.ProviderMessageID)
	events.SetNonZero(props, "reason", e.Reason)
	events.SetNonZero(props, "captured", e.Captured)
	events.SetNonZero(props, "enrollmentId", e.EnrollmentID)
	step := setAutomationStep(props, e.AutomationStep)
	p := events.Projection{
		OccurredAt: e.ObservedAt, Action: e.Action, Subject: e.Email, Email: e.Email,
		ContactID: e.ContactID, AutomationID: e.AutomationID, BroadcastID: e.BroadcastID,
		Captured: e.Captured, Properties: props, AutomationStep: step,
	}
	if e.Channel == channels.SMS {
		p.Phone = e.Destination
	}
	return p
}

type messageOutcomeData struct {
	AutomationStep    *automationStepData `json:"automationStep"`
	EnrollmentID      *string             `json:"enrollmentId"`
	Channel           channels.Channel    `json:"channel"`
	ContactID         *string             `json:"contactId"`
	Email             *string             `json:"email"`
	Destination       *string             `json:"destination"`
	IntegrationID     *string             `json:"integrationId"`
	BroadcastID       *string             `json:"broadcastId"`
	AutomationID      *string             `json:"automationId"`
	OutboundMessageID string              `json:"outboundMessageId"`
	Surface           string              `json:"surface"`
	SendingSource     *sendingsource.Kind `json:"sendingSource"`
	SendingDomain     *string             `json:"sendingDomain"`
	ProviderMessageID *string             `json:"providerMessageId"`
	Reason            *string             `json:"reason"`
	Captured          bool                `json:"captured"`
}

func (e *MessageOutcome) WebhookShape() any {
	return messageOutcomeData{
		AutomationStep: automationStepOrNull(e.AutomationStep), EnrollmentID: events.PublicIDOrNull(e.EnrollmentID),
		Channel: e.Channel, ContactID: events.PublicIDOrNull(e.ContactID), Email: events.TextOrNull(e.Email),
		Destination: events.TextOrNull(e.Destination), IntegrationID: events.PublicIDOrNull(e.IntegrationID),
		BroadcastID: events.PublicIDOrNull(e.BroadcastID), AutomationID: events.PublicIDOrNull(e.AutomationID),
		OutboundMessageID: events.PublicID(e.OutboundMessageID), Surface: e.Surface,
		SendingSource: events.TextOrNull(e.SendingSource), SendingDomain: events.TextOrNull(e.SendingDomain),
		ProviderMessageID: events.TextOrNull(e.ProviderMessageID), Reason: events.TextOrNull(e.Reason), Captured: e.Captured,
	}
}

func (e *MessageOutcome) WebhookSample(s events.Sample) events.DomainEvent {
	*e = MessageOutcome{
		ObservedAt: s.At, Action: s.Name, WorkspaceID: s.WorkspaceID, Channel: channels.Channel(s.Channel),
		ContactID: events.SampleContactID, OutboundMessageID: sampleMessageID,
		AutomationID: sampleAutomation, AutomationStep: s.Step, EnrollmentID: 43,
		Surface: "automation", SendingSource: sendingsource.KindAutomation,
	}
	switch e.Channel {
	case channels.SMS:
		e.Destination = events.SamplePhone
	case channels.Telegram:
		e.Destination = "123456789"
	default:
		e.Channel, e.Email, e.Destination = channels.Email, events.SampleEmail, events.SampleEmail
		e.SendingDomain = "mail.example.com"
	}
	switch s.Name {
	case systemevent.MessageSent:
		e.ProviderMessageID = "provider-message-1"
	case systemevent.MessageSkipped:
		e.Reason = "suppressed"
	case systemevent.MessageFailed:
		e.Reason = "invalid_content"
	case systemevent.MessageUnconfirmed:
		e.Reason = "provider_answer_unknown"
	}
	return e
}
