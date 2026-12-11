package users

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// PruneUnverified deletes Users that have no Verified email and no Membership and were
// created more than retention ago, at most batch rows per DELETE, and returns how many went.
// A zero retention deletes nothing. Invitations reference an email, not a User, so a pending
// one to a pruned address is untouched (ADR 0030).
func (a *Module) PruneUnverified(ctx context.Context, retention time.Duration, batch int) (int64, error) {
	if retention <= 0 {
		return 0, nil
	}
	cutoff := a.now().Add(-retention)
	stale := func(extra predicate.User) []predicate.User {
		return []predicate.User{user.EmailVerifiedAtIsNil(), user.Not(user.HasMemberships()), extra}
	}
	total, err := drain.Batches(batch, func() (int, error) {
		var n int
		err := a.bus.WithinPurgeTx(ctx, func(tx *ent.Client) error {
			// Recheck the stale predicates under the User lock, so verification and
			// pruning agree on which Users are deleted and receive tombstones.
			ids, err := tx.User.Query().
				Where(stale(user.CreatedAtLT(cutoff))...).
				Order(user.ByID()).
				Limit(batch).
				ForUpdate().
				IDs(ctx)
			if err != nil || len(ids) == 0 {
				return err
			}
			// The Instance's Internal Contacts of these Users are erased first (ADR 0231).
			if err := a.EraseInternalContactsIn(ctx, tx, ids); err != nil {
				return err
			}
			n, err = tx.User.Delete().Where(user.IDIn(ids...)).Exec(ctx)
			return err
		})
		return n, err
	})
	return int64(total), err
}
