package events

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/eventreceipt"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// RetentionDays describes the configured Event retention for reports. A partial day rounds
// up so zero always means that Events are kept forever.
func RetentionDays(retention time.Duration) int {
	if retention <= 0 {
		return 0
	}
	return 1 + int((retention-1)/(24*time.Hour))
}

// Horizon is the Event retention seen at one moment: an Event created before its start may be
// pruned already, so a figure counted from Events is complete only for what began at or after it
// (ADR 0189). Its zero value keeps Events forever.
type Horizon struct {
	since time.Time // zero: Events are kept forever
}

// HorizonAt is the Horizon of retention (0 or less keeps Events forever) at now.
func HorizonAt(retention time.Duration, now time.Time) Horizon {
	if retention <= 0 {
		return Horizon{}
	}
	return Horizon{since: now.Add(-retention)}
}

// Covers says whether every Event created at or after start is still kept.
func (h Horizon) Covers(start time.Time) bool {
	return !start.Before(h.since)
}

// Kept narrows a query to the Events inside the Horizon, those a prune may not have reached.
func (h Horizon) Kept() predicate.Event {
	return event.CreatedAtGTE(h.since)
}

// ReceiptLifetime is how long a receipt of an external fact (ADR 0114) is kept (ADR 0215). A
// receipt matters only for a fact with no Event: one that has an Event is refused by its source_id
// for as long as the Event lives, which is forever. A provider redelivers within hours or days, so
// a redelivery later than this runs again: a fact with no Event, and an Event an Erasure scrubbed of
// its source_id.
const ReceiptLifetime = 30 * 24 * time.Hour

// PruneReceipts deletes the receipts of external facts created more than ReceiptLifetime before
// now, in batches of batchSize, and returns how many it removed. A receipt holds a digest and no
// Workspace, so this age is its only end.
func PruneReceipts(ctx context.Context, client *ent.Client, batchSize int, now time.Time) (int64, error) {
	cutoff := now.Add(-ReceiptLifetime)
	batch := db.BatchBy(batchSize, eventreceipt.FieldCreatedAt, eventreceipt.CreatedAtLT(cutoff))
	return pruneBatches(ctx, "receipts", batchSize, func(ctx context.Context) (int, error) {
		return client.EventReceipt.Delete().Where(batch).Exec(ctx)
	})
}

// pruneBatches runs deleteBatch, which deletes at most batchSize rows, until a batch comes back short,
// and returns how many it removed. what names the rows in its errors.
func pruneBatches(ctx context.Context, what string, batchSize int, deleteBatch func(context.Context) (int, error)) (int64, error) {
	removed, err := drain.Batches(batchSize, func() (int, error) { return deleteBatch(ctx) })
	if err != nil {
		return int64(removed), fmt.Errorf("delete expired %s batch: %w", what, err)
	}
	return int64(removed), nil
}
