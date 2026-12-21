package callbackinterpretation

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"time"

	"github.com/riverqueue/river"
	"google.golang.org/protobuf/proto"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/storeorderevent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/ordercustomer"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/ordersubscription"
	"github.com/getsphericon/sphericon/internal/vocabulary/storeorderprocessing"
)

var errOrderEventNotFound = validation.NotFound("store order event not found", i18n.ErrorsNotFound)

// ErrBadCursor is a cursor of the order event history that no page handed out.
var ErrBadCursor = validation.InvalidReference("callbackinterpretation: invalid cursor", i18n.ErrorsListCursorInvalid)

var _ = db.Declare(
	db.Fault("storeorderevent_workspace_id_connection_id_delivery_key", "callback intake inserts ON CONFLICT DO NOTHING for a delivery key"),
	db.Fault("store_order_events_connections_store_order_events", "callback intake holds the Workspace lock and verifies the Connection before writing an event"),
)

func (m *OrderHooks) accept(ctx context.Context, row *ent.Connection, eventID string, order *v1.Order) error {
	body, err := proto.MarshalOptions{Deterministic: true}.Marshal(order)
	if err != nil {
		return inboundfacts.ErrUnreadable
	}
	// The delivery ID may be unsigned. Without it the normalized
	// fact identifies a redelivery, and with it a changed fact still reaches conflict detection.
	digest := sha256.New()
	_, _ = digest.Write([]byte(eventID))
	_, _ = digest.Write([]byte{0})
	_, _ = digest.Write(body)
	key := hex.EncodeToString(digest.Sum(nil))
	scope := events.Ingest(m.client.Scoped(row.WorkspaceID))
	return m.bus.WithinWorkspaceLockEnqueueTx(ctx, scope, func(l *ent.WorkspaceLocked, _ events.Publisher, q events.Enqueuer) error {
		ts := l.Scope()
		current, err := ts.Connection().Query().Where(connection.ID(row.ID), connection.OrderSubscriptionURLEQ(*row.OrderSubscriptionURL),
			connection.HasWorkspaceWith(workspaces.Live())).Only(ctx)
		if ent.IsNotFound(err) {
			return ErrNoHook
		}
		if err != nil {
			return err
		}
		// A paused Connection acknowledges what its store sends and keeps it waiting: resuming queues it (ADR 0324).
		if !current.Paused && current.OrderSubscriptionState != ordersubscription.Active {
			return inboundfacts.ErrUnavailable
		}
		create := ts.StoreOrderEvent().Create().SetConnectionID(row.ID).SetDeliveryKey(key).
			SetNormalizedOrder(body).SetProcessingState(storeorderprocessing.Pending)
		// The customer is found by a digest of their email while the delivery is unsettled (ADR 0337).
		if customer, named := ordercustomer.Of(ts.WorkspaceID(), order); named {
			create.SetCustomerEmailHash(customer)
		}
		id, err := create.
			OnConflictColumns(storeorderevent.FieldWorkspaceID, storeorderevent.FieldConnectionID, storeorderevent.FieldDeliveryKey).
			DoNothing().ID(ctx)
		inserted, err := db.Inserted(err)
		if err != nil || !inserted || current.Paused {
			return err
		}
		return q.Enqueue(ctx, connections.ProcessStoreOrderArgs{WorkspaceID: ts.WorkspaceID(), EventID: id}, nil)
	})
}

// HistoryInput is the page of a Connection's order deliveries a list reads: after the cursor a
// page handed out (pagination.IDCursor, empty for the newest), of at most Limit deliveries (the
// contract's default page size when below 1).
type HistoryInput struct {
	ConnectionID int64
	Cursor       string
	Limit        int
}

// StoreOrderEventHistory is a page of a Connection's order deliveries, newest first, and the cursor
// of the page after it, empty on the last.
type StoreOrderEventHistory struct {
	Items []*ent.StoreOrderEvent
	Next  string
}

// EventHistory reads a page of delivery metadata for the scoped Connection. A cursor no page handed
// out is ErrBadCursor.
func (m *OrderHooks) EventHistory(ctx context.Context, s *ent.Scoped, in HistoryInput) (StoreOrderEventHistory, error) {
	before, ok := pagination.ParseIDCursor(in.Cursor)
	if !ok {
		return StoreOrderEventHistory{}, ErrBadCursor
	}
	if _, err := m.connections.OrderImport(ctx, s, in.ConnectionID); err != nil {
		return StoreOrderEventHistory{}, err
	}
	limit := in.Limit
	if limit < 1 {
		limit = pagination.DefaultPageSize
	}
	query := s.StoreOrderEvent().Query().Where(storeorderevent.ConnectionID(in.ConnectionID))
	if before > 0 {
		query.Where(storeorderevent.IDLT(before))
	}
	var rows []*ent.StoreOrderEvent
	err := query.Order(ent.Desc(storeorderevent.FieldID)).Limit(limit+1).
		Select(storeorderevent.FieldID, storeorderevent.FieldProcessingState, storeorderevent.FieldCreatedAt, storeorderevent.FieldConflictAcknowledgedAt, storeorderevent.FieldConflictAcknowledgedBy).Scan(ctx, &rows)
	if err != nil {
		return StoreOrderEventHistory{}, err
	}
	page := pagination.ByID(rows, limit, func(e *ent.StoreOrderEvent) int64 { return e.ID })
	history := StoreOrderEventHistory{Items: page.Items}
	if page.Next > 0 {
		history.Next = pagination.IDCursor(page.Next)
	}
	return history, nil
}

