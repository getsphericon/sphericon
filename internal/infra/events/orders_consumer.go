package events

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
)

// OrderEvent is the accepted financial input for the recorder. EventID and any refund_id are
// opaque financial keys. The worker resolves ContactID only for an originally identified completion.
type OrderEvent struct {
	Action     string
	Properties map[string]any
	ContactID  int64
	OccurredAt time.Time
	EventID    string
	OriginKey  string
	// Anonymous is a completion sent with no Contact, whose Order takes no credit.
	Anonymous bool
}

// OrderRecorder reads order Events into Orders (ADR 0064), the attribution of each Order
// included. The orders consumer delegates to it, like the webhooks consumer does to its
// dispatcher: the consumer owns the transaction and the lock, the recorder everything else.
type OrderRecorder interface {
	// Prepare does what commits on its own before the Event's transaction opens (the first
	// Order Completed sets the Reporting currency), so the transaction never waits on a second
	// one. It must be safe to repeat: a redelivered Event prepares again.
	Prepare(ctx context.Context, s *ent.Scoped, ev OrderEvent) error
	// Record applies one order Event to the Workspace behind s, inside the transaction.
	Record(ctx context.Context, s *ent.Scoped, ev OrderEvent) error
	// LockKey is the advisory lock key of the Workspace's order facts, which the intake takes
	// itself in its own transaction.
	LockKey(workspaceID int64) int64
}

// RecordOrder applies the financial input independently of the analytical Event's lifetime.
// A completion may use the original Event row to recover the Contact for attribution. Erasure
// removes the personal row, in which case the Order still contributes anonymous revenue.
//
// after runs in the same transaction, once the outcome is recorded, whatever it was (recorded,
// held, an identical repeat, a refused input): it queues the jobs that wait for the Order
// (Consumer.QueuedBy, ADR 0235), which exist iff the transaction commits.
func (b *Bus) RecordOrder(ctx context.Context, client *ent.Client, recorder OrderRecorder, workspaceID, sourceRowID int64, in OrderEvent,
	after func(ctx context.Context, s *ent.Scoped, q Enqueuer) error,
) error {
	if err := recorder.Prepare(ctx, client.Scoped(workspaceID), in); err != nil {
		return err
	}
	return b.WithinScopedEnqueueTx(ctx, client.Scoped(workspaceID), func(s *ent.Scoped, _ Publisher, q Enqueuer) error {
		// One transaction at a time reads the order Events of a Workspace: an Order Completed that
		// creates an Order and an Event that finds it missing and is held would otherwise cross, and
		// the held one would wait for ever.
		if err := b.LockIn(ctx, s, recorder.LockKey(workspaceID)); err != nil {
			return fmt.Errorf("lock the orders of the Workspace: %w", err)
		}
		if sourceRowID != 0 {
			// FOR SHARE orders the read with an Identify that stitches the Event: one that holds
			// the row commits first and the Contact is read, or it waits for this Order to commit
			// and finds it to attach (orders.AttachVisitorIn).
			source, err := s.Event().Query().Where(event.ID(sourceRowID)).Select(event.FieldContactID).ForShare().Only(ctx)
			switch {
			case ent.IsNotFound(err):
				// The Event was erased or pruned while the job waited.
			case err != nil:
				return fmt.Errorf("read the Contact of the order Event: %w", err)
			case source.ContactID != nil:
				in.ContactID = *source.ContactID
			}
		}
		if err := recorder.Record(ctx, s, in); err != nil {
			return err
		}
		return after(ctx, s, q)
	})
}

// OrderReaction is what an order Event's stored row says to react to: the Contact and the source id
// the Event was recorded with, and its properties as the producer would have read them off the
// event (ADR 0235).
type OrderReaction struct {
	ContactID  int64
	SourceID   string
	Properties map[string]any
}

// ReactionTo reads the order Event of the row rowID, in the transaction s is bound to. It is nil
// when the Event has nothing to react to: Erasure removed its row, or it never had a Contact or a
// source id.
func ReactionTo(ctx context.Context, s *ent.Scoped, rowID int64) (*OrderReaction, error) {
	row, err := s.Event().Query().Where(event.ID(rowID)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the order Event to queue its reactions: %w", err)
	}
	if row.ContactID == nil || row.SourceID == nil {
		return nil, nil
	}
	return &OrderReaction{ContactID: *row.ContactID, SourceID: *row.SourceID, Properties: BoundedProperties(row.Properties)}, nil
}
