package jobs

import (
	"context"
)

// unverifiedUsersBatch bounds the rows one DELETE removes so a large backlog never
// holds a long lock.
const unverifiedUsersBatch = 500

// PruneUnverifiedUsersArgs is the daily tick that deletes stale Unverified Users
// (ADR 0030).
type PruneUnverifiedUsersArgs struct{}

func (PruneUnverifiedUsersArgs) Kind() string { return "unverified_users_prune" }

// prune frees the addresses held by Sign-ups whose verify link was never used; the users module
// decides which Users are stale. A zero retention disables it.
func (PruneUnverifiedUsersArgs) prune(ctx context.Context, d Deps) error {
	deleted, err := d.Users.PruneUnverified(ctx, d.Retention.UnverifiedUsers, unverifiedUsersBatch)
	return logPruned(ctx, "stale unverified users pruned", deleted, err)
}