func (m *OrderHooks) RetryEvent(ctx context.Context, s *ent.Scoped, eventID int64) error {
	return m.bus.WithinWorkspaceLockEnqueueTx(ctx, s, func(l *ent.WorkspaceLocked, pub events.Publisher, q events.Enqueuer) error {
		ts := l.Scope()
		event, err := ts.StoreOrderEvent().Query().Where(storeorderevent.ID(eventID)).Only(ctx)
		if ent.IsNotFound(err) {
			return errOrderEventNotFound
		}
		if err != nil {
			return err
		}
		id := event.ConnectionID
		account, err := m.connections.OrderImport(ctx, ts, id)
		if err != nil {
			return err
		}
		if event.ProcessingState != storeorderprocessing.Failed {
			return nil
		}
		if err := moveOrderEvent(ctx, ts, eventID, event.ProcessingState, storeorderprocessing.Pending, m.now()); err != nil {
			return err
		}
		if err := q.Enqueue(ctx, connections.ProcessStoreOrderArgs{WorkspaceID: ts.WorkspaceID(), EventID: event.ID}, nil); err != nil {
			return err
		}
		return events.RecordAudit(ctx, pub, &events.AuditEntry{
			WorkspaceID: ts.WorkspaceID(), Actor: ts.Actor(), Action: events.ActionConnectionOrderEventRetry,
			TargetType: connection.Label, TargetID: strconv.FormatInt(id, 10), TargetName: account.Row.Name,
			Diff: map[string]any{"eventId": strconv.FormatInt(eventID, 10)},
		})
	})
}

// DiscardEvent drops a failed delivery and its order data without applying it. A delivery that is not failed
// is left as it is, so a repeated request changes nothing.
func (m *OrderHooks) DiscardEvent(ctx context.Context, s *ent.Scoped, eventID int64) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, pub events.Publisher) error {
		ts := l.Scope()
		account, event, err := m.settleable(ctx, ts, eventID)
		if err != nil || event.ProcessingState != storeorderprocessing.Failed {
			return err
		}
		if err := moveOrderEvent(ctx, ts, eventID, event.ProcessingState, storeorderprocessing.Discarded, m.now()); err != nil {
			return err
		}
		return m.auditSettled(ctx, pub, ts, account, eventID, events.ActionConnectionOrderEventDiscard)
	})
}

// AcknowledgeConflict keeps the fact a Conflict disagreed with, and ends the Conflict's claim on Needs
// attention. Acknowledging a delivery that is not an unacknowledged Conflict changes nothing.
func (m *OrderHooks) AcknowledgeConflict(ctx context.Context, s *ent.Scoped, eventID int64) error {
	userID, err := events.UserOf(s.Actor())
	if err != nil {
		return err
	}
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, pub events.Publisher) error {
		ts := l.Scope()
		account, event, err := m.settleable(ctx, ts, eventID)
		if err != nil || event.ProcessingState != storeorderprocessing.Conflict {
			return err
		}
		now := m.now()
		err = lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
			u := ts.StoreOrderEvent().Update().
				Where(storeorderevent.ID(eventID), storeorderevent.ConflictAcknowledgedAtIsNil()).
				SetConflictAcknowledgedAt(now).SetSettledAt(now)
			if userID != 0 {
				u.SetConflictAcknowledgedBy(userID)
			}
			count, err := u.Save(ctx)
			return count == 1, err
		})
		if errors.Is(err, lifecycle.ErrInvalidTransition) {
			return nil
		}
		if err != nil {
			return err
		}
		return m.auditSettled(ctx, pub, ts, account, eventID, events.ActionConnectionOrderEventAcknowledge)
	})
}

// settleable reads a delivery by its own id, as a retry does, with the Connection it belongs to.
func (m *OrderHooks) settleable(ctx context.Context, ts *ent.Scoped, eventID int64) (connections.OrderImportConnection, *ent.StoreOrderEvent, error) {
	event, err := ts.StoreOrderEvent().Query().Where(storeorderevent.ID(eventID)).Only(ctx)
	if ent.IsNotFound(err) {
		return connections.OrderImportConnection{}, nil, errOrderEventNotFound
	}
	if err != nil {
		return connections.OrderImportConnection{}, nil, err
	}
	account, err := m.connections.OrderImport(ctx, ts, event.ConnectionID)
	return account, event, err
}

