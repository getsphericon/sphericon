package contacts

import (
	"context"
	"strconv"

	entsql "entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/infra/db"
)

var _ = db.Declare(
	db.Fault("contacts_activity_user_id_workspace_id", "activity projection creates at most one Contact per User and Workspace under the User's projection lock"),
)

// ActivityContacts manages the Contacts owned by the Instance activity projection.
type ActivityContacts struct{}

// NewActivityContacts builds the projection's Contact operations.
func NewActivityContacts() *ActivityContacts { return &ActivityContacts{} }

// ResolveIn finds or creates a Contact owned by the Instance activity projection.
// The caller holds the User's projection fence.
func (*ActivityContacts) ResolveIn(ctx context.Context, s *ent.Scoped, userID int64) (int64, error) {
	// Contact erasure takes the same lock before selecting the Events to anonymize.
	c, err := s.Contact().Query().Where(contact.ActivityUserID(userID)).
		ForShare(func(options *entsql.LockOptions) { options.Strength = entsql.LockNoKeyUpdate }).Only(ctx)
	if err == nil {
		return c.ID, nil
	}
	if !ent.IsNotFound(err) {
		return 0, err
	}
	c, err = s.Contact().Create().
		SetSubjectID(strconv.FormatInt(userID, 10)).
		SetActivityUserID(userID).
		SetSource(contact.SourceManual).
		Save(ctx)
	if err != nil {
		return 0, err
	}
	return c.ID, nil
}

// LockOwnedIn locks the projection-owned Contacts of deleted Users across all destinations.
func (*ActivityContacts) LockOwnedIn(ctx context.Context, tx *ent.Client, userIDs []int64) ([]*ent.Contact, error) {
	// Also fence foreign-key references so ordinary Events cannot acquire fresh snapshots while
	// User deletion erases the existing ones. The caller holds the Users' projection locks.
	return tx.Contact.Query().Where(contact.ActivityUserIDIn(userIDs...)).Order(contact.ByID()).ForUpdate().All(ctx)
}

// DeleteIn deletes the projection-owned Contact after erasing its associated data.
func (*ActivityContacts) DeleteIn(ctx context.Context, s *ent.Scoped, id int64) error {
	return s.Contact().DeleteOneID(id).Exec(ctx)
}
