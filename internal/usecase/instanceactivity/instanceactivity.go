// Package instanceactivity records Instance activity (ADR 0225, ADR 0231): how the Instance's Users
// and Workspaces adopt the app, as Events in the Workspace Staff selected. It is one ordinary
// consumer of the domain events (ADR 0101), as the Notices are, and it composes modules of three
// contexts none of which owns it: the Instance setting, the User and their Contact, and the
// Event intake a customer's Events take.
//
// A change of a User's name, address or answer to an optional consent is no fact: it is written to
// the Contacts the User has already, in every Workspace that holds one, selected or not, and creates
// none (Follow).
//
// When it handles a fact it reads the selection, writes the User's ordinary Contact with the User
// as they stand, and records the Event through the intake Collect uses. The selection and the User
// are read then, not when the fact occurred, so a change of the selection takes effect for the facts
// handled after it, and the order in which facts arrive does not matter.
//
// The Contact also takes the User's consent to the operator's mailings (consent.go).
package instanceactivity

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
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
	contacts *contacts.Module
	intake   *eventrecording.Module
	consent  ConsentOwners
}

// New builds the use case over the bus the Event is recorded in the transaction of, the Instance
// setting, the Contacts, the Event intake and the owners of a Contact's consent.
func New(bus *events.Bus, instance *instancestates.Activity, people *contacts.Module, intake *eventrecording.Module, consent ConsentOwners) *UseCase {
	return &UseCase{
		bus: bus, instance: instance, users: users.NewActivityIdentity(),
		contacts: people, intake: intake, consent: consent,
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
	return u.bus.WithinTx(ctx, func(tx *ent.Client) error {
		// The selection is held to the end of the transaction, so a change of it waits for the Event.
		destination, err := u.instance.HoldActivityDestinationIn(ctx, tx)
		if err != nil || destination == nil {
			return err
		}
		s := events.Unaudited(scoped.New(tx, *destination))
		var contactID int64
		if f.UserID != 0 {
			held, err := u.users.HoldIn(ctx, tx, f.UserID)
			if err != nil {
				return err
			}
			switch {
			case held == nil && f.UserOnly:
				return nil
			case held != nil && !f.NoContact:
				c, err := u.written(ctx, tx, s, held, func(as contacts.UserContact) (contacts.Result, error) {
					return u.contacts.UpsertUserIn(ctx, s, as)
				})
				if err != nil {
					return err
				}
				contactID = c.ID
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

// Follow writes the change of a User that the event of env tells to every Contact that refers to
// them, with the User as they stand and their consent to the operator's mailings. A User with no Contact,
// or deleted since, changes nothing.
func (u *UseCase) Follow(ctx context.Context, env events.Envelope) error {
	ev, err := u.bus.Registry().Decode(env)
	if err != nil {
		return err
	}
	userID := activityfacts.ContactChangeOf(ev)
	if userID == 0 {
		return fmt.Errorf("instance activity: %q changes no contact", env.Name)
	}
	return u.bus.WithinTx(ctx, func(tx *ent.Client) error {
		held, err := u.users.HoldIn(ctx, tx, userID)
		if err != nil || held == nil {
			return err
		}
		unscoped, err := u.bus.UnscopedIn(tx)
		if err != nil {
			return err
		}
		theirs, err := u.contacts.OfUserIn(ctx, unscoped, held.ID)
		if err != nil {
			return err
		}
		for _, c := range theirs {
			s := events.Unaudited(scoped.New(tx, c.WorkspaceID))
			// A Contact erased or merged since it was listed fails the delivery, and the retry lists anew.
			if _, err := u.written(ctx, tx, s, held, func(as contacts.UserContact) (contacts.Result, error) {
				return u.contacts.UpdateUserIn(ctx, s, c.ID, as)
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

// written is the Contact of the User after write, with the User's consent recorded on it. In Record that is
// before the Event of the same fact, so an Automation that starts on it sees the consent.
func (u *UseCase) written(ctx context.Context, tx *ent.Client, s *scoped.Scoped, held *ent.User, write func(contacts.UserContact) (contacts.Result, error)) (*ent.Contact, error) {
	result, err := write(asContact(held))
	if err != nil {
		return nil, err
	}
	// An address left out as another Contact's is in the Result's warnings, which no surface of the Workspace shows.
	return result.Contact, u.recordConsentIn(ctx, tx, s, writtenContact{User: held, Contact: result.Contact})
}

// asContact is the User as their Contact is written.
func asContact(held *ent.User) contacts.UserContact {
	user := contacts.UserContact{UserID: held.ID, Name: held.Name}
	// Only a proven address is given: anyone can sign up with another person's (ADR 0158).
	if held.EmailProvenAt != nil {
		user.ProvenEmail = new(held.Email.String())
	}
	return user
}
