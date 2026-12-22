package callbackinterpretation

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/qmuntal/stateless"
	"github.com/riverqueue/river"
	"google.golang.org/protobuf/proto"

	providerexec "github.com/getsphericon/integrations"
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
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/storeorderprocessing"
)

var errDeliveryNotFound = validation.NotFound("store order delivery not found", i18n.ErrorsNotFound)

// ErrDeliveryNotFailed is the refusal the processing_state table names for a retry of a delivery that is not failed.
var ErrDeliveryNotFailed = validation.Conflict("store order delivery is not failed", i18n.ErrorsStoreOrderDeliveryNotFailed)

var _ = db.Declare(
	db.Fault("storeorderevent_workspace_id_connection_id_delivery_key", "callback intake inserts ON CONFLICT DO NOTHING for a delivery key"),
	db.Fault("store_order_events_connections_store_order_events", "callback intake holds the Workspace lock and verifies the Connection before writing an event"),
)

func (m *OrderHooks) accept(ctx context.Context, row *ent.Connection, delivery *v1.BusinessEvents, receivingKey string, allowOrder bool) error {
	operations := delivery.GetOperations()
	reference := delivery.GetNotificationReference()
	if len(operations) > providerexec.MaxEventSourceOperations || len(delivery.GetDeliveryId()) > 512 ||
		(reference == nil && len(operations) == 0) || (reference != nil && len(operations) != 0) {
		return inboundfacts.ErrUnreadable
	}
	if reference != nil {
		if err := m.checkNotificationReference(ctx, row, reference); err != nil {
			return err
		}
	}
	hasOrder := allowOrder && slices.ContainsFunc(operations, func(op *v1.EventSourceResult) bool { return op.GetOrder() != nil })
	if strings.TrimSpace(delivery.GetDeliveryId()) == "" && !hasOrder {
		return inboundfacts.ErrUnreadable
	}
	body, err := proto.MarshalOptions{Deterministic: true}.Marshal(delivery)
	if err != nil || len(body) > inboundfacts.MaxBodyBytes {
		return inboundfacts.ErrUnreadable
	}
	key := deliveryKey(receivingKey, delivery, body, hasOrder, allowOrder)
	scope := events.Ingest(m.client.Scoped(row.WorkspaceID))
	return m.bus.WithinWorkspaceLockEnqueueTx(ctx, scope, func(l *ent.WorkspaceLocked, _ events.Publisher, q events.Enqueuer) error {
		ts := l.Scope()
		query := ts.Connection().Query().Where(connection.ID(row.ID), connection.HasWorkspaceWith(workspaces.Live()))
		if row.ReceptionVerificationEncrypted == "" {
			query.Where(connection.ReceptionVerificationEncryptedIsNil())
		} else {
			query.Where(connection.ReceptionVerificationEncryptedEQ(row.ReceptionVerificationEncrypted))
		}
		if row.ExternalAccount != nil {
			query.Where(connection.ExternalAccountEQ(*row.ExternalAccount))
		} else if row.ProviderAccountID != "" {
			query.Where(connection.ProviderAccountIDEQ(row.ProviderAccountID))
		}
		if receivingKey == row.ReceptionKey {
			query.Where(connection.ReceptionKeyEQ(row.ReceptionKey))
		}
		current, err := query.Only(ctx)
		if ent.IsNotFound(err) {
			return ErrNoHook
		}
		if err != nil {
			return err
		}
		if receivingKey != row.ReceptionKey {
			address, err := m.connections.TopicCallbackAddress(ctx, ts, current, receivingKey)
			if err != nil {
				return err
			}
			if address == "" {
				return ErrNoHook
			}
		}
		// A paused Connection acknowledges a verified delivery and keeps it waiting. Resuming queues it.
		create := ts.StoreOrderEvent().Create().SetConnectionID(row.ID).SetDeliveryKey(key).
			SetNormalizedDelivery(body).SetOperations(businessOperations(operations, allowOrder)).SetProcessingState(storeorderprocessing.Pending)
		if customers := orderCustomerDigests(ts.WorkspaceID(), operations); len(customers) != 0 {
			create.SetCustomerEmailHashes(customers)
		}
		id, err := create.OnConflictColumns(storeorderevent.FieldWorkspaceID, storeorderevent.FieldConnectionID, storeorderevent.FieldDeliveryKey).
			DoNothing().ID(ctx)
		inserted, err := db.Inserted(err)
		if err != nil || !inserted || current.Paused {
			return err
		}
		return q.Enqueue(ctx, connections.ProcessStoreOrderArgs{WorkspaceID: ts.WorkspaceID(), EventID: id}, nil)
	})
}

