package orchestrationevents

import (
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
	DedupID     string         `json:"dedupId"`
}

func (*OnsiteFormSubmitted) EventName() string  { return systemevent.OnsiteFormSubmitted }
func (*OnsiteFormSubmitted) EventVersion() int  { return 1 }
func (e *OnsiteFormSubmitted) Workspace() int64 { return e.WorkspaceID }
func (e *OnsiteFormSubmitted) EventID() string  { return e.DedupID }

func (e *OnsiteFormSubmitted) Project() events.Projection {
	return events.Projection{Action: e.EventName(), Email: e.Email, Properties: e.Properties, ContactID: e.ContactID, VisitorID: e.VisitorID}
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
