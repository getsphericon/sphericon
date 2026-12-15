package orchestrationevents

import (
	"strconv"

	"github.com/getsphericon/sphericon/internal/infra/events"
)

type enrollmentChangeData struct {
	ContactID    string  `json:"contactId"`
	Email        *string `json:"email"`
	AutomationID string  `json:"automationId"`
}

// WebhookShape is the `data` of the enrollment webhook payload (events.WebhookShaped).
func (e *EnrollmentChange) WebhookShape() any {
	var email *string
	if e.Email != "" {
		email = &e.Email
	}
	return enrollmentChangeData{
		ContactID: strconv.FormatInt(e.ContactID, 10), Email: email, AutomationID: strconv.FormatInt(e.AutomationID, 10),
	}
}

// WebhookSample is a sample event of the type name, a test delivery's (events.WebhookSampled).
func (*EnrollmentChange) WebhookSample(s events.Sample) events.DomainEvent {
	return &EnrollmentChange{
		Action: s.Name, WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail,
		AutomationID: events.SampleAutomation,
	}
}