// EventHistory reads one page of delivery metadata of the scoped Connection by number, newest
// first by id, with the total counted for this Connection (ADR 0342). It selects the metadata
// only, never the stored order, which pagination.List cannot do. An unknown Connection is the
// Connections module's not found.
func (m *OrderHooks) EventHistory(ctx context.Context, s *ent.Scoped, connectionID int64, p pagination.Params) (pagination.Page[*ent.StoreOrderEvent], error) {
	if _, err := m.connections.Get(ctx, s, connectionID); err != nil {
		return pagination.Page[*ent.StoreOrderEvent]{}, err
	}
	query := func() *ent.StoreOrderEventQuery {
		return s.StoreOrderEvent().Query().Where(storeorderevent.ConnectionID(connectionID))
	}
	total, err := query().Count(ctx)
	if err != nil {
		return pagination.Page[*ent.StoreOrderEvent]{}, err
	}
	rows, err := query().Order(ent.Desc(storeorderevent.FieldID)).Limit(p.PageSize).Offset(p.Offset()).
		Select(deliveryMetadata...).All(ctx)
	if err != nil {
		return pagination.Page[*ent.StoreOrderEvent]{}, err
	}
	if rows == nil {
		rows = []*ent.StoreOrderEvent{}
	}
	return pagination.Page[*ent.StoreOrderEvent]{
		Items: rows, Page: p.Page, PageSize: p.PageSize, TotalItems: total, TotalPages: pagination.TotalPages(total, p.PageSize),
	}, nil
}

// deliveryMetadata is what a delivery is read with: its metadata and operations, never the stored order.
var deliveryMetadata = []string{
	storeorderevent.FieldID, storeorderevent.FieldDeliveryKey, storeorderevent.FieldProcessingState, storeorderevent.FieldOperations,
	storeorderevent.FieldCreatedAt, storeorderevent.FieldConflictAcknowledgedAt, storeorderevent.FieldConflictAcknowledgedBy,
}

// ReadDelivery reads one delivery of the scope's Workspace, with its operations, by its own id.
func (m *OrderHooks) ReadDelivery(ctx context.Context, s *ent.Scoped, deliveryID int64) (*ent.StoreOrderEvent, error) {
	return readDelivery(ctx, s, deliveryID)
}

func readDelivery(ctx context.Context, s *ent.Scoped, deliveryID int64) (*ent.StoreOrderEvent, error) {
	delivery, err := s.StoreOrderEvent().Query().Where(storeorderevent.ID(deliveryID)).Select(deliveryMetadata...).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, errDeliveryNotFound
	}
	return delivery, err
}

