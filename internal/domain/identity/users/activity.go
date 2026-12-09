package users

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
)

// HoldActivityIdentityIn serializes recording activity with erasing its User's identity. Read
// existence in a fresh statement after taking the fence. A row lock here would reverse the
// order of User deletion, which locks the User before taking the fence.
func HoldActivityIdentityIn(ctx context.Context, tx *ent.Client, userID int64) (bool, error) {
	if err := LockActivityIdentityIn(ctx, tx, userID); err != nil {
		return false, err
	}
	return tx.User.Query().Where(user.ID(userID)).Exist(ctx)
}

// LockActivityIdentityIn fences changes to the projected identity until the transaction ends.
func LockActivityIdentityIn(ctx context.Context, tx *ent.Client, userID int64) error {
	return postgres.LockTx(ctx, tx, postgres.WorkspaceKey("instance-activity-user", userID))
}
