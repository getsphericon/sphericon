package jobs

import (
	"context"

	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// PruneAnalyticsRemovalsArgs is the daily tick that deletes the removals of the Analytics store older
// than the 30 days they are kept (ADR 0347).
type PruneAnalyticsRemovalsArgs struct{}

func (PruneAnalyticsRemovalsArgs) Kind() string { return "analytics_removals_prune" }

// prune deletes the removals past their retention. It is instance-wide.
func (PruneAnalyticsRemovalsArgs) prune(ctx context.Context, d Deps) error {
	deleted, err := d.AnalyticsStore.Prune(ctx, drain.Size)
	return logPruned(ctx, "old analytics removals pruned", deleted, err)
}
