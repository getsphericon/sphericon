package jobs

import (
	"context"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// PruneWebhookAttemptsArgs is the daily tick that deletes the Webhook attempts older than 30 days
// (ADR 0345): a diagnostic record, outside ADR 0215's rule for facts.
type PruneWebhookAttemptsArgs struct{}

func (PruneWebhookAttemptsArgs) Kind() string { return "webhook_attempts_prune" }

// prune deletes the attempts past their retention, by the Instance clock.
func (PruneWebhookAttemptsArgs) prune(ctx context.Context, d Deps) error {
	deleted, err := events.PruneWebhookAttempts(ctx, d.Unscoped, d.Clock(), drain.Size)
	return logPruned(ctx, "expired webhook attempts pruned", deleted, err)
}
