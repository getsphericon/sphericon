package businesseventdeliveries

import (
	"context"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/storeorderevent"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/storeorderprocessing"
)

// UnresolvedPosition stands for the read of a Notification reference where an attempt names the position of an
// operation (MarkFailed).
const UnresolvedPosition = -2

var _ = db.Declare(
	db.Fault("storeorderevent_workspace_id_connection_id_delivery_key", "callback intake inserts ON CONFLICT DO NOTHING for a delivery key"),
	db.Fault("store_order_events_connections_store_order_events", "callback intake holds the Workspace lock and verifies the Connection before writing an event"),
)

// Arrival is a verified delivery to keep.
type Arrival struct {
	ConnectionID int64
	// Paused says the Connection is paused, so the delivery waits for its resume.
	Paused bool
	// Key identifies the delivery (Key), so a repeated one is kept once.
	Key string
	// Body is the normalized delivery, and Named its operations as the adapter read them.
	Body  []byte
	Named []*v1.EventSourceResult
	// Operations are where each operation stands.
	Operations []storeorderprocessing.Operation
}

// KeepIn keeps a delivery that arrived, waiting, and queues it unless its Connection is paused. One already kept
// changes nothing. Under the Workspace lock, a pause or a resume of the Connection comes wholly before it or after.
func (m *Module) KeepIn(ctx context.Context, l *ent.WorkspaceLocked, arrival Arrival) error {
	ts := l.Scope()
	create := ts.StoreOrderEvent().Create().SetConnectionID(arrival.ConnectionID).SetDeliveryKey(arrival.Key).
		SetNormalizedDelivery(arrival.Body).SetOperations(arrival.Operations).SetProcessingState(storeorderprocessing.Pending)
	if digests := personDigests(ts.WorkspaceID(), arrival.Named); len(digests) != 0 {
		create.SetCustomerEmailHashes(digests)
	}
	id, err := create.OnConflictColumns(storeorderevent.FieldWorkspaceID, storeorderevent.FieldConnectionID, storeorderevent.FieldDeliveryKey).
		DoNothing().ID(ctx)
	inserted, err := db.Inserted(err)
	if err != nil || !inserted || arrival.Paused {
		return err
	}
	return m.bus.EnqueueIn(ctx, l, ProcessStoreOrderArgs{WorkspaceID: ts.WorkspaceID(), EventID: id}, nil)
}

// Pending reads a delivery that waits, nil when it waits no more.
func (m *Module) Pending(ctx context.Context, s *ent.Scoped, id int64) (*ent.StoreOrderEvent, error) {
	return onePending(ctx, s.StoreOrderEvent().Query(), id)
}

// HoldPendingIn is Pending holding the delivery to the end of the transaction, for one
// that changes it. The delivery is locked before any Contact, here as in an Erasure
// (businesseventdeliveriesunchecked.Module.Hold), so the two take turns and never wait in a cycle.
func (m *Module) HoldPendingIn(ctx context.Context, ts *ent.Scoped, id int64) (*ent.StoreOrderEvent, error) {
	return onePending(ctx, ts.StoreOrderEvent().Query().ForUpdate(), id)
}

func onePending(ctx context.Context, query *ent.StoreOrderEventQuery, id int64) (*ent.StoreOrderEvent, error) {
	event, err := query.Where(storeorderevent.ID(id), storeorderevent.ProcessingStateEQ(storeorderprocessing.Pending)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return event, err
}

// SaveProgressIn stores where the operations of the delivery stand, with the Contact its last Identify was recorded
// as, 0 for none, in the transaction that recorded them.
func (m *Module) SaveProgressIn(ctx context.Context, ts *ent.Scoped, delivery *ent.StoreOrderEvent, identified int64) error {
	update := ts.StoreOrderEvent().UpdateOneID(delivery.ID).SetOperations(delivery.Operations)
	if identified == 0 {
		update.ClearIdentifiedContact()
	} else {
		update.SetIdentifiedContact(identified)
	}
	return update.Exec(ctx)
}

// Resolution is what a Notification reference resolved to: the body, its operations as the adapter read them, and
// where each stands. A reference with nothing to record has only the last.
type Resolution struct {
	Body       []byte
	Named      []*v1.EventSourceResult
	Operations []storeorderprocessing.Operation
}

// SaveResolutionIn stores what the reference the delivery kept resolved to, before any operation of it is attempted.
func (m *Module) SaveResolutionIn(ctx context.Context, ts *ent.Scoped, delivery *ent.StoreOrderEvent, resolution Resolution) error {
	update := ts.StoreOrderEvent().UpdateOneID(delivery.ID).SetOperations(resolution.Operations)
	if resolution.Body != nil {
		update.SetNormalizedDelivery(resolution.Body)
	}
	if digests := personDigests(ts.WorkspaceID(), resolution.Named); len(digests) != 0 {
		update.SetCustomerEmailHashes(digests)
	}
	return update.Exec(ctx)
}

// MarkFailed records that the last attempt at the operation in attemptedPosition, or at resolving a Notification
// reference (UnresolvedPosition), failed: the delivery waits for a Member's Retry or Discard. A delivery that
// moved on meanwhile is left as it is.
func (m *Module) MarkFailed(ctx context.Context, s *ent.Scoped, eventID int64, attemptedPosition int) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		event, err := m.HoldPendingIn(ctx, ts, eventID)
		if err != nil || event == nil {
			return err
		}
		position := storeorderprocessing.Next(event.Operations)
		if (attemptedPosition >= 0 && position != attemptedPosition) ||
			(attemptedPosition == UnresolvedPosition && len(event.Operations) != 0) {
			// Another worker committed the operation after this attempt failed.
			return nil
		}
		if position >= 0 {
			event.Operations[position].Outcome = storeorderprocessing.OperationFailed
			if err := ts.StoreOrderEvent().UpdateOneID(eventID).SetOperations(event.Operations).Exec(ctx); err != nil {
				return err
			}
		}
		return m.move(ctx, ts, event, storeorderprocessing.Failed)
	})
}
