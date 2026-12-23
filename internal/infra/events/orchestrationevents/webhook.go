package orchestrationevents

import (
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// WebhookShape is the `data` of the enrollment webhook payload (events.WebhookShaped).
func (e *EnrollmentChange) WebhookShape() any {
	contactID, automationID := events.PublicID(e.ContactID), events.PublicID(e.AutomationID)
	email := events.TextOrNull(e.Email)
	version := narrow.Int32(e.AutomationVersion)
	switch e.Action {
	case systemevent.AutomationCompleted:
		return enrollmentCompletedWebhookData{
			ContactID: contactID, Email: email, AutomationID: automationID,
			EnrollmentID: e.EnrollmentID, AutomationVersion: version, StepID: e.StepID,
		}
	case systemevent.AutomationGoalReached:
		return enrollmentGoalWebhookData{
			ContactID: contactID, Email: email, AutomationID: automationID,
			EnrollmentID: e.EnrollmentID, AutomationVersion: version, StepID: e.StepID,
			DecidingAction: events.TextOrNull(e.DecidingAction),
		}
	case systemevent.AutomationExited:
		return enrollmentExitWebhookData{
			ContactID: contactID, Email: email, AutomationID: automationID,
			EnrollmentID: e.EnrollmentID, AutomationVersion: version, StepID: e.StepID,
			Reason: e.Reason, DecidingAction: events.TextOrNull(e.DecidingAction),
		}
	case systemevent.AutomationFailed:
		return enrollmentFailedWebhookData{
			ContactID: contactID, Email: email, AutomationID: automationID,
			EnrollmentID: e.EnrollmentID, AutomationVersion: version, StepID: e.StepID,
			FailureKind: e.FailureKind,
		}
	default:
		return enrollmentWebhookData{
			ContactID: contactID, Email: email, AutomationID: automationID,
			EnrollmentID: e.EnrollmentID, AutomationVersion: version,
		}
	}
}

// WebhookSample is a sample event of the type name, a test delivery's (events.WebhookSampled).
func (*EnrollmentChange) WebhookSample(s events.Sample) events.DomainEvent {
	sample := &EnrollmentChange{
		Action: s.Name, WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail,
		AutomationID: events.SampleAutomationID, EnrollmentID: "43", AutomationVersion: 2,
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