// RetryDelivery requeues a failed delivery and returns it as it stands after the retry. The
// processing_state table refuses a delivery that is not failed with ErrDeliveryNotFailed, on every
// surface.
func (m *OrderHooks) RetryDelivery(ctx context.Context, s *ent.Scoped, deliveryID int64) (*ent.StoreOrderEvent, error) {
	var retried *ent.StoreOrderEvent
	err := m.bus.WithinWorkspaceLockEnqueueTx(ctx, s, func(l *ent.WorkspaceLocked, pub events.Publisher, q events.Enqueuer) error {
		ts := l.Scope()
		delivery, err := ts.StoreOrderEvent().Query().Where(storeorderevent.ID(deliveryID)).Only(ctx)
		if ent.IsNotFound(err) {
			return errDeliveryNotFound
		}
		if err != nil {
			return err
		}
		id := delivery.ConnectionID
		account, err := m.connections.Get(ctx, ts, id)
		if err != nil {
			return err
		}
		// The table decides before the operations are rewritten; the write that follows is conditional on the state read.
		if _, err := lifecycle.Decide(ctx, func(write lifecycle.Write[storeorderprocessing.State]) *stateless.StateMachine {
			return orderEventMachine(delivery.ProcessingState, lifecycle.Storage[storeorderprocessing.State]{Write: write})
		}, storeorderprocessing.Pending); err != nil {
			return err
		}
		if position := storeorderprocessing.Next(delivery.Operations); position >= 0 {
			delivery.Operations[position].Outcome = storeorderprocessing.OperationPending
			if err := ts.StoreOrderEvent().UpdateOneID(deliveryID).SetOperations(delivery.Operations).Exec(ctx); err != nil {
				return err
			}
		}
		if err := m.moveOrderEvent(ctx, ts, deliveryID, delivery.ProcessingState, storeorderprocessing.Pending); err != nil {
			return err
		}
		if err := q.Enqueue(ctx, connections.ProcessStoreOrderArgs{WorkspaceID: ts.WorkspaceID(), EventID: delivery.ID}, nil); err != nil {
			return err
		}
		if err := events.RecordAudit(ctx, pub, &events.AuditEntry{
			WorkspaceID: ts.WorkspaceID(), Actor: ts.Actor(), Action: events.ActionConnectionOrderEventRetry,
			TargetType: connection.Label, TargetID: strconv.FormatInt(id, 10), TargetName: account.Name,
			Diff: map[string]any{"eventId": strconv.FormatInt(deliveryID, 10)},
		}); err != nil {
			return err
		}
		retried, err = readDelivery(ctx, ts, deliveryID)
		return err
	})
	return retried, err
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
		for position, operation := range event.Operations {
			if operation.Outcome == storeorderprocessing.OperationPending || operation.Outcome == storeorderprocessing.OperationFailed {
				event.Operations[position].Outcome = storeorderprocessing.OperationDiscarded
			}
		}
		if err := ts.StoreOrderEvent().UpdateOneID(eventID).SetOperations(event.Operations).Exec(ctx); err != nil {
			return err
		}
		if err := m.moveOrderEvent(ctx, ts, eventID, event.ProcessingState, storeorderprocessing.Discarded); err != nil {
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
func (m *OrderHooks) settleable(ctx context.Context, ts *ent.Scoped, eventID int64) (*ent.Connection, *ent.StoreOrderEvent, error) {
	event, err := ts.StoreOrderEvent().Query().Where(storeorderevent.ID(eventID)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil, errDeliveryNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	account, err := m.connections.Get(ctx, ts, event.ConnectionID)
	return account, event, err
}

func (m *OrderHooks) auditSettled(ctx context.Context, pub events.Publisher, ts *ent.Scoped, account *ent.Connection, eventID int64, action string) error {
	return events.RecordAudit(ctx, pub, &events.AuditEntry{
		WorkspaceID: ts.WorkspaceID(), Actor: ts.Actor(), Action: action,
		TargetType: connection.Label, TargetID: strconv.FormatInt(account.ID, 10), TargetName: account.Name,
		Diff: map[string]any{"eventId": strconv.FormatInt(eventID, 10)},
	})
}

// ProcessEvent commits each operation and its progress together. After a temporary failure
// the next worker resumes the incomplete suffix, including any accepted Identify context.
func (m *OrderHooks) ProcessEvent(ctx context.Context, s *ent.Scoped, eventID int64, exhausted bool) error {
	for {
		more, position, err := m.processOperation(ctx, s, eventID)
		if errors.Is(err, errUnresolvedNotification) {
			position = unresolvedPosition
			more, err = m.resolveBusinessDelivery(ctx, s, eventID)
		}
		if wait, held := providerexecutor.Postponed(err); held {
			// The account was not read for now: no attempt is spent, and none is the last (ADR 0351).
			return river.JobSnooze(wait)
		}
		if err != nil {
			if exhausted {
				recovery, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
				markErr := m.markBusinessDeliveryFailed(recovery, s, eventID, position)
				cancel()
				if markErr != nil {
					// Keep the job until it can record an outcome the Member can recover.
					return river.JobSnooze(time.Minute)
				}
			}
			// River retains worker errors. Only the stable message belongs in that history.
			return errStoreOrderPending
		}
		if !more {
			return nil
		}
	}
}

func (m *OrderHooks) processOperation(ctx context.Context, s *ent.Scoped, eventID int64) (more bool, position int, err error) {
	position = -1
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		event, err := pendingBusinessDelivery(ctx, ts, eventID)
		if err != nil || event == nil {
			return err
		}
		row, err := m.connections.BusinessEventConnection(ctx, ts, event.ConnectionID)
		if errors.Is(err, connections.ErrNotFound) {
			return m.moveOrderEvent(ctx, ts, eventID, event.ProcessingState, storeorderprocessing.Invalid)
		}
		if err != nil || row.Paused {
			// A paused delivery stays waiting: resuming the Connection queues it again.
			return err
		}
		var delivery v1.BusinessEvents
		if proto.Unmarshal(event.NormalizedDelivery, &delivery) != nil || len(delivery.GetOperations()) != len(event.Operations) {
			return m.moveOrderEvent(ctx, ts, eventID, event.ProcessingState, storeorderprocessing.Invalid)
		}
		if delivery.GetNotificationReference() != nil {
			return errUnresolvedNotification
		}
		position = storeorderprocessing.Next(event.Operations)
		if position >= 0 {
			outcome, identified, err := m.recordBusinessOperation(ctx, ts, row, event, position, delivery.GetOperations())
			if err != nil {
				return err
			}
			event.Operations[position].Outcome = outcome
			update := ts.StoreOrderEvent().UpdateOneID(eventID).SetOperations(event.Operations)
			if identified == 0 {
				update.ClearIdentifiedContact()
			} else {
				update.SetIdentifiedContact(identified)
			}
			if err := update.Exec(ctx); err != nil {
				return err
			}
			more = storeorderprocessing.Next(event.Operations) >= 0
		}
		if more {
			return nil
		}
		return m.moveOrderEvent(ctx, ts, eventID, event.ProcessingState, storeorderprocessing.Outcome(event.Operations))
	})
	return more, position, err
}

func pendingBusinessDelivery(ctx context.Context, s *ent.Scoped, id int64) (*ent.StoreOrderEvent, error) {
	event, err := s.StoreOrderEvent().Query().Where(storeorderevent.ID(id),
		storeorderevent.ProcessingStateEQ(storeorderprocessing.Pending)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return event, err
}

func (m *OrderHooks) markBusinessDeliveryFailed(ctx context.Context, s *ent.Scoped, eventID int64, attemptedPosition int) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		event, err := pendingBusinessDelivery(ctx, ts, eventID)
		if err != nil || event == nil {
			return err
		}
		position := storeorderprocessing.Next(event.Operations)
		if (attemptedPosition >= 0 && position != attemptedPosition) ||
			(attemptedPosition == unresolvedPosition && len(event.Operations) != 0) {
			// Another worker committed the operation after this attempt failed.
			return nil
		}
		if position >= 0 {
			event.Operations[position].Outcome = storeorderprocessing.OperationFailed
			if err := ts.StoreOrderEvent().UpdateOneID(eventID).SetOperations(event.Operations).Exec(ctx); err != nil {
				return err
			}
		}
		return m.moveOrderEvent(ctx, ts, eventID, event.ProcessingState, storeorderprocessing.Failed)
	})
}

