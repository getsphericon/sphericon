package orchestrationevents

import (
	"strconv"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

type enrollmentChangeData struct {
	ContactID         string             `json:"contactId"`
	Email             *string            `json:"email"`
	AutomationID      string             `json:"automationId"`
	EnrollmentID      string             `json:"enrollmentId"`
	AutomationVersion int                `json:"automationVersion"`
	StepID            *automationstep.ID `json:"stepId,omitempty"`
	Reason            string             `json:"reason,omitempty"`
	DecidingAction    string             `json:"decidingAction,omitempty"`
	FailureKind       string             `json:"failureKind,omitempty"`
}

// WebhookShape is the `data` of the enrollment webhook payload (events.WebhookShaped).
func (e *EnrollmentChange) WebhookShape() any {
	var email *string
	if e.Email != "" {
		email = &e.Email
	}
	return enrollmentChangeData{
		ContactID: strconv.FormatInt(e.ContactID, 10), Email: email, AutomationID: strconv.FormatInt(e.AutomationID, 10),
		EnrollmentID: e.EnrollmentID, AutomationVersion: e.AutomationVersion, StepID: e.StepID,
		Reason: e.Reason, DecidingAction: e.DecidingAction, FailureKind: e.FailureKind,
	}
}

// WebhookSample is a sample event of the type name, a test delivery's (events.WebhookSampled).
func (*EnrollmentChange) WebhookSample(s events.Sample) events.DomainEvent {
	sample := &EnrollmentChange{
		Action: s.Name, WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail,
		AutomationID: sampleAutomation, EnrollmentID: "43", AutomationVersion: 2,
	}
	switch s.Name {
	case systemevent.AutomationExited:
		sample.Reason = "configured"
		sample.DecidingAction = "order.cancelled"
	case systemevent.AutomationGoalReached:
		sample.DecidingAction = "order.paid"
	case systemevent.AutomationFailed:
		sample.FailureKind = "http_status"
	}
	return sample
}
