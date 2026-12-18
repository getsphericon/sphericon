package sendingevents

import (
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// MessageClick records one visit to a tracked link and the Outbound message it came from.
// Separate visits get separate envelope IDs. A replay uses the original occurrence identity.
type MessageClick struct {
	Channel           channels.Channel   `json:"channel"`
	Email             string             `json:"email,omitempty"`
	EnrollmentID      int64              `json:"enrollmentId,omitempty"`
	Surface           string             `json:"surface,omitempty"`
	SendingSource     sendingsource.Kind `json:"sendingSource,omitempty"`
	SendingDomain     string             `json:"sendingDomain,omitempty"`
	ProviderMessageID string             `json:"providerMessageId,omitempty"`
	ObservedAt        time.Time          `json:"observedAt,omitzero"`
	WorkspaceID       int64              `json:"workspaceId"`
	ContactID         int64              `json:"contactId"`
	Destination       string             `json:"destination"`
	IntegrationID     int64              `json:"integrationId,omitempty"`
	URL               string             `json:"url"`
	BroadcastID       int64              `json:"broadcastId,omitempty"`
	AutomationID      int64              `json:"automationId,omitempty"`
	OutboundMessageID int64              `json:"outboundMessageId"`
	Machine           bool               `json:"machine,omitempty"`
	DedupID           string             `json:"dedupId,omitempty"`
	// The version and the Step of the Automation message, as EmailEngagement's.
	AutomationStep *automationstep.Sent `json:"automationStep,omitempty"`
}

func (*MessageClick) EventName() string         { return systemevent.MessageClicked }
func (*MessageClick) EventVersion() int         { return 1 }
func (e *MessageClick) Workspace() int64        { return e.WorkspaceID }
func (e *MessageClick) EventID() string         { return e.DedupID }
func (*MessageClick) OnErasure() events.Erasure { return events.ErasureKept }

func (e *MessageClick) Project() events.Projection {
	props := map[string]any{
		"channel": string(e.Channel), "url": e.URL, "destination": e.Destination,
		events.OutboundMessageIDProperty: e.OutboundMessageID, events.MachineProperty: e.Machine,
	}
	events.SetNonZero(props, "enrollmentId", e.EnrollmentID)
	events.SetNonZero(props, "surface", e.Surface)
	events.SetNonZero(props, events.SendingSourceProperty, e.SendingSource)
	events.SetNonZero(props, "sendingDomain", e.SendingDomain)
	events.SetNonZero(props, "providerMessageId", e.ProviderMessageID)
	events.SetNonZero(props, "integrationId", e.IntegrationID)
	events.SetNonZero(props, "broadcastId", e.BroadcastID)
	events.SetNonZero(props, "automationId", e.AutomationID)
	step := setAutomationStep(props, e.AutomationStep)
	p := events.Projection{
		OccurredAt: e.ObservedAt,
		Action:     e.EventName(), Subject: e.Email, Email: e.Email, ContactID: e.ContactID,
		AutomationID: e.AutomationID, AutomationStep: step,
		BroadcastID: e.BroadcastID, URL: e.URL, Machine: e.Machine, Properties: props,
	}
	if e.Channel == channels.SMS {
		p.Phone = e.Destination
	}
	return p
}

type messageClickData struct {
	Channel           channels.Channel    `json:"channel"`
	Email             *string             `json:"email"`
	EnrollmentID      *string             `json:"enrollmentId"`
	Surface           *string             `json:"surface"`
	SendingSource     *sendingsource.Kind `json:"sendingSource"`
	SendingDomain     *string             `json:"sendingDomain"`
	ProviderMessageID *string             `json:"providerMessageId"`
	ObservedAt        *time.Time          `json:"observedAt"`
	ContactID         *string             `json:"contactId"`
	Destination       string              `json:"destination"`
	IntegrationID     *string             `json:"integrationId"`
	URL               string              `json:"url"`
	BroadcastID       *string             `json:"broadcastId"`
	AutomationID      *string             `json:"automationId"`
	AutomationStep    *automationStepData `json:"automationStep"`
	OutboundMessageID string              `json:"outboundMessageId"`
	Machine           bool                `json:"machine"`
}

func (e *MessageClick) WebhookShape() any {
	return messageClickData{
		Channel: e.Channel, Email: events.TextOrNull(e.Email), EnrollmentID: events.PublicIDOrNull(e.EnrollmentID),
		Surface: events.TextOrNull(e.Surface), SendingSource: events.TextOrNull(e.SendingSource),
		SendingDomain: events.TextOrNull(e.SendingDomain), ProviderMessageID: events.TextOrNull(e.ProviderMessageID),
		ObservedAt: events.TimeOrNull(e.ObservedAt), ContactID: events.PublicIDOrNull(e.ContactID), Destination: e.Destination,
		IntegrationID: events.PublicIDOrNull(e.IntegrationID), URL: e.URL, BroadcastID: events.PublicIDOrNull(e.BroadcastID),
		AutomationID: events.PublicIDOrNull(e.AutomationID), AutomationStep: automationStepOrNull(e.AutomationStep),
		OutboundMessageID: events.PublicID(e.OutboundMessageID), Machine: e.Machine,
	}
}

func (e *MessageClick) WebhookSample(s events.Sample) events.DomainEvent {
	*e = MessageClick{
		Channel:    channels.Channel(s.Channel),
		ObservedAt: s.At, WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID,
		URL: sampleURL, AutomationID: sampleAutomation, OutboundMessageID: sampleMessageID,
		AutomationStep: s.Step, Surface: "automation", SendingSource: sendingsource.KindAutomation,
	}
	switch e.Channel {
	case channels.SMS:
		e.Destination = events.SamplePhone
	case channels.Telegram:
		e.Destination = "123456789"
	default:
		e.Channel, e.Email, e.Destination = channels.Email, events.SampleEmail, events.SampleEmail
	}
	return e
}