var errStoreOrderPending = errors.New("store order processing could not finish")

func (m *OrderHooks) recordOrder(ctx context.Context, ts *ent.Scoped, row *ent.Connection, in eventrecording.BusinessEvent) (storeorderprocessing.State, error) {
	account := connections.StableAccountID(row)
	if account == "" {
		return storeorderprocessing.Invalid, nil
	}
	worked, err := m.recording.RecordProviderOrderIn(ctx, ts, eventrecording.ProviderOrder{
		Origin: orderorigin.Origin{System: string(row.ProviderID), Store: account}, Order: in.Operation.GetOrder(), Delivery: in,
	})
	switch {
	case err == nil && !worked:
		return storeorderprocessing.Ignored, nil
	case err == nil:
		return storeorderprocessing.Applied, nil
	case errors.Is(err, orders.ErrConflictingFact):
		return storeorderprocessing.Conflict, nil
	case errors.Is(err, events.ErrRejected), validation.IsRefusal(err):
		return storeorderprocessing.Invalid, nil
	default:
		return "", err
	}
}

func (m *OrderHooks) moveOrderEvent(ctx context.Context, s *ent.Scoped, id int64, before, next storeorderprocessing.State) error {
	return orderEventMachine(before, lifecycle.Storage[storeorderprocessing.State]{
		Write: func(ctx context.Context, from, to storeorderprocessing.State) (bool, error) {
			update := s.StoreOrderEvent().Update().Where(storeorderevent.ID(id), storeorderevent.ProcessingStateEQ(from)).
				SetProcessingState(to)
			switch to {
			case storeorderprocessing.Applied, storeorderprocessing.Invalid, storeorderprocessing.Ignored, storeorderprocessing.Discarded:
				update.ClearNormalizedDelivery().ClearIdentifiedContact().ClearCustomerEmailHashes().SetSettledAt(m.now())
			case storeorderprocessing.Conflict:
				update.ClearNormalizedDelivery().ClearIdentifiedContact().ClearCustomerEmailHashes()
			case storeorderprocessing.Pending, storeorderprocessing.Failed:
			}
			count, err := update.Save(ctx)
			return count == 1, err
		},
	}).FireCtx(ctx, next)
}

