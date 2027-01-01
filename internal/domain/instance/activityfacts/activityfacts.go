// Package activityfacts is what the domain events tell the Instance activity (ADR 0225, ADR 0231):
// which events tell a fact of how the Instance's Users and Workspaces adopt the app, and what each
// tells. It is a pure mapping of an event to a fact: it reads nothing, so the consumer's filter
// can ask it, as a consumer's filter must read the event alone (ADR 0101), and the use case that
// records the fact (internal/usecase/instanceactivity) takes the same answer.
package activityfacts

import (
	"strconv"
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// SourceWorkspaceProperty names the Workspace a fact came from on its Event.
const SourceWorkspaceProperty = "sourceWorkspaceId"

// SourceOrganizationProperty names that Workspace's Organization beside it (ADR 0231).
const SourceOrganizationProperty = "sourceOrganizationId"

// Fact is what one event tells the Instance activity: the Event it records, the User who did it
// (0 for none) and the key that makes a repeated delivery no new Event. UserOnly says the fact is
// about the User alone, so it is dropped when the User is gone. NoContact says the fact is of no
// Contact, whoever did it: a Sign-up not completed has none (ADR 0231).
type Fact struct {
	Kind       systemevent.ActivityKind
	OccurredAt time.Time
	UserID     int64
	UserOnly   bool
	NoContact  bool
	Key        string
	Properties map[string]any
}

// Tells reports whether ev tells a fact of the Instance activity, reading the event alone, as a
// consumer's filter must.
func Tells(ev events.DomainEvent) bool {
	return Of(ev, "") != nil
}

// Of is the one place that says which events tell a fact of the Instance activity and what
// each tells: nil for an event that tells none. envID is the id of the event's envelope, which
// names an occurrence. A new fact is added here, and Tells and the use case that records it follow.
func Of(ev events.DomainEvent, envID string) *Fact {
	id := func(n int64) string { return strconv.FormatInt(n, 10) }
	// per occurrence: each delivery of one event is one occurrence, each event another.
	occurrence := func(kind systemevent.ActivityKind) string { return string(kind) + ":" + envID }
	switch e := ev.(type) {
	case *identityevents.UserSignUpStarted:
		kind := systemevent.InstanceActivitySignupStarted
		return &Fact{Kind: kind, OccurredAt: e.OccurredAt, UserID: e.UserID, UserOnly: true, NoContact: true, Key: string(kind) + ":" + id(e.UserID)}
	case *identityevents.UserEmailConfirmed:
		kind := systemevent.InstanceActivityEmailConfirmed
		return &Fact{Kind: kind, OccurredAt: e.OccurredAt, UserID: e.UserID, UserOnly: true, Key: string(kind) + ":" + id(e.UserID)}
	case *identityevents.WorkspaceCreated:
		kind := systemevent.InstanceActivityWorkspaceCreated
		return workspaceFact(kind, e.OccurredAt, e.UserID, origin{e.WorkspaceID, e.OrganizationID}, string(kind)+":"+id(e.WorkspaceID), map[string]any{})
	case *sendingevents.SendingDomainVerified:
		kind := systemevent.InstanceActivitySendingDomainVerified
		return workspaceFact(kind, e.OccurredAt, e.UserID, origin{e.WorkspaceID, e.OrganizationID}, occurrence(kind), map[string]any{"sendingDomainId": id(e.SendingDomainID)})
	case *orchestrationevents.AutomationCreated:
		kind := systemevent.InstanceActivityAutomationCreated
		return workspaceFact(kind, e.OccurredAt, e.UserID, origin{e.WorkspaceID, e.OrganizationID}, occurrence(kind), map[string]any{"automationId": id(e.AutomationID)})
	case *orchestrationevents.AutomationPublished:
		kind := systemevent.InstanceActivityAutomationPublished
		return workspaceFact(kind, e.OccurredAt, e.UserID, origin{e.WorkspaceID, e.OrganizationID}, occurrence(kind),
			map[string]any{"automationId": id(e.AutomationID), "wasActive": e.WasActive})
	case *orchestrationevents.BroadcastCreated:
		kind := systemevent.InstanceActivityBroadcastCreated
		return workspaceFact(kind, e.OccurredAt, e.UserID, origin{e.WorkspaceID, e.OrganizationID}, occurrence(kind), map[string]any{"broadcastId": id(e.BroadcastID)})
	case *orchestrationevents.BroadcastSendingStarted:
		kind := systemevent.InstanceActivityBroadcastSendingStarted
		return workspaceFact(kind, e.OccurredAt, e.UserID, origin{e.WorkspaceID, e.OrganizationID}, occurrence(kind), map[string]any{"broadcastId": id(e.BroadcastID)})
	}
	return nil
}

// ContactChangeOf is the User whose Contacts ev changes (ADR 0231), 0 for an event that changes
// none, reading the event alone, as a consumer's filter must. It tells no fact and records no Event.
func ContactChangeOf(ev events.DomainEvent) int64 {
	switch e := ev.(type) {
	case *identityevents.UserNameChanged:
		return e.UserID
	case *identityevents.UserAddressProven:
		return e.UserID
	case *identityevents.EmailChanged:
		return e.UserID
	case *identityevents.OptionalConsentChanged:
		return e.UserID
	}
	return 0
}

// origin is the Workspace a fact came from and that Workspace's Organization, 0 for none.
type origin struct{ workspaceID, organizationID int64 }

// workspaceFact is a fact that came from a Workspace, which its Event names with its Organization
// beside properties.
func workspaceFact(kind systemevent.ActivityKind, occurredAt time.Time, userID int64, from origin, key string, properties map[string]any) *Fact {
	properties[SourceWorkspaceProperty] = strconv.FormatInt(from.workspaceID, 10)
	if from.organizationID != 0 {
		properties[SourceOrganizationProperty] = strconv.FormatInt(from.organizationID, 10)
	}
	return &Fact{Kind: kind, OccurredAt: occurredAt, UserID: userID, Key: key, Properties: properties}
}
