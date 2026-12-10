package users

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
)

// ActivityIdentity orders activity recording against User deletion.
type ActivityIdentity struct{}

// NewActivityIdentity builds the activity projection's User lock.
func NewActivityIdentity() *ActivityIdentity { return &ActivityIdentity{} }

// HoldIn serializes recording activity with erasing its User's identity. Read
// existence in a fresh statement after taking the fence. A row lock here would reverse the
// order of User deletion, which locks the User before taking the fence.
func (a *ActivityIdentity) HoldIn(ctx context.Context, tx *ent.Client, userID int64) (bool, error) {
	if err := a.LockIn(ctx, tx, userID); err != nil {
		return false, err
	}
	return tx.User.Query().Where(user.ID(userID)).Exist(ctx)
}

// LockIn fences changes to the projected identity until the transaction ends.
func (*ActivityIdentity) LockIn(ctx context.Context, tx *ent.Client, userID int64) error {
	return postgres.LockTx(ctx, tx, postgres.WorkspaceKey("instance-activity-user", userID))
}