// orderEventMachine is the table of legal moves of the processing_state of a delivery that stands in
// before, over the write of storage (its Read is not called). A move is fired by the state it
// goes to. Only a failed delivery goes back to pending, a retry: every other state refuses it with
// ErrDeliveryNotFailed (ADR 0208). Fire it once.
func orderEventMachine(before storeorderprocessing.State, storage lifecycle.Storage[storeorderprocessing.State]) *stateless.StateMachine {
	machine, _ := lifecycle.Loaded(before, storage.Write)
	refuse := lifecycle.Refusing(machine)
	machine.Configure(storeorderprocessing.Pending).
		Permit(storeorderprocessing.Applied, storeorderprocessing.Applied).
		Permit(storeorderprocessing.Conflict, storeorderprocessing.Conflict).
		Permit(storeorderprocessing.Invalid, storeorderprocessing.Invalid).
		Permit(storeorderprocessing.Ignored, storeorderprocessing.Ignored).
		Permit(storeorderprocessing.Failed, storeorderprocessing.Failed).
		Ignore(storeorderprocessing.Pending, refuse.Refuse(ErrDeliveryNotFailed))
	machine.Configure(storeorderprocessing.Failed).
		Permit(storeorderprocessing.Pending, storeorderprocessing.Pending).
		Permit(storeorderprocessing.Discarded, storeorderprocessing.Discarded)
	for _, settled := range []storeorderprocessing.State{
		storeorderprocessing.Applied, storeorderprocessing.Conflict, storeorderprocessing.Invalid,
		storeorderprocessing.Ignored, storeorderprocessing.Discarded,
	} {
		machine.Configure(settled).Ignore(storeorderprocessing.Pending, refuse.Refuse(ErrDeliveryNotFailed))
	}
	return machine
}

// DeliveryKind is a safe label for an inbox delivery. The key itself remains private.
func DeliveryKind(event *ent.StoreOrderEvent) string {
	if strings.HasPrefix(event.DeliveryKey, "paid:") {
		return "order.paid"
	}
	if isNotification(event.DeliveryKey) {
		return "notification_reference"
	}
	return "business_event"
}

func deliveryKey(receivingKey string, delivery *v1.BusinessEvents, body []byte, hasOrder, allowOrder bool) string {
	digest := sha256.New()
	_, _ = digest.Write([]byte(receivingKey))
	_, _ = digest.Write([]byte{0})
	_, _ = digest.Write([]byte(delivery.GetDeliveryId()))
	if hasOrder {
		// An order delivery ID may be unsigned. Changed facts still reach financial conflict detection.
		_, _ = digest.Write([]byte{0})
		_, _ = digest.Write(body)
	}
	key := hex.EncodeToString(digest.Sum(nil))
	switch {
	case hasOrder:
		key = "paid:" + key
	case delivery.GetNotificationReference() != nil && allowOrder:
		key = orderNotificationKey + key
	case delivery.GetNotificationReference() != nil:
		key = notificationKey + key
	}
	return key
}

func (m *OrderHooks) checkNotificationReference(ctx context.Context, row *ent.Connection, reference *v1.NotificationReference) error {
	if !providerexec.ValidNotificationReference(reference) {
		return inboundfacts.ErrUnreadable
	}
	declared, err := m.connections.ReceivesNotificationReferences(ctx, row.ProviderID)
	if err != nil {
		return inboundfacts.ErrUnavailable
	}
	if !declared {
		return inboundfacts.ErrUnreadable
	}
	return nil
}
