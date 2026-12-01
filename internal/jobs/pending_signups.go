package jobs

import (
	"context"
	"time"
)

// pendingSignupsInterval is how often expired pending sign-ups are pruned: a pending sign-up lives
// ten minutes, so an hour bounds how long an abandoned one's provider data stays.
const pendingSignupsInterval = time.Hour

// PrunePendingSignupsArgs is the hourly tick that deletes the expired pending sign-ups of the
// Sign-in providers (ADR 0062).
type PrunePendingSignupsArgs struct{}

func (PrunePendingSignupsArgs) Kind() string { return "pending_signups_prune" }

// prune deletes the provider sign-ups whose Sign-up items were never answered; the users module
// decides by its clock which are expired.
func (PrunePendingSignupsArgs) prune(ctx context.Context, d Deps) error {
	deleted, err := d.Users.PruneExpiredPendingSignups(ctx)
	return logPruned(ctx, "expired pending sign-ups pruned", deleted, err)
}
