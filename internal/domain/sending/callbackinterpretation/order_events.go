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
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/ordersubscription"
)

const orderEventAttempts = 5

var errOrderEventNotFound = validation.NotFound("store order event not found", i18n.ErrorsNotFound)

var _ = db.Declare(
	db.Fault("storeorderevent_workspace_id_connection_id_delivery_key", "callback intake inserts ON CONFLICT DO NOTHING for a delivery key"),
	db.Fault("store_order_events_connections_store_order_events", "callback intake holds the Workspace lock and verifies the Connection before writing an event"),
)

type ProcessStoreOrderArgs struct {
	jobkind.Workspace

	EventID int64 `json:"event_id"`
}

func (ProcessStoreOrderArgs) Kind() string { return "store_order_event_process" }

func (ProcessStoreOrderArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: orderEventAttempts}
}

func (m *OrderHooks) accept(ctx context.Context, row *ent.Connection, eventID string, order *v1.Order) error {
	body, err := proto.MarshalOptions{Deterministic: true}.Marshal(order)
	if err != nil {
		return inboundfacts.ErrUnreadable
	}
	// The header is not covered by Shopify's body signature. Without it the normalized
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
		if current.Paused {
			return nil
		}
		if current.OrderSubscriptionState != ordersubscription.Active {
			return inboundfacts.ErrUnavailable
		}
		id, err := ts.StoreOrderEvent().Create().SetConnectionID(row.ID).SetDeliveryKey(key).
			SetNormalizedOrder(body).SetProcessingState(storeorderevent.ProcessingStatePending).
			OnConflictColumns(storeorderevent.FieldWorkspaceID, storeorderevent.FieldConnectionID, storeorderevent.FieldDeliveryKey).
			DoNothing().ID(ctx)
		inserted, err := db.Inserted(err)
		if err != nil || !inserted {
			return err
		}
		return queueOrderEvent(ctx, q, ts.WorkspaceID(), id)
	})
}

func queueOrderEvent(ctx context.Context, q events.Enqueuer, workspaceID, eventID int64) error {
	return q.Enqueue(ctx, ProcessStoreOrderArgs{WorkspaceID: workspaceID, EventID: eventID}, nil)
}

type StoreOrderEventHistory struct {
	Items      []*ent.StoreOrderEvent
	NextBefore int64
}

// EventHistory reads a page of delivery metadata for the scoped Connection.
func (m *OrderHooks) EventHistory(ctx context.Context, s *ent.Scoped, id, before int64) (StoreOrderEventHistory, error) {
	if _, err := m.connections.OrderImport(ctx, s, id); err != nil {
		return StoreOrderEventHistory{}, err
	}
	const pageSize = 50
	query := s.StoreOrderEvent().Query().Where(storeorderevent.ConnectionID(id))
	if before > 0 {
		query.Where(storeorderevent.IDLT(before))
	}
	page := StoreOrderEventHistory{Items: []*ent.StoreOrderEvent{}}
	err := query.Order(ent.Desc(storeorderevent.FieldID)).Limit(pageSize+1).
		Select(storeorderevent.FieldID, storeorderevent.FieldProcessingState, storeorderevent.FieldCreatedAt).Scan(ctx, &page.Items)
	if len(page.Items) > pageSize {
		page.Items = page.Items[:pageSize]
		page.NextBefore = page.Items[pageSize-1].ID
	}
	return page, err
}

func (m *OrderHooks) RetryEvent(ctx context.Context, s *ent.Scoped, id, eventID int64) error {
	return m.bus.WithinWorkspaceLockEnqueueTx(ctx, s, func(l *ent.WorkspaceLocked, pub events.Publisher, q events.Enqueuer) error {
		ts := l.Scope()
		account, err := m.connections.OrderImport(ctx, ts, id)
		if err != nil {
			return err
		}
		event, err := ts.StoreOrderEvent().Query().Where(storeorderevent.ConnectionID(id), storeorderevent.ID(eventID)).Only(ctx)
		if ent.IsNotFound(err) {
			return errOrderEventNotFound
		}
		if err != nil || event.ProcessingState != storeorderevent.ProcessingStateFailed {
			return err
		}
		if err := moveOrderEvent(ctx, ts, eventID, event.ProcessingState, storeorderevent.ProcessingStatePending); err != nil {
			return err
		}
		if err := queueOrderEvent(ctx, q, ts.WorkspaceID(), event.ID); err != nil {
			return err
		}
		return events.RecordAudit(ctx, pub, &events.AuditEntry{
			WorkspaceID: ts.WorkspaceID(), Actor: ts.Actor(), Action: events.ActionConnectionOrderEventRetry,
			TargetType: connection.Label, TargetID: strconv.FormatInt(id, 10), TargetName: account.Row.Name,
			Diff: map[string]any{"eventId": strconv.FormatInt(eventID, 10)},
		})
	})
}

