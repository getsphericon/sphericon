package jobs

import "context"

// PruneBusinessEventDeliveriesArgs is the daily tick that deletes the Business event deliveries settled more than 30 days ago
// (ADR 0324).
type PruneBusinessEventDeliveriesArgs struct{}

func (PruneBusinessEventDeliveriesArgs) Kind() string { return "business_event_deliveries_prune" }

func (PruneBusinessEventDeliveriesArgs) run(ctx context.Context, d *Deps) error {
	deleted, err := d.EventDeliveries.PruneSettled(ctx)
	return logPruned(ctx, "settled Business event deliveries pruned", deleted, err)
}
