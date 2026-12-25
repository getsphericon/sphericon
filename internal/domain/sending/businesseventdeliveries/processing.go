package businesseventdeliveries

import (
	"context"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/deliveryperson"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

// UnresolvedPosition stands for the read of a Notification reference where an attempt names the position of an
// operation (MarkFailed).
const UnresolvedPosition = -2

var _ = db.Declare(
	db.Fault("businesseventdelivery_workspace_id_connection_id_delivery_key", "callback intake inserts ON CONFLICT DO NOTHING for a delivery key"),
	db.Fault("business_event_deliveries_connections_business_event_deliveries", "callback intake holds the Workspace lock and verifies the Connection before writing an event"),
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
	Operations []businesseventprocessing.Operation
	// Reference is what of a Notification reference Body leaves out: its facts and whom they are about.
	Reference *v1.NotificationReference
}

// KeepIn keeps a delivery that arrived, waiting, and queues it unless its Connection is paused. One already kept
// changes nothing. Under the Workspace lock, a pause or a resume of the Connection comes wholly before it or after.
func (m *Module) KeepIn(ctx context.Context, l *ent.WorkspaceLocked, arrival Arrival) error {
	ts := l.Scope()
	create := ts.BusinessEventDelivery().Create().SetConnectionID(arrival.ConnectionID).SetDeliveryKey(arrival.Key).
		SetNormalizedDelivery(arrival.Body).SetOperations(arrival.Operations).SetProcessingState(businesseventprocessing.Pending)
	digests := personDigests(ts.WorkspaceID(), arrival.Named)
	if reference := arrival.Reference; reference != nil {
		sealed, err := m.sealReference(ts.WorkspaceID(), arrival.ConnectionID, arrival.Key, reference)
		if err != nil {
			return err
		}
		create.SetNotificationFactsEncrypted(sealed)
		person := reference.GetPerson()
		digests = deliveryperson.Named("", person.GetEmail(), person.GetPhone()).Digests(ts.WorkspaceID())
	}
	if len(digests) != 0 {
		create.SetPersonDigests(digests)
	}
	id, err := create.OnConflictColumns(businesseventdelivery.FieldWorkspaceID, businesseventdelivery.FieldConnectionID, businesseventdelivery.FieldDeliveryKey).
		DoNothing().ID(ctx)
	inserted, err := db.Inserted(err)
	if err != nil || !inserted || arrival.Paused {
		return err
	}
	return m.bus.EnqueueIn(ctx, l, ProcessBusinessEventDeliveryArgs{WorkspaceID: ts.WorkspaceID(), EventID: id}, nil)
}

// Pending reads a delivery that waits, nil when it waits no more.
func (m *Module) Pending(ctx context.Context, s *ent.Scoped, id int64) (*ent.BusinessEventDelivery, error) {
	return onePending(ctx, s.BusinessEventDelivery().Query(), id)
}

// HoldPendingIn is Pending holding the delivery to the end of the transaction, for one
// that changes it. The delivery is locked before any Contact, here as in an Erasure
// (businesseventdeliveriesunchecked.Module.Hold), so the two take turns and never wait in a cycle.
func (m *Module) HoldPendingIn(ctx context.Context, ts *ent.Scoped, id int64) (*ent.BusinessEventDelivery, error) {
	return onePending(ctx, ts.BusinessEventDelivery().Query().ForUpdate(), id)
}

func onePending(ctx context.Context, query *ent.BusinessEventDeliveryQuery, id int64) (*ent.BusinessEventDelivery, error) {
	event, err := query.Where(businesseventdelivery.ID(id), businesseventdelivery.ProcessingStateEQ(businesseventprocessing.Pending)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return event, err
}

// SaveProgressIn stores where the operations of the delivery stand, with the Contact its last Identify was recorded
// as, 0 for none, in the transaction that recorded them.
func (m *Module) SaveProgressIn(ctx context.Context, ts *ent.Scoped, delivery *ent.BusinessEventDelivery, identified int64) error {
	update := ts.BusinessEventDelivery().UpdateOneID(delivery.ID).SetOperations(delivery.Operations)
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
	Operations []businesseventprocessing.Operation
}

// SaveResolutionIn stores what the reference the delivery kept resolved to, before any operation of it is attempted.
func (m *Module) SaveResolutionIn(ctx context.Context, ts *ent.Scoped, delivery *ent.BusinessEventDelivery, resolution Resolution) error {
	update := ts.BusinessEventDelivery().UpdateOneID(delivery.ID).SetOperations(resolution.Operations)
	if resolution.Body != nil {
		update.SetNormalizedDelivery(resolution.Body).ClearNotificationFactsEncrypted()
	}
	// Whom the reference was about stays beside whom the operations name: an Erasure of either finds the
	// delivery, one that waited for this write included.
	if digests := lo.Union(delivery.PersonDigests, personDigests(ts.WorkspaceID(), resolution.Named)); len(digests) != 0 {
		update.SetPersonDigests(digests)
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
		position := businesseventprocessing.Next(event.Operations)
		if (attemptedPosition >= 0 && position != attemptedPosition) ||
			(attemptedPosition == UnresolvedPosition && len(event.Operations) != 0) {
			// Another worker committed the operation after this attempt failed.
			return nil
		}
		if position >= 0 {
			event.Operations[position].Outcome = businesseventprocessing.OperationFailed
			if err := ts.BusinessEventDelivery().UpdateOneID(eventID).SetOperations(event.Operations).Exec(ctx); err != nil {
				return err
			}
		}
		return m.move(ctx, ts, event, businesseventprocessing.Failed)
	})
}
