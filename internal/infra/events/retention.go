package events

import (
	"context"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/eventreceipt"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/schema"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// RetentionDays describes the configured Event retention for reports. A partial day rounds
// up so zero always means that Events are kept forever. Pruning uses the exact duration.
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

// PruneEvents deletes analytical Events created more than retention ago, in
// batches of batchSize, and returns how many it removed. Age is created_at (the
// insert time), not occurred_at: created_at is never null and is what the table's
// growth follows; an Event backfilled with an old occurred_at is kept until its
// row itself ages out. A retention of zero or less disables the prune. The job is
// idempotent: a rerun finds nothing left to delete.
func PruneEvents(ctx context.Context, client *ent.Client, retention time.Duration, batchSize int, now time.Time) (int64, error) {
	if retention <= 0 {
		return 0, nil
	}
	cutoff := now.Add(-retention)
	batch := predicate.Event(oldest(event.Table, batchSize, event.CreatedAtLT(cutoff), expirable()))
	return pruneBatches(ctx, "events", batchSize, func(ctx context.Context) (int, error) {
		return client.Event.Delete().Where(batch).Exec(ctx)
	})
}

// expirable is schema.ExpirableEventPredicate on the generated query: the same text the
// partial index is declared with, so the delete can always use that index.
func expirable() predicate.Event {
	return predicate.Event(func(s *sql.Selector) {
		// raw sql: the text of the partial index's WHERE, so the planner can use that index; an ent
		// predicate would render differently and miss it.
		s.Where(sql.P(func(b *sql.Builder) { b.WriteString(schema.ExpirableEventPredicate) }))
	})
}

// PruneReceipts deletes the receipts of external facts (ADR 0114) created more than retention ago,
// in batches of batchSize, and returns how many it removed. A receipt only rejects a redelivered
// fact, and the Events' own deduplication by source_id ends with the same window, so a fact older
// than it may be consumed again: a provider redelivers within days, never past the window. A
// receipt holds a digest and no Workspace, so this age is its only end. A retention of zero or less
// disables the prune.
func PruneReceipts(ctx context.Context, client *ent.Client, retention time.Duration, batchSize int, now time.Time) (int64, error) {
	if retention <= 0 {
		return 0, nil
	}
	cutoff := now.Add(-retention)
	batch := predicate.EventReceipt(oldest(eventreceipt.Table, batchSize, eventreceipt.CreatedAtLT(cutoff)))
	return pruneBatches(ctx, "receipts", batchSize, func(ctx context.Context) (int, error) {
		return client.EventReceipt.Delete().Where(batch).Exec(ctx)
	})
}

// oldest narrows a delete to the batchSize oldest rows of table, by created_at, among those where
// selects, so one statement deletes a batch. Both tables prune by their id and created_at columns.
func oldest[P ~func(*sql.Selector)](table string, batchSize int, where ...P) func(*sql.Selector) {
	return func(s *sql.Selector) {
		batch := sql.Select(event.FieldID).From(sql.Table(table))
		for _, p := range where {
			p(batch)
		}
		s.Where(sql.In(s.C(event.FieldID), batch.OrderBy(event.FieldCreatedAt).Limit(batchSize)))
	}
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
