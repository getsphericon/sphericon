package orchestrationevents

import (
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// OnsiteFormSubmitted records a filling against the version the visitor saw.
type OnsiteFormSubmitted struct {
	WorkspaceID int64          `json:"workspaceId"`
	ContactID   int64          `json:"contactId,omitempty"`
	VisitorID   string         `json:"visitorId,omitempty"`
	Email       string         `json:"email,omitempty"`
	Properties  map[string]any `json:"properties"`
	OccurredAt  time.Time      `json:"occurredAt,omitzero"`
	DedupID     string         `json:"dedupId"`
}

func (*OnsiteFormSubmitted) EventName() string  { return systemevent.OnsiteFormSubmitted }
func (*OnsiteFormSubmitted) EventVersion() int  { return 1 }
func (e *OnsiteFormSubmitted) Workspace() int64 { return e.WorkspaceID }
func (e *OnsiteFormSubmitted) EventID() string  { return e.DedupID }

func (e *OnsiteFormSubmitted) Project() events.Projection {
	return events.Projection{Action: e.EventName(), Email: e.Email, Properties: e.Properties, ContactID: e.ContactID, VisitorID: e.VisitorID, OccurredAt: e.OccurredAt}
}

func (e *OnsiteFormSubmitted) WebhookShape() any {
	// The form event uses the existing public Event data shape, including nullable identity.
	return (&events.CollectedEvent{ContactID: e.ContactID, VisitorID: e.VisitorID, Email: e.Email, Properties: e.Properties}).WebhookShape()
}

func (*OnsiteFormSubmitted) WebhookSample(s events.Sample) events.DomainEvent {
	return &OnsiteFormSubmitted{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail,
		Properties: map[string]any{"formId": "510", "versionId": "521"},
	}
}

// OnsiteFormObserved records an interaction with the version the visitor saw.
type OnsiteFormObserved struct {
	Action      string         `json:"action"`
	WorkspaceID int64          `json:"workspaceId"`
	ContactID   int64          `json:"contactId,omitempty"`
	VisitorID   string         `json:"visitorId"`
	Properties  map[string]any `json:"properties"`
	OccurredAt  time.Time      `json:"occurredAt,omitzero"`
	DedupID     string         `json:"dedupId"`
}

func (e *OnsiteFormObserved) EventName() string       { return e.Action }
func (*OnsiteFormObserved) EventVersion() int         { return 1 }
func (e *OnsiteFormObserved) Workspace() int64        { return e.WorkspaceID }
func (e *OnsiteFormObserved) EventID() string         { return e.DedupID }
func (*OnsiteFormObserved) OnErasure() events.Erasure { return events.ErasureDeleted }

func (e *OnsiteFormObserved) Project() events.Projection {
	return events.Projection{Action: e.Action, Properties: e.Properties, ContactID: e.ContactID, VisitorID: e.VisitorID, OccurredAt: e.OccurredAt}
}

func (e *OnsiteFormObserved) WebhookShape() any {
	return (&events.CollectedEvent{ContactID: e.ContactID, VisitorID: e.VisitorID, Properties: e.Properties}).WebhookShape()
}

func (*OnsiteFormObserved) WebhookSample(s events.Sample) events.DomainEvent {
	return &OnsiteFormObserved{
		Action: s.Name, WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, VisitorID: "visitor-1",
		Properties: map[string]any{"formId": "510", "versionId": "521", "step": "capture", "device": "desktop"},
	}
}
