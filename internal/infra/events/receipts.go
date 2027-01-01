package events

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/eventreceipt"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
)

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

// ClaimReceiptIn reserves a report contribution in the transaction of the fact that caused it.
// The receipt stores only a digest. The caller supplies a distinct identity for its contribution.
func (b *Bus) ClaimReceiptIn(ctx context.Context, s *scoped.Scoped, name, key string) (bool, error) {
	pub, err := b.publisherOf(s)
	if err != nil {
		return false, err
	}
	return pub.claimExternal(ctx, Envelope{WorkspaceID: s.WorkspaceID(), Name: name, DedupKey: key})
}
