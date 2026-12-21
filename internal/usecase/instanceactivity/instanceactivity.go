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

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/instance/activityfacts"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// UseCase records the facts of the Instance activity.
type UseCase struct {
	bus      *events.Bus
	instance *instancestates.Activity
	users    *users.ActivityIdentity
	contacts *contacts.InternalContacts
	intake   *eventrecording.Module
}

// New builds the use case over the bus the Event is recorded in the transaction of, the Instance
// setting, the Internal Contacts and the Event intake.
func New(bus *events.Bus, instance *instancestates.Activity, intake *eventrecording.Module) *UseCase {
	return &UseCase{
		bus: bus, instance: instance, users: users.NewActivityIdentity(),
		contacts: contacts.NewInternalContacts(), intake: intake,
	}
}

// Record records the fact the event of env tells, in the Activity Workspace as it is selected now,
// and nothing when none is. A delivery repeated adds no Event.
func (u *UseCase) Record(ctx context.Context, env events.Envelope) error {
	ev, err := u.bus.Registry().Decode(env)
	if err != nil {
		return err
	}
	f := activityfacts.Of(ev, env.ID)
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
		if f.UserID != 0 {
			held, err := u.users.HoldIn(ctx, tx, f.UserID)
			if err != nil {
				return err
			}
			switch {
			case held != nil:
				if contactID, err = u.contacts.ResolveIn(ctx, s, f.UserID); err != nil {
					return err
				}
			case f.UserOnly:
				return nil
			}
		}
		return u.intake.RecordFor(ctx, s, contactID, eventrecording.Input{
			Action:        string(f.Kind),
			OccurredAt:    f.OccurredAt,
			Properties:    f.Properties,
			ClientEventID: f.Key,
		})
	})
}
