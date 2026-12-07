package outboundmessagesunchecked

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/withdrawaltombstone"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// TombstonePrune names the WithdrawalTombstones PruneTombstones deletes: those kept before Before,
// Batch of them to a statement.
type TombstonePrune struct {
	Before time.Time
	Batch  int
}

// PruneTombstones deletes the WithdrawalTombstones of every Workspace kept before in.Before and
// returns how many. A tombstone ends with the Events that may name its message (ADR 0019): no click
// of a message is recorded once it is gone, so each was stored before its tombstone. The Event
// retention run (internal/usecase/eventretention) calls it with its own cutoff once its Events are
// pruned, which this module cannot check. It spans every Workspace, so it takes the raw client.
func (m *Module) PruneTombstones(ctx context.Context, client *ent.Client, in TombstonePrune) (int64, error) {
	total, err := drain.Batches(in.Batch, func() (int, error) {
		ids, err := client.WithdrawalTombstone.Query().
			Where(withdrawaltombstone.CreatedAtLT(in.Before)).
			Order(withdrawaltombstone.ByCreatedAt()).
			Limit(in.Batch).
			IDs(ctx)
		if err != nil || len(ids) == 0 {
			return 0, err
		}
		return client.WithdrawalTombstone.Delete().Where(withdrawaltombstone.IDIn(ids...)).Exec(ctx)
	})
	if err != nil {
		return int64(total), fmt.Errorf("prune the withdrawal tombstones: %w", err)
	}
	return int64(total), nil
}
