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
// The caller holds the User's projection fence. An ordinary Contact occupying the same alias
// leaves the fact unlinked.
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
	id, err := s.Contact().Create().
		SetSubjectID(strconv.FormatInt(userID, 10)).
		SetActivityUserID(userID).
		SetSource(contact.SourceManual).
		OnConflictColumns(contact.FieldSubjectID, contact.FieldWorkspaceID).
		DoNothing().ID(ctx)
	inserted, err := db.Inserted(err)
	if err != nil || !inserted {
		return 0, err
	}
	return id, nil
}

// DeleteIn deletes the Contacts created by the activity projection in every
// Workspace for these deleted Users. The caller holds their projection locks.
func (*ActivityContacts) DeleteIn(ctx context.Context, tx *ent.Client, userIDs []int64) error {
	_, err := tx.Contact.Delete().Where(contact.ActivityUserIDIn(userIDs...)).Exec(ctx)
	return err
}
