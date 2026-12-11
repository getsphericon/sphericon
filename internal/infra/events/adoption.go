package events

import (
	"fmt"
	"strconv"
	"time"
)

// The facts of a Workspace's own life that its owners publish as ordinary domain events: it was
// created, its Sending domain was verified, an Automation was created or published, a Broadcast was
// created or started sending. None is Projected (no Event row, no Rule, no Webhook): each is seen by
// the consumers that ask for it, the Instance activity among them (ADR 0231). Each is published in
// the transaction of the change it reports, so it exists iff the change commits. UserID is the User
// who acted, 0 for a fact the system caused.
const (
	NameWorkspaceCreated        = "workspace.created"
	NameSendingDomainVerified   = "sending_domain.verified"
	NameAutomationCreated       = "automation.created"
	NameAutomationPublished     = "automation.published"
	NameBroadcastCreated        = "broadcast.created"
	NameBroadcastSendingStarted = "broadcast.sending_started"
)

// UserOf is the id of the User an actor is, 0 for any other actor. A User actor whose id is no
// number is an error, never "the system".
func UserOf(actor Actor) (int64, error) {
	if actor.Kind != ActorUser {
		return 0, nil
	}
	id, err := strconv.ParseInt(actor.ID, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("events: the User actor's id %q is no number: %w", actor.ID, err)
	}
	return id, nil
}

// WorkspaceCreated is a Workspace and its first Owner Membership created by the User UserID.
type WorkspaceCreated struct {
	WorkspaceID int64     `json:"workspaceId"`
	UserID      int64     `json:"userId,omitempty"`
	OccurredAt  time.Time `json:"occurredAt"`
}

func (*WorkspaceCreated) EventName() string  { return NameWorkspaceCreated }
func (*WorkspaceCreated) EventVersion() int  { return 1 }
func (e *WorkspaceCreated) Workspace() int64 { return e.WorkspaceID }

// SendingDomainVerified is a Sending domain that moved to verified.
type SendingDomainVerified struct {
	WorkspaceID     int64     `json:"workspaceId"`
	SendingDomainID int64     `json:"sendingDomainId"`
	UserID          int64     `json:"userId,omitempty"`
	OccurredAt      time.Time `json:"occurredAt"`
}

func (*SendingDomainVerified) EventName() string  { return NameSendingDomainVerified }
func (*SendingDomainVerified) EventVersion() int  { return 1 }
func (e *SendingDomainVerified) Workspace() int64 { return e.WorkspaceID }

// AutomationCreated is an Automation created with its initial draft.
type AutomationCreated struct {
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
	WorkspaceID int64     `json:"workspaceId"`
	BroadcastID int64     `json:"broadcastId"`
	UserID      int64     `json:"userId,omitempty"`
	OccurredAt  time.Time `json:"occurredAt"`
}

func (*BroadcastSendingStarted) EventName() string  { return NameBroadcastSendingStarted }
func (*BroadcastSendingStarted) EventVersion() int  { return 1 }
func (e *BroadcastSendingStarted) Workspace() int64 { return e.WorkspaceID }
