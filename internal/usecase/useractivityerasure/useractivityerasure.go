// Package useractivityerasure removes the projection-owned Contacts and Event identity of deleted
// Users, including former Instance activity destinations (ADR 0225).
package useractivityerasure

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/eventsunchecked"
)

// UseCase erases activity in the transaction that deleted the User.
type UseCase struct {
	identity   *users.ActivityIdentity
	projection *contacts.ActivityContacts
	events     *eventsunchecked.Module
}

// New builds the owners' parts of the projection cleanup.
func New() *UseCase {
	return &UseCase{
		identity: users.NewActivityIdentity(), projection: contacts.NewActivityContacts(),
		events: eventsunchecked.New(),
	}
}

// Erase removes the Users' projected identities, their Contacts, and the Event history and queued
// deliveries attached to those Contacts. It leaves unrelated Contacts and ordinary aliases in place.
func (u *UseCase) Erase(ctx context.Context, tx *ent.Client, userIDs []int64) error {
	for _, id := range userIDs {
		if err := u.identity.LockIn(ctx, tx, id); err != nil {
			return err
		}
	}
	locked, err := u.projection.LockOwnedIn(ctx, tx, userIDs)
	if err != nil {
		return err
	}
	for _, c := range locked {
		scope := events.Unaudited(tx.Scoped(c.WorkspaceID))
		// The projected subject is independent of the ordinary aliases in this Workspace.
		// Match the Contact's own Events, even if a customer alias contains the same User ID.
		if err := events.PurgeActivityContactJobsIn(ctx, scope, c.ID); err != nil {
			return err
		}
		if err := u.events.EraseSubject(ctx, scope, eventsunchecked.Subject{ContactID: c.ID}); err != nil {
			return err
		}
		if err := u.projection.DeleteIn(ctx, scope, c.ID); err != nil {
			return err
		}
	}
	return events.EraseActivityIdentityIn(ctx, tx, userIDs)
}
