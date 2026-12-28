package sendingevents

import (
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// The changes of a Connection's sending that its Workspace's Owners are told of (ADR 0327). None is
// Projected. Each is published in the transaction of the change it reports, so it exists iff the
// change commits, and once for each change: a reason found again publishes nothing.
const (
	// NameConnectionSendingStopped: a reason came to hold the sends through a Connection, or the
	// sends of one of its Integrations.
	NameConnectionSendingStopped = "connection.sending_stopped"
	// NameConnectionProbationStarted: the provider put the account on probation; it still sends.
	NameConnectionProbationStarted = "connection.probation_started"
	// NameConnectionSendingResumed: the last reason that held a Connection ended without its Owners.
	NameConnectionSendingResumed = "connection.sending_resumed"
	// NameConnectionProviderSilent: the provider has not answered a Connection's account for an hour
	// while something waits for it.
	NameConnectionProviderSilent = "connection.provider_silent"
	// NameConnectionProviderAnswered: the provider answered again, after its Owners were told that it
	// did not.
	NameConnectionProviderAnswered = "connection.provider_answered"
)

// Connection names the Connection a change is of, as it was when it changed.
type Connection struct {
	WorkspaceID    int64        `json:"workspaceId"`
	ConnectionID   int64        `json:"connectionId"`
	ConnectionName string       `json:"connectionName"`
	ProviderID     providers.ID `json:"providerId"`
	// AuthorizationLocked says the Workspace cannot save credentials of this Managed Connection: its
	// operator does.
	AuthorizationLocked bool `json:"authorizationLocked,omitempty"`
}

func (c *Connection) Workspace() int64 { return c.WorkspaceID }

// ConnectionSendingStopped is Reason newly holding what goes through the Connection, or, with
// IntegrationID set, through that Integration alone (ADR 0403).
type ConnectionSendingStopped struct {
	Connection

	Reason          holdreason.Reason `json:"reason"`
	IntegrationID   int64             `json:"integrationId,omitempty"`
	IntegrationName string            `json:"integrationName,omitempty"`
	// Since is when this stop began, zero for a stop that is not dated (the Provider's own).
	Since time.Time `json:"since,omitzero"`
}

func (*ConnectionSendingStopped) EventName() string { return NameConnectionSendingStopped }
func (*ConnectionSendingStopped) EventVersion() int { return 1 }

// ConnectionProbationStarted is the provider putting the Connection's account on probation.
type ConnectionProbationStarted struct {
	Connection
}

func (*ConnectionProbationStarted) EventName() string { return NameConnectionProbationStarted }
func (*ConnectionProbationStarted) EventVersion() int { return 1 }

// ConnectionSendingResumed is the Connection held by nothing any more; Probation says its provider
// has the account on probation.
type ConnectionSendingResumed struct {
	Connection

	Probation bool `json:"probation,omitempty"`
}

func (*ConnectionSendingResumed) EventName() string { return NameConnectionSendingResumed }
func (*ConnectionSendingResumed) EventVersion() int { return 1 }

// ConnectionProviderSilent is the provider not answering the Connection's account since Since, for
// an hour, while something waits for it.
type ConnectionProviderSilent struct {
	Connection

	Since time.Time `json:"since"`
}

func (*ConnectionProviderSilent) EventName() string { return NameConnectionProviderSilent }
func (*ConnectionProviderSilent) EventVersion() int { return 1 }

// ConnectionProviderAnswered is the provider answering again the account its Owners were told it
// did not.
type ConnectionProviderAnswered struct {
	Connection
}

func (*ConnectionProviderAnswered) EventName() string { return NameConnectionProviderAnswered }
func (*ConnectionProviderAnswered) EventVersion() int { return 1 }
