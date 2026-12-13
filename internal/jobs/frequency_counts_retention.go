package jobs

import (
	"context"

	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// PruneFrequencyCountsArgs is the daily tick that deletes the count rows of the Frequency cap older
// than the longest period a cap may have (ADR 0178).
type PruneFrequencyCountsArgs struct{}

func (PruneFrequencyCountsArgs) Kind() string { return "frequency_counts_retention" }

// prune deletes the count rows no cap counts any more. It is instance-wide, so it hands the module
// the raw ent client.
func (PruneFrequencyCountsArgs) prune(ctx context.Context, d Deps) error {
	deleted, err := d.FrequencyCaps.Prune(ctx, d.Unscoped, drain.Size)
	return logPruned(ctx, "expired frequency count rows pruned", deleted, err)
}
