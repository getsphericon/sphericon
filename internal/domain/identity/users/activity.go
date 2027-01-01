package users

import (
	"context"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/user"
)

// ActivityIdentity orders writing a User's Contact (ADR 0231) against User deletion.
type ActivityIdentity struct{}

// NewActivityIdentity builds the User hold of Instance activity.
func NewActivityIdentity() *ActivityIdentity { return &ActivityIdentity{} }

// HoldIn locks the User's row until the transaction ends, as an update of it does, and returns the
// User, nil when they do not exist. So the Contact is written with the User as they stand until the
// write commits: a change of their name or address waits, and so does another write of their
// Contacts. User deletion locks the row for update, so it waits too, and then finds the Contact
// written and erases it; a write that comes after finds no User and writes nothing.
func (*ActivityIdentity) HoldIn(ctx context.Context, tx *ent.Client, userID int64) (*ent.User, error) {
	usr, err := tx.User.Query().Where(user.ID(userID)).
		ForUpdate(func(o *sql.LockOptions) { o.Strength = sql.LockNoKeyUpdate }).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return usr, err
}
