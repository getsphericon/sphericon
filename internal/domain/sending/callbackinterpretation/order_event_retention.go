package callbackinterpretation

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent/storeorderevent"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
	"github.com/getsphericon/sphericon/internal/vocabulary/storeorderprocessing"
)

// orderEventLifetime is how long a settled store order delivery is kept (ADR 0324, ADR 0215).
const orderEventLifetime = 30 * 24 * time.Hour

// PruneSettledOrderEvents deletes, across Workspaces and in bounded batches, the store order deliveries that
// settled more than 30 days ago: applied, invalid and discarded ones, and a Conflict a Member acknowledged.
// A waiting or failed delivery and an unacknowledged Conflict stay until they settle, whatever their age.
// A settled delivery is not written again, so its update time is when it settled.
func (m *Module) PruneSettledOrderEvents(ctx context.Context) (int, error) {
	settledBefore := storeorderevent.And(
		storeorderevent.UpdatedAtLTE(m.now().Add(-orderEventLifetime)),
		storeorderevent.Or(
			storeorderevent.ProcessingStateIn(storeorderprocessing.Applied, storeorderprocessing.Invalid, storeorderprocessing.Discarded),
			storeorderevent.And(storeorderevent.ProcessingStateEQ(storeorderprocessing.Conflict), storeorderevent.ConflictAcknowledgedAtNotNil()),
		),
	)
	total, err := drain.Batches(drain.Size, func() (int, error) {
		return m.client.StoreOrderEvent.Delete().Where(db.BatchBy(drain.Size, storeorderevent.FieldUpdatedAt, settledBefore)).Exec(ctx)
	})
	if err != nil {
		return total, fmt.Errorf("callbackinterpretation: prune settled store order deliveries: %w", err)
	}
	return total, nil
}
