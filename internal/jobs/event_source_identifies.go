package jobs

import "context"

// PruneEventSourceIdentifiesArgs prunes expired Identify replay protection (ADR 0295).
type PruneEventSourceIdentifiesArgs struct{}

func (PruneEventSourceIdentifiesArgs) Kind() string { return "event_source_identifies_prune" }

func (PruneEventSourceIdentifiesArgs) prune(ctx context.Context, d Deps) error {
	deleted, err := d.EventSources.PruneIdentifies(ctx)
	return logPruned(ctx, "expired Event source Identify receipts pruned", deleted, err)
}