// ProcessEvent commits the order intake and inbox outcome together. An exhausted job keeps its
// normalized fact so a Member can requeue it after correcting the failure.
func (m *OrderHooks) ProcessEvent(ctx context.Context, s *ent.Scoped, eventID int64, exhausted bool) error {
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		event, err := ts.StoreOrderEvent().Query().Where(storeorderevent.ID(eventID),
			storeorderevent.ProcessingStateEQ(storeorderevent.ProcessingStatePending)).Only(ctx)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		account, err := m.connections.OrderImport(ctx, ts, event.ConnectionID)
		if errors.Is(err, connections.ErrNotFound) {
			return moveOrderEvent(ctx, ts, eventID, event.ProcessingState, storeorderevent.ProcessingStateInvalid)
		}
		if err != nil {
			return err
		}
		row := account.Row
		if row.Paused {
			return errStoreOrderPending
		}
		var order v1.Order
		state := storeorderevent.ProcessingStateInvalid
		if proto.Unmarshal(event.NormalizedOrder, &order) == nil {
			state, err = m.recordOrder(ctx, ts, row, &order)
			if err != nil {
				return err
			}
		}
		return moveOrderEvent(ctx, ts, eventID, event.ProcessingState, state)
	})
	if err == nil {
		return nil
	}
	if exhausted {
		recovery, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		markErr := moveOrderEvent(recovery, s, eventID, storeorderevent.ProcessingStatePending, storeorderevent.ProcessingStateFailed)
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

func (m *OrderHooks) recordOrder(ctx context.Context, ts *ent.Scoped, row *ent.Connection, order *v1.Order) (storeorderevent.ProcessingState, error) {
	if row.ExternalAccount == nil {
		return storeorderevent.ProcessingStateInvalid, nil
	}
	err := m.recording.RecordProviderOrderIn(ctx, ts, eventrecording.ProviderOrder{
		Origin: orderorigin.Origin{System: string(row.ProviderID), Store: *row.ExternalAccount}, Order: order,
	})
	switch {
	case err == nil:
		return storeorderevent.ProcessingStateApplied, nil
	case errors.Is(err, orders.ErrConflictingFact):
		return storeorderevent.ProcessingStateConflict, m.connections.NoteOrderConflictIn(ctx, ts, row.ID, m.now())
	case errors.Is(err, events.ErrRejected):
		return storeorderevent.ProcessingStateInvalid, nil
	default:
		return "", err
	}
}

func moveOrderEvent(ctx context.Context, s *ent.Scoped, id int64, before, next storeorderevent.ProcessingState) error {
	machine := lifecycle.New(lifecycle.Storage[storeorderevent.ProcessingState]{
		Read: func(context.Context) (storeorderevent.ProcessingState, error) { return before, nil },
		Write: func(ctx context.Context, from, to storeorderevent.ProcessingState) (bool, error) {
			update := s.StoreOrderEvent().Update().Where(storeorderevent.ID(id), storeorderevent.ProcessingStateEQ(from)).
				SetProcessingState(to)
			switch to {
			case storeorderevent.ProcessingStateApplied, storeorderevent.ProcessingStateConflict, storeorderevent.ProcessingStateInvalid:
				update.ClearNormalizedOrder()
			case storeorderevent.ProcessingStatePending, storeorderevent.ProcessingStateFailed:
			}
			count, err := update.Save(ctx)
			return count == 1, err
		},
	})
	machine.Configure(storeorderevent.ProcessingStatePending).
		Permit(storeorderevent.ProcessingStateApplied, storeorderevent.ProcessingStateApplied).
		Permit(storeorderevent.ProcessingStateConflict, storeorderevent.ProcessingStateConflict).
		Permit(storeorderevent.ProcessingStateInvalid, storeorderevent.ProcessingStateInvalid).
		Permit(storeorderevent.ProcessingStateFailed, storeorderevent.ProcessingStateFailed)
	machine.Configure(storeorderevent.ProcessingStateFailed).
		Permit(storeorderevent.ProcessingStatePending, storeorderevent.ProcessingStatePending)
	return machine.FireCtx(ctx, next)
}
