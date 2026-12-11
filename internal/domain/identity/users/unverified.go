package users

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/user"
)

// stale selects the Users that have no Verified email and no Membership and were created before
// cutoff: the Unverified Users a prune deletes (ADR 0030).
func stale(cutoff time.Time) []predicate.User {
	return []predicate.User{user.EmailVerifiedAtIsNil(), user.Not(user.HasMemberships()), user.CreatedAtLT(cutoff)}
}

// StaleUnverifiedIn locks and returns the ids of at most batch Unverified Users that have no
// Membership and were created more than retention ago, in the transaction tx, rechecking the
// stale predicates under the User lock so verification and pruning agree on which Users are
// deleted and receive tombstones. A zero retention selects none. The caller deletes them with
// DeleteUnverifiedIn in the same transaction, after whatever must go before them. Invitations
// reference an email, not a User, so a pending one to a pruned address is untouched (ADR 0030).
func (a *Module) StaleUnverifiedIn(ctx context.Context, tx *ent.Client, retention time.Duration, batch int) ([]int64, error) {
	if retention <= 0 {
		return nil, nil
	}
	return tx.User.Query().
		Where(stale(a.now().Add(-retention))...).
		Order(user.ByID()).
		Limit(batch).
		ForUpdate().
		IDs(ctx)
}

// DeleteUnverifiedIn deletes the Users StaleUnverifiedIn returned, in the same transaction, and
// returns how many went.
func (a *Module) DeleteUnverifiedIn(ctx context.Context, tx *ent.Client, ids []int64) (int, error) {
	return tx.User.Delete().Where(user.IDIn(ids...)).Exec(ctx)
}
