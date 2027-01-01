// Package orchestrationevents holds the domain event types of the orchestration context (ADR 0263):
// the facts its Automations and Broadcasts publish, with their bus names, webhook shapes and
// samples. It depends on the bus for the machinery, never the other way round; Register adds the
// types to the registry the composition root builds.
package orchestrationevents

import (
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// The facts of an Automation's or a Broadcast's life that orchestration publishes as ordinary
// domain events: an Automation was created or published, a Broadcast was created or started
// sending. None is Projected (no Event row, no Rule, no Webhook): each is seen by the consumers
// that ask for it, the Instance activity among them (ADR 0231). Each is published in the
// transaction of the change it reports, so it exists iff the change commits. UserID is the User
// who acted, 0 for a fact the system caused.
const (
	NameAutomationCreated       = "automation.created"
	NameAutomationPublished     = "automation.published"
	NameBroadcastCreated        = "broadcast.created"
	NameBroadcastSendingStarted = "broadcast.sending_started"
)

// AutomationCreated is an Automation created with its initial draft.
type AutomationCreated struct {
	events.OfOrganization

	WorkspaceID  int64     `json:"workspaceId"`
	AutomationID int64     `json:"automationId"`
	UserID       int64     `json:"userId,omitempty"`
	OccurredAt   time.Time `json:"occurredAt"`
}

func (*AutomationCreated) EventName() string  { return NameAutomationCreated }
func (*AutomationCreated) EventVersion() int  { return 1 }
func (e *AutomationCreated) Workspace() int64 { return e.WorkspaceID }

// AutomationPublished is a Publish that made a draft live or reactivated the live version;
// WasActive is whether the Automation was active before it.
type AutomationPublished struct {
	events.OfOrganization

	WorkspaceID  int64     `json:"workspaceId"`
	AutomationID int64     `json:"automationId"`
	WasActive    bool      `json:"wasActive"`
	UserID       int64     `json:"userId,omitempty"`
	OccurredAt   time.Time `json:"occurredAt"`
}

func (*AutomationPublished) EventName() string  { return NameAutomationPublished }
func (*AutomationPublished) EventVersion() int  { return 1 }
func (e *AutomationPublished) Workspace() int64 { return e.WorkspaceID }

// BroadcastCreated is a Broadcast created.
type BroadcastCreated struct {
	events.OfOrganization

	WorkspaceID int64     `json:"workspaceId"`
	BroadcastID int64     `json:"broadcastId"`
	UserID      int64     `json:"userId,omitempty"`
	OccurredAt  time.Time `json:"occurredAt"`
}

func (*BroadcastCreated) EventName() string  { return NameBroadcastCreated }
func (*BroadcastCreated) EventVersion() int  { return 1 }
func (e *BroadcastCreated) Workspace() int64 { return e.WorkspaceID }

// BroadcastSendingStarted is a Broadcast that entered sending, by Send or by a scheduled job.
type BroadcastSendingStarted struct {
	events.OfOrganization

	WorkspaceID int64     `json:"workspaceId"`
	BroadcastID int64     `json:"broadcastId"`
	UserID      int64     `json:"userId,omitempty"`
	OccurredAt  time.Time `json:"occurredAt"`
}

func (*BroadcastSendingStarted) EventName() string  { return NameBroadcastSendingStarted }
func (*BroadcastSendingStarted) EventVersion() int  { return 1 }
func (e *BroadcastSendingStarted) Workspace() int64 { return e.WorkspaceID }

// EnrollmentChange records the beginning or terminal outcome of one Enrollment.
type EnrollmentChange struct {
	Action            string             `json:"action"`
	WorkspaceID       int64              `json:"workspaceId"`
	ContactID         int64              `json:"contactId"`
	Email             string             `json:"email,omitempty"`
	AutomationID      int64              `json:"automationId"`
	EnrollmentID      string             `json:"enrollmentId"`
	AutomationVersion int                `json:"automationVersion"`
	StepID            *automationstep.ID `json:"stepId,omitempty"`
	Reason            string             `json:"reason,omitempty"`
	DecidingAction    string             `json:"decidingAction,omitempty"`
	FailureKind       string             `json:"failureKind,omitempty"`
}

func (e *EnrollmentChange) EventName() string { return e.Action }
func (*EnrollmentChange) EventVersion() int   { return 1 }
func (e *EnrollmentChange) Workspace() int64  { return e.WorkspaceID }
func (e *EnrollmentChange) Project() events.Projection {
	properties := map[string]any{
		"automationId": e.AutomationID, "enrollmentId": e.EnrollmentID,
		"automationVersion": e.AutomationVersion,
	}
	if e.StepID != nil {
		properties["stepId"] = e.StepID.String()
	}
	events.SetNonZero(properties, "reason", e.Reason)
	events.SetNonZero(properties, "decidingAction", e.DecidingAction)
	events.SetNonZero(properties, "failureKind", e.FailureKind)
	return events.Projection{
		Subject: e.Email, Action: e.Action, Email: e.Email, ContactID: e.ContactID,
		AutomationID: e.AutomationID, Properties: properties,
	}
}
