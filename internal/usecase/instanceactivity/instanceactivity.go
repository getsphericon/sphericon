// Package instanceactivity records Instance activity (ADR 0225, ADR 0231): how the Instance's Users
// and Workspaces adopt the app, as Events in the Workspace Staff selected. It is one ordinary
// consumer of the domain events (ADR 0101), as the Notices are, and it composes modules of three
// contexts none of which owns it: the Instance setting, the User and the Internal Contact, and the
// Event intake a customer's Events take.
//
// When it handles a fact it reads the selection, finds or creates the User's Internal Contact by
// its User reference, and records the Event through the intake Collect uses. The selection is read
// then, not when the fact occurred, so a change of it takes effect for the facts handled after it.
package instanceactivity

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
)

// UseCase records the facts of the Instance activity.
type UseCase struct {
	bus      *events.Bus
	instance *instancestates.Module
	users    *users.ActivityIdentity
	contacts *contacts.InternalContacts
	intake   *eventrecording.Module
}

// New builds the use case over the bus the Event is recorded in the transaction of, the Instance
// setting, the Internal Contacts and the Event intake.
func New(bus *events.Bus, instance *instancestates.Module, intake *eventrecording.Module) *UseCase {
	return &UseCase{
		bus: bus, instance: instance, users: users.NewActivityIdentity(),
		contacts: contacts.NewInternalContacts(), intake: intake,
	}
}

// sourceWorkspaceProperty names the Workspace a fact came from on its Event.
const sourceWorkspaceProperty = "sourceWorkspaceId"

// fact is what one event tells the Instance activity: the Event it records, the User who did it
// (0 for none) and the key that makes a repeated delivery no new Event. userOnly says the fact is
// about the User alone, so it is dropped when the User is gone.
type fact struct {
	kind       systemevent.ActivityKind
	occurredAt time.Time
	userID     int64
	userOnly   bool
	key        string
	properties map[string]any
}

// Record records the fact the event of env tells, in the Activity Workspace as it is selected now,
// and nothing when none is. A delivery repeated adds no Event.
func (u *UseCase) Record(ctx context.Context, env events.Envelope) error {
	ev, err := events.Decode(env)
	if err != nil {
		return err
	}
	f := factOf(ev, env.ID)
	if f == nil {
		return fmt.Errorf("instance activity: %q is no fact of it", env.Name)
	}
	return u.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		// The selection is held to the end of the transaction, so a change of it waits for the Event.
		destination, err := u.instance.HoldActivityDestinationIn(ctx, tx)
		if err != nil || destination == nil {
			return err
		}
		s := events.Unaudited(tx.Scoped(*destination))
		var contactID int64
		if f.userID != 0 {
			held, err := u.users.HoldIn(ctx, tx, f.userID)
			if err != nil {
				return err
			}
			switch {
			case held != nil:
				if contactID, err = u.contacts.ResolveIn(ctx, s, f.userID); err != nil {
					return err
				}
			case f.userOnly:
				return nil
			}
		}
		return u.intake.RecordFor(ctx, s, contactID, eventrecording.Input{
			Action:        string(f.kind),
			OccurredAt:    f.occurredAt,
			Properties:    f.properties,
			ClientEventID: f.key,
		})
	})
}

// Tells reports whether ev tells a fact of the Instance activity, reading the event alone, as a
// consumer's filter must.
func Tells(ev events.DomainEvent) bool {
	return factOf(ev, "") != nil
}

// factOf is the one place that says which events tell a fact of the Instance activity and what
// each tells: nil for an event that tells none. envID is the id of the event's envelope, which
// names an occurrence. A new fact is added here, and both Tells and Record follow.
func factOf(ev events.DomainEvent, envID string) *fact {
	id := func(n int64) string { return strconv.FormatInt(n, 10) }
	// per occurrence: each delivery of one event is one occurrence, each event another.
	occurrence := func(kind systemevent.ActivityKind) string { return string(kind) + ":" + envID }
	switch e := ev.(type) {
	case *events.UserSignUpStarted:
		kind := systemevent.InstanceActivitySignupStarted
		return &fact{kind: kind, occurredAt: e.OccurredAt, userID: e.UserID, userOnly: true, key: string(kind) + ":" + id(e.UserID)}
	case *events.UserEmailConfirmed:
		kind := systemevent.InstanceActivityEmailConfirmed
		return &fact{kind: kind, occurredAt: e.OccurredAt, userID: e.UserID, userOnly: true, key: string(kind) + ":" + id(e.UserID)}
	case *events.WorkspaceCreated:
		kind := systemevent.InstanceActivityWorkspaceCreated
		return &fact{kind: kind, occurredAt: e.OccurredAt, userID: e.UserID, key: string(kind) + ":" + id(e.WorkspaceID),
			properties: map[string]any{sourceWorkspaceProperty: id(e.WorkspaceID)}}
	case *events.SendingDomainVerified:
		kind := systemevent.InstanceActivitySendingDomainVerified
		return &fact{kind: kind, occurredAt: e.OccurredAt, userID: e.UserID, key: occurrence(kind),
			properties: map[string]any{sourceWorkspaceProperty: id(e.WorkspaceID), "sendingDomainId": id(e.SendingDomainID)}}
	case *events.AutomationCreated:
		kind := systemevent.InstanceActivityAutomationCreated
		return &fact{kind: kind, occurredAt: e.OccurredAt, userID: e.UserID, key: occurrence(kind),
			properties: map[string]any{sourceWorkspaceProperty: id(e.WorkspaceID), "automationId": id(e.AutomationID)}}
	case *events.AutomationPublished:
		kind := systemevent.InstanceActivityAutomationPublished
		return &fact{kind: kind, occurredAt: e.OccurredAt, userID: e.UserID, key: occurrence(kind),
			properties: map[string]any{sourceWorkspaceProperty: id(e.WorkspaceID), "automationId": id(e.AutomationID), "wasActive": e.WasActive}}
	case *events.BroadcastCreated:
		kind := systemevent.InstanceActivityBroadcastCreated
		return &fact{kind: kind, occurredAt: e.OccurredAt, userID: e.UserID, key: occurrence(kind),
			properties: map[string]any{sourceWorkspaceProperty: id(e.WorkspaceID), "broadcastId": id(e.BroadcastID)}}
	case *events.BroadcastSendingStarted:
		kind := systemevent.InstanceActivityBroadcastSendingStarted
		return &fact{kind: kind, occurredAt: e.OccurredAt, userID: e.UserID, key: occurrence(kind),
			properties: map[string]any{sourceWorkspaceProperty: id(e.WorkspaceID), "broadcastId": id(e.BroadcastID)}}
	}
	return nil
}
