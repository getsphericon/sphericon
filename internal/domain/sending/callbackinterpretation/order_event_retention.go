package callbackinterpretation

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent/storeorderevent"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// orderEventLifetime is how long a settled store order delivery is kept (ADR 0324, ADR 0215).
const orderEventLifetime = 30 * 24 * time.Hour

// PruneSettledOrderEvents deletes, across Workspaces and in bounded batches, the store order deliveries that
// settled more than 30 days ago: applied, invalid, ignored and discarded ones, and a Conflict a Member acknowledged.
// A waiting or failed delivery and an unacknowledged Conflict have not settled, and stay whatever their age.
func (m *OrderHooks) PruneSettledOrderEvents(ctx context.Context) (int, error) {
	settledBefore := storeorderevent.SettledAtLTE(m.now().Add(-orderEventLifetime))
	total, err := drain.Batches(drain.Size, func() (int, error) {
		return m.client.StoreOrderEvent.Delete().Where(db.BatchBy(drain.Size, storeorderevent.FieldSettledAt, settledBefore)).Exec(ctx)
	})
	if err != nil {
		return total, fmt.Errorf("callbackinterpretation: prune settled store order deliveries: %w", err)
	}
	return total, nil
}
