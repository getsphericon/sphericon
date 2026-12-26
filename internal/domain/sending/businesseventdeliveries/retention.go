package businesseventdeliveries

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// settledLifetime is how long a settled Business event delivery is kept (ADR 0324, ADR 0215).
const settledLifetime = 30 * 24 * time.Hour

// PruneSettled deletes, across Workspaces and in bounded batches, the Business event deliveries that
// settled more than 30 days ago: applied, invalid, ignored and discarded ones, and a Conflict a Member acknowledged or the deletion of its Connection settled.
// A waiting or failed delivery and an unacknowledged Conflict have not settled, and stay whatever their age.
func (m *Module) PruneSettled(ctx context.Context) (int, error) {
	settledBefore := businesseventdelivery.SettledAtLTE(m.now().Add(-settledLifetime))
	total, err := drain.Batches(drain.Size, func() (int, error) {
		return m.client.BusinessEventDelivery.Delete().Where(db.BatchBy(drain.Size, businesseventdelivery.FieldSettledAt, settledBefore)).Exec(ctx)
	})
	if err != nil {
		return total, fmt.Errorf("businesseventdeliveries: prune settled Business event deliveries: %w", err)
	}
	return total, nil
}
