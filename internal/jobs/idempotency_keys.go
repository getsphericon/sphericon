package jobs

import "context"

// PruneIdempotencyKeysArgs is the daily tick that deletes the Idempotency-Keys of the external API
// older than idempotencykeys.Lifetime (ADR 0222).
type PruneIdempotencyKeysArgs struct{}

func (PruneIdempotencyKeysArgs) Kind() string { return "idempotency_keys_prune" }

// prune deletes the keys past their lifetime, aged by the clock of the Idempotency-Keys module. A
// key is forgotten at its lifetime whether or not this has run: it only frees the storage.
func (PruneIdempotencyKeysArgs) prune(ctx context.Context, d Deps) error {
	deleted, err := d.Idempotency.Prune(ctx)
	return logPruned(ctx, "expired idempotency keys pruned", deleted, err)
}