func (m *OrderHooks) auditSettled(ctx context.Context, pub events.Publisher, ts *ent.Scoped, account connections.OrderImportConnection, eventID int64, action string) error {
	return events.RecordAudit(ctx, pub, &events.AuditEntry{
		WorkspaceID: ts.WorkspaceID(), Actor: ts.Actor(), Action: action,
		TargetType: connection.Label, TargetID: strconv.FormatInt(account.Row.ID, 10), TargetName: account.Row.Name,
		Diff: map[string]any{"eventId": strconv.FormatInt(eventID, 10)},
	})
}

// ProcessEvent commits the order intake and inbox outcome together. An exhausted job keeps its
// normalized fact so a Member can requeue it after correcting the failure.
func (m *OrderHooks) ProcessEvent(ctx context.Context, s *ent.Scoped, eventID int64, exhausted bool) error {
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		event, err := ts.StoreOrderEvent().Query().Where(storeorderevent.ID(eventID),
			storeorderevent.ProcessingStateEQ(storeorderprocessing.Pending)).Only(ctx)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		account, err := m.connections.OrderImport(ctx, ts, event.ConnectionID)
		if errors.Is(err, connections.ErrNotFound) {
			return moveOrderEvent(ctx, ts, eventID, event.ProcessingState, storeorderprocessing.Invalid, m.now())
		}
		if err != nil {
			return err
		}
		row := account.Row
		if row.Paused {
			// The event stays waiting: resuming the Connection queues it again.
			return nil
		}
		var order v1.Order
		state := storeorderprocessing.Invalid
		if proto.Unmarshal(event.NormalizedOrder, &order) == nil {
			state, err = m.recordOrder(ctx, ts, row, &order)
			if err != nil {
				return err
			}
		}
		return moveOrderEvent(ctx, ts, eventID, event.ProcessingState, state, m.now())
	})
	if err == nil {
		return nil
	}
	if exhausted {
		recovery, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		markErr := moveOrderEvent(recovery, s, eventID, storeorderprocessing.Pending, storeorderprocessing.Failed, m.now())
		if errors.Is(markErr, lifecycle.ErrInvalidTransition) {
			return nil
		}
		if markErr != nil {
			// Keep the job until it can record an outcome the Member can recover.
			return river.JobSnooze(time.Minute)
		}
	}
	// River retains worker errors. Only the stable message belongs in that history.
	return errStoreOrderPending
}

var errStoreOrderPending = errors.New("store order processing could not finish")

func (m *OrderHooks) recordOrder(ctx context.Context, ts *ent.Scoped, row *ent.Connection, order *v1.Order) (storeorderprocessing.State, error) {
	if row.ExternalAccount == nil {
		return storeorderprocessing.Invalid, nil
	}
	err := m.recording.RecordProviderOrderIn(ctx, ts, eventrecording.ProviderOrder{
		Origin: orderorigin.Origin{System: string(row.ProviderID), Store: *row.ExternalAccount}, Order: order,
	})
	switch {
	case err == nil:
		return storeorderprocessing.Applied, nil
	case errors.Is(err, orders.ErrConflictingFact):
		return storeorderprocessing.Conflict, nil
	case errors.Is(err, events.ErrRejected):
		return storeorderprocessing.Invalid, nil
	default:
		return "", err
	}
}

// moveOrderEvent moves a delivery from before to next, and a move that settles it records at as when it settled.
func moveOrderEvent(ctx context.Context, s *ent.Scoped, id int64, before, next storeorderprocessing.State, at time.Time) error {
	machine := lifecycle.New(lifecycle.Storage[storeorderprocessing.State]{
		Read: func(context.Context) (storeorderprocessing.State, error) { return before, nil },
		Write: func(ctx context.Context, from, to storeorderprocessing.State) (bool, error) {
			update := s.StoreOrderEvent().Update().Where(storeorderevent.ID(id), storeorderevent.ProcessingStateEQ(from)).
				SetProcessingState(to)
			switch to {
			case storeorderprocessing.Applied, storeorderprocessing.Invalid, storeorderprocessing.Discarded:
				// A delivery in one of these states has settled; a Conflict settles once a Member acknowledges it.
				update.ClearNormalizedOrder().ClearCustomerEmailHash().SetSettledAt(at)
			case storeorderprocessing.Conflict:
				update.ClearNormalizedOrder().ClearCustomerEmailHash()
			case storeorderprocessing.Pending, storeorderprocessing.Failed:
			}
			count, err := update.Save(ctx)
			return count == 1, err
		},
	})
	machine.Configure(storeorderprocessing.Pending).
		Permit(storeorderprocessing.Applied, storeorderprocessing.Applied).
		Permit(storeorderprocessing.Conflict, storeorderprocessing.Conflict).
		Permit(storeorderprocessing.Invalid, storeorderprocessing.Invalid).
		Permit(storeorderprocessing.Failed, storeorderprocessing.Failed)
	machine.Configure(storeorderprocessing.Failed).
		Permit(storeorderprocessing.Pending, storeorderprocessing.Pending).
		Permit(storeorderprocessing.Discarded, storeorderprocessing.Discarded)
	return machine.FireCtx(ctx, next)
}
