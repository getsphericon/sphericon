package events

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
)

// OrderEvent is the accepted financial input for the recorder. EventID and any refund_id are
// opaque financial keys. The worker resolves ContactID only for an originally identified completion.
type OrderEvent struct {
	Action     string
	Properties map[string]any
	ContactID  int64
	OccurredAt time.Time
	EventID    string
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
func RecordOrder(ctx context.Context, client *ent.Client, recorder OrderRecorder, workspaceID, sourceRowID int64, in OrderEvent) error {
	if err := recorder.Prepare(ctx, client.Scoped(workspaceID), in); err != nil {
		return err
	}
	tx, err := client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin order transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	// One transaction at a time reads the order Events of a Workspace: an Order Completed that
	// creates an Order and an Event that finds it missing and is held would otherwise cross, and
	// the held one would wait for ever.
	if err := postgres.LockTx(ctx, tx.Client(), recorder.LockKey(workspaceID)); err != nil {
		return fmt.Errorf("lock the orders of the Workspace: %w", err)
	}
	s := tx.Client().Scoped(workspaceID)
	if sourceRowID != 0 {
		source, err := s.Event().Query().Where(event.ID(sourceRowID)).Select(event.FieldContactID).Only(ctx)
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
	return tx.Commit()
}
