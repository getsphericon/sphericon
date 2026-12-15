package orchestrationevents

import (
	"strconv"
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
)

// The placeholder values of the sample of an event of this package.
const (
	sampleContactID  = 1001
	sampleEmail      = "person@example.com"
	sampleAutomation = 3001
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
func (*EnrollmentChange) WebhookSample(workspaceID int64, name string, _ time.Time) events.DomainEvent {
	return &EnrollmentChange{
		Action: name, WorkspaceID: workspaceID, ContactID: sampleContactID, Email: sampleEmail, AutomationID: sampleAutomation,
	}
}
