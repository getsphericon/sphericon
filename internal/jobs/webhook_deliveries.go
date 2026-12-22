package jobs

import (
	"context"

	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// PruneWebhookDeliveriesArgs deletes the Webhook deliveries past their 30 days (ADR 0345): a
// diagnostic record, which holds personal data in its body only for that time.
type PruneWebhookDeliveriesArgs struct{}

func (PruneWebhookDeliveriesArgs) Kind() string { return "webhook_deliveries_prune" }

// prune deletes the deliveries past their window, by the Instance clock.
func (PruneWebhookDeliveriesArgs) prune(ctx context.Context, d Deps) error {
	deleted, err := d.Endpoints.PruneDeliveries(ctx, d.Unscoped, drain.Size)
	return logPruned(ctx, "expired webhook deliveries pruned", deleted, err)
}
