package users

import (
	"context"

	entsql "entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/user"
)

// ActivityIdentity orders recording an Internal Contact (ADR 0231) against User deletion.
type ActivityIdentity struct{}

// NewActivityIdentity builds the User hold of Instance activity.
func NewActivityIdentity() *ActivityIdentity { return &ActivityIdentity{} }

// EraseInternalContactsIn erases the Internal Contacts (ADR 0231) of the Users, in every Workspace
// that holds one, in the purging transaction tx is bound to. The caller holds the Users'
// rows, and deletes the Users after it returns.
func (a *Module) EraseInternalContactsIn(ctx context.Context, tx *ent.Client, userIDs []int64) error {
	for _, id := range userIDs {
		if err := a.mods.Erasure.EraseIn(ctx, tx, id); err != nil {
			return err
		}
	}
	return nil
}

// HoldIn takes the User's row with a key share until the transaction ends and returns it, nil when
// the User does not exist. User deletion locks the row for update, so a recording that holds it
// keeps the deletion waiting, which then finds the Internal Contact it records and erases it; a
// recording that comes after finds no User and records nothing.
func (*ActivityIdentity) HoldIn(ctx context.Context, tx *ent.Client, userID int64) (*ent.User, error) {
	usr, err := tx.User.Query().Where(user.ID(userID)).
		ForShare(func(options *entsql.LockOptions) { options.Strength = entsql.LockKeyShare }).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return usr, err
}
