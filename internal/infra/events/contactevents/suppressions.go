package contactevents

import (
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// NameEmailSuppressionRecorded announces an email Suppression added by a provider notice.
const NameEmailSuppressionRecorded = "email.suppression_recorded"

// EmailSuppressionRecorded describes the new entry. Repeated notices announce nothing.
type EmailSuppressionRecorded struct {
	WorkspaceID int64     `json:"workspaceId"`
	Email       string    `json:"email"`
	Reason      string    `json:"reason"`
	ObservedAt  time.Time `json:"observedAt"`
}

func (*EmailSuppressionRecorded) EventName() string            { return NameEmailSuppressionRecorded }
func (*EmailSuppressionRecorded) EventVersion() int            { return 1 }
func (e *EmailSuppressionRecorded) Workspace() int64           { return e.WorkspaceID }
func (e *EmailSuppressionRecorded) ObservationTime() time.Time { return e.ObservedAt }
func (*EmailSuppressionRecorded) NamesContact()                {}

// Suppression changes are explicit subscriptions and carry no Destination or Contact.
const (
	NameSuppressionAdded  = systemevent.SuppressionAdded
	NameSuppressionLifted = systemevent.SuppressionLifted
)

type SuppressionChange struct {
	WorkspaceID   int64            `json:"workspaceId"`
	SuppressionID int64            `json:"suppressionId"`
	Channel       channels.Channel `json:"channel"`
	Reason        string           `json:"reason"`
	Origin        string           `json:"origin"`
	OccurredAt    time.Time        `json:"occurredAt"`
	Lifted        bool             `json:"lifted"`
}

func (*SuppressionChange) EventNames() []string {
	return []string{NameSuppressionAdded, NameSuppressionLifted}
}

func (e *SuppressionChange) EventName() string {
	if e.Lifted {
		return NameSuppressionLifted
	}
	return NameSuppressionAdded
}

func (*SuppressionChange) EventVersion() int            { return 1 }
func (e *SuppressionChange) Workspace() int64           { return e.WorkspaceID }
func (e *SuppressionChange) ObservationTime() time.Time { return e.OccurredAt }
func (*SuppressionChange) WebhookOptIn()                {}

type suppressionData struct {
	SuppressionID string           `json:"suppressionId"`
	Channel       channels.Channel `json:"channel"`
	Reason        string           `json:"reason"`
	Origin        string           `json:"origin"`
}

func (e *SuppressionChange) WebhookShape() any {
	return suppressionData{
		SuppressionID: events.PublicID(e.SuppressionID),
		Channel:       e.Channel, Reason: e.Reason, Origin: e.Origin,
	}
}

func (*SuppressionChange) WebhookSample(s events.Sample) events.DomainEvent {
	return &SuppressionChange{
		WorkspaceID: s.WorkspaceID, SuppressionID: 2001, Channel: channels.Email,
		Reason: "manual", Origin: "manual", OccurredAt: s.At, Lifted: s.Name == NameSuppressionLifted,
	}
}
