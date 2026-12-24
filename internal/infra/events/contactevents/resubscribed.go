package contactevents

import (
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"

	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// EmailResubscribed is the person's return to a Sending source of email they had left
// (email.resubscribed): the opt-out of Source is lifted, Via says how. It occurred at ObservedAt.
type EmailResubscribed struct {
	WorkspaceID int64              `json:"workspaceId"`
	ContactID   int64              `json:"contactId"`
	Email       string             `json:"email"`
	Source      sendingsource.Kind `json:"source"`
	// AutomationID is the Automation of an `automation` source.
	AutomationID int64 `json:"automationId,omitempty"`
	// TopicID is the Topic of a `topic` Source, 0 on any other kind.
	TopicID    int64     `json:"topicId,omitempty"`
	Via        string    `json:"via"`
	ObservedAt time.Time `json:"observedAt"`
	// Captured says the link was read in a Captured message (ADR 0058). Published as history.
	Captured bool `json:"captured,omitempty"`
}

func (*EmailResubscribed) EventName() string            { return systemevent.EmailResubscribed }
func (*EmailResubscribed) EventVersion() int            { return 1 }
func (e *EmailResubscribed) Workspace() int64           { return e.WorkspaceID }
func (e *EmailResubscribed) ObservationTime() time.Time { return e.ObservedAt }
func (e *EmailResubscribed) Project() events.Projection {
	props := map[string]any{"source": e.Source, events.ViaProperty: e.Via}
	events.SetNonZero(props, "automationId", e.AutomationID)
	events.SetNonZero(props, events.TopicIDProperty, e.TopicID)
	events.SetNonZero(props, events.CapturedProperty, e.Captured)
	return events.Projection{
		Subject: e.Email, Action: systemevent.EmailResubscribed, Email: e.Email, ContactID: e.ContactID,
		AutomationID: e.AutomationID, OccurredAt: e.ObservedAt, Properties: props, Captured: e.Captured,
	}
}

// TelegramResubscribed is a return to a source on the Preference page, or to the Channel
// after /start without a new Binding or an unblock (ADR 0211). Destination is the Telegram user.
// IntegrationID names the bot involved, when known. DedupID identifies a provider redelivery.
type TelegramResubscribed struct {
	WorkspaceID   int64              `json:"workspaceId"`
	ContactID     int64              `json:"contactId"`
	Email         string             `json:"email,omitempty"`
	Destination   string             `json:"destination"`
	IntegrationID int64              `json:"integrationId,omitempty"`
	Source        sendingsource.Kind `json:"source"`
	AutomationID  int64              `json:"automationId,omitempty"`
	TopicID       int64              `json:"topicId,omitempty"`
	Via           string             `json:"via,omitempty"`
	DedupID       string             `json:"dedupId,omitempty"`
	ObservedAt    time.Time          `json:"observedAt"`
}

func (*TelegramResubscribed) EventName() string            { return systemevent.TelegramResubscribed }
func (*TelegramResubscribed) EventVersion() int            { return 1 }
func (e *TelegramResubscribed) Workspace() int64           { return e.WorkspaceID }
func (e *TelegramResubscribed) EventID() string            { return e.DedupID }
func (e *TelegramResubscribed) ObservationTime() time.Time { return e.ObservedAt }
func (e *TelegramResubscribed) Project() events.Projection {
	props := map[string]any{events.DestinationProperty: e.Destination, "source": e.Source}
	events.SetNonZero(props, events.ViaProperty, e.Via)
	events.SetNonZero(props, "integrationId", e.IntegrationID)
	events.SetNonZero(props, "automationId", e.AutomationID)
	events.SetNonZero(props, events.TopicIDProperty, e.TopicID)
	return events.Projection{
		Subject: e.Email, Action: systemevent.TelegramResubscribed, Email: e.Email, ContactID: e.ContactID,
		OccurredAt: e.ObservedAt, AutomationID: e.AutomationID, Properties: props,
	}
}
