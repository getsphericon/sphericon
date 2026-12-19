package contacts

import (
	"context"

	entsql "entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
)

var _ = db.Declare(
	db.Fault("contacts_user_id_workspace_id", "the Instance creates at most one Internal Contact per User and Workspace, after holding the User's row"),
)

// InternalContacts manages the Internal Contacts of a Workspace (ADR 0231): the Contacts through
// which the Instance records what one of its own Users did, each referring to its User by a
// foreign key, with no subject_id and Contact source instance.
type InternalContacts struct{}

// NewInternalContacts builds the Internal Contact operations.
func NewInternalContacts() *InternalContacts { return &InternalContacts{} }

// ResolveIn finds or creates the Internal Contact of the User in the scope's Workspace. The
// caller holds the User's row, so the foreign key finds the User.
func (*InternalContacts) ResolveIn(ctx context.Context, s *ent.Scoped, userID int64) (int64, error) {
	// Erasure locks the Contact before selecting its Events, so this lock keeps it from erasing the
	// Contact between the find and the Event that refers to it.
	c, err := s.Contact().Query().Where(contact.UserID(userID)).
		ForShare(func(options *entsql.LockOptions) { options.Strength = entsql.LockNoKeyUpdate }).Only(ctx)
	if err == nil {
		return c.ID, nil
	}
	if !ent.IsNotFound(err) {
		return 0, err
	}
	c, err = s.Contact().Create().
		SetUserID(userID).
		SetSource(contactsource.Instance).
		Save(ctx)
	if err != nil {
		return 0, err
	}
	intakemetrics.ContactWriteIn(ctx, s, intakemetrics.OpCreated, intakemetrics.OriginInstance)
	return c.ID, nil
}

// OfUserIn lists the Internal Contacts of the User in every Workspace that holds one, in the
// order of their ids, for the User's deletion to erase them first.
func (*InternalContacts) OfUserIn(ctx context.Context, unscoped *ent.Unscoped, userID int64) ([]*ent.Contact, error) {
	return unscoped.Contact.Query().Where(contact.UserID(userID)).Order(contact.ByID()).All(ctx)
}
