package jobs

import (
	"context"
)

// PrunePasskeyChallengesArgs is the daily tick that deletes spent Passkey challenges (ADR 0051).
type PrunePasskeyChallengesArgs struct{}

func (PrunePasskeyChallengesArgs) Kind() string { return "passkey_challenges_prune" }

// prune deletes the spent challenges older than passkeys.SpentChallengeRetention, which outlasts
// any ceremony cookie, aged by the clock of the Passkeys module.
func (PrunePasskeyChallengesArgs) prune(ctx context.Context, d Deps) error {
	deleted, err := d.Passkeys.PruneSpentChallenges(ctx)
	return logPruned(ctx, "spent passkey challenges pruned", deleted, err)
}
