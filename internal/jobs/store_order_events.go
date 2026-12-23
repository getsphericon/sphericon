package jobs

import "context"

// PruneStoreOrderEventsArgs is the daily tick that deletes the store order deliveries settled more than 30 days ago
// (ADR 0324).
type PruneStoreOrderEventsArgs struct{}

func (PruneStoreOrderEventsArgs) Kind() string { return "store_order_events_prune" }

func (PruneStoreOrderEventsArgs) run(ctx context.Context, d Deps) error {
	deleted, err := d.EventDeliveries.PruneSettledOrderEvents(ctx)
	return logPruned(ctx, "settled store order deliveries pruned", deleted, err)
}
