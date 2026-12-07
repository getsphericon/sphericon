package jobs

import (
	"context"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// PruneReceiptsArgs is the daily tick that deletes the receipts of external facts older than
// events.ReceiptLifetime (ADR 0114, ADR 0215).
type PruneReceiptsArgs struct{}

func (PruneReceiptsArgs) Kind() string { return "event_receipts_prune" }

// prune deletes the receipts past their lifetime, by the Instance clock. It is instance-wide, so it
// takes the raw ent client.
func (PruneReceiptsArgs) prune(ctx context.Context, d Deps) error {
	deleted, err := events.PruneReceipts(ctx, d.Ent, drain.Size, d.Clock())
	return logPruned(ctx, "expired event receipts pruned", deleted, err)
}
