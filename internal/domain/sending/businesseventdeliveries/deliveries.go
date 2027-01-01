package businesseventdeliveries

import (
	"context"
	"errors"
	"strconv"

	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

var (
	errDeliveryNotFound   = validation.NotFound("Business event delivery not found", i18n.ErrorsNotFound)
	errConnectionNotFound = validation.NotFound("connection not found", i18n.ErrorsConnectionNotFound)
)

// ErrDeliveryNotFailed is the refusal the processing_state table names for a retry of a delivery that is not failed.
var ErrDeliveryNotFailed = validation.Conflict("Business event delivery is not failed", i18n.ErrorsBusinessEventDeliveryNotFailed)

// ErrSendLocked is a retry, or the resume of a Connection that kept deliveries, through an Agent
// connection without mcp:send: a delivery it processes can start an Automation that sends (ADR 0061).
var ErrSendLocked = validation.Denied("Business event delivery: processing it needs mcp:send", i18n.ErrorsBusinessEventDeliverySendLocked)

// EventHistory reads one page of delivery metadata of the scoped Connection by number, newest
// first by id, with the total counted for this Connection (ADR 0342). It selects the metadata
// only, never the stored order, which pagination.List cannot do. An unknown Connection is
// refused as not found.
func (m *Module) EventHistory(ctx context.Context, s *scoped.Scoped, connectionID int64, p pagination.Params) (pagination.Page[*ent.BusinessEventDelivery], error) {
	if _, err := connectionOf(ctx, s, connectionID); err != nil {
		return pagination.Page[*ent.BusinessEventDelivery]{}, err
	}
	query := func() *ent.BusinessEventDeliveryQuery {
		return s.BusinessEventDelivery().Query().Where(businesseventdelivery.ConnectionID(connectionID))
	}
	total, err := query().Count(ctx)
	if err != nil {
		return pagination.Page[*ent.BusinessEventDelivery]{}, err
	}
	rows, err := query().Order(ent.Desc(businesseventdelivery.FieldID)).Limit(p.PageSize).Offset(p.Offset()).
		Select(deliveryMetadata...).All(ctx)
	if err != nil {
		return pagination.Page[*ent.BusinessEventDelivery]{}, err
	}
	return pagination.NewPage(rows, p, total), nil
}

// deliveryMetadata is what a delivery is read with: its metadata and operations, never the stored order.
var deliveryMetadata = []string{
	businesseventdelivery.FieldID, businesseventdelivery.FieldDeliveryKey, businesseventdelivery.FieldProcessingState, businesseventdelivery.FieldOperations,
	businesseventdelivery.FieldCreatedAt, businesseventdelivery.FieldConflictAcknowledgedAt, businesseventdelivery.FieldConflictAcknowledgedBy,
}

// ReadDelivery reads one delivery of the scope's Workspace, with its operations, by its own id.
func (m *Module) ReadDelivery(ctx context.Context, s *scoped.Scoped, deliveryID int64) (*ent.BusinessEventDelivery, error) {
	delivery, err := s.BusinessEventDelivery().Query().Where(businesseventdelivery.ID(deliveryID)).Select(deliveryMetadata...).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, errDeliveryNotFound
	}
	return delivery, err
}

// RetryDelivery requeues a failed delivery and returns it as it stands after the retry. The
// processing_state table refuses a delivery that is not failed with ErrDeliveryNotFailed, on every
// surface, and an Agent connection without mcp:send is refused with ErrSendLocked.
func (m *Module) RetryDelivery(ctx context.Context, s *scoped.Scoped, deliveryID int64) (*ent.BusinessEventDelivery, error) {
	if events.IsSendLocked(ctx) {
		return nil, ErrSendLocked
	}
	var retried *ent.BusinessEventDelivery
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		account, delivery, err := m.settleable(ctx, ts, deliveryID)
		if err != nil {
			return err
		}
		// The table decides before the operations are rewritten; the write that follows is conditional on the state read.
		if _, err := lifecycle.Decide(ctx, func(write lifecycle.Write[businesseventprocessing.State]) *stateless.StateMachine {
			return processingMachine(delivery.ProcessingState, lifecycle.Storage[businesseventprocessing.State]{Write: write})
		}, businesseventprocessing.Pending); err != nil {
			return err
		}
		if position := businesseventprocessing.Next(delivery.Operations); position >= 0 {
			delivery.Operations[position].Outcome = businesseventprocessing.OperationPending
			if err := ts.BusinessEventDelivery().UpdateOneID(deliveryID).SetOperations(delivery.Operations).Exec(ctx); err != nil {
				return err
			}
		}
		if err := m.move(ctx, ts, delivery, businesseventprocessing.Pending); err != nil {
			return err
		}
		if err := m.bus.EnqueueIn(ctx, l, ProcessBusinessEventDeliveryArgs{WorkspaceID: ts.WorkspaceID(), EventID: delivery.ID}, nil); err != nil {
			return err
		}
		if err := m.auditSettled(ctx, ts, account, deliveryID, auditaction.ConnectionBusinessEventDeliveryRetry); err != nil {
			return err
		}
		retried, err = m.ReadDelivery(ctx, ts, deliveryID)
		return err
	})
	return retried, err
}

// DiscardEvent drops a failed delivery and its order data without applying it. A delivery that is not failed
// is left as it is, so a repeated request changes nothing.
func (m *Module) DiscardEvent(ctx context.Context, s *scoped.Scoped, eventID int64) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		account, event, err := m.settleable(ctx, ts, eventID)
		if err != nil || event.ProcessingState != businesseventprocessing.Failed {
			return err
		}
		if err := m.discardIn(ctx, ts, event); err != nil {
			return err
		}
		return m.auditSettled(ctx, ts, account, eventID, auditaction.ConnectionBusinessEventDeliveryDiscard)
	})
}

// AcknowledgeConflict keeps the fact a Conflict disagreed with, and ends the Conflict's claim on Needs
// attention. Acknowledging a delivery that is not an unacknowledged Conflict changes nothing.
func (m *Module) AcknowledgeConflict(ctx context.Context, s *scoped.Scoped, eventID int64) error {
	userID, err := events.UserOf(s.Actor())
	if err != nil {
		return err
	}
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		account, event, err := m.settleable(ctx, ts, eventID)
		if err != nil || event.ProcessingState != businesseventprocessing.Conflict {
			return err
		}
		err = m.acknowledgeIn(ctx, ts, eventID, userID)
		if errors.Is(err, lifecycle.ErrInvalidTransition) {
			return nil
		}
		if err != nil {
			return err
		}
		return m.auditSettled(ctx, ts, account, eventID, auditaction.ConnectionBusinessEventDeliveryAcknowledge)
	})
}

// SettleAllIn settles every unsettled delivery of a Connection, in the transaction that deletes it (ADR 0324):
// nothing else would end them. A waiting or failed one is discarded with its order, and a Conflict nobody
// acknowledged is settled with nobody named as having acknowledged it. The deliveries are locked in the order
// of their ids, as the processing and an Erasure take them, and read without their bodies.
func (m *Module) SettleAllIn(ctx context.Context, ts *scoped.Scoped, connectionID int64) error {
	deliveries, err := ts.BusinessEventDelivery().Query().
		Where(businesseventdelivery.ConnectionID(connectionID), businesseventdelivery.Or(discardable(), unacknowledged())).
		Order(ent.Asc(businesseventdelivery.FieldID)).ForUpdate().
		Select(businesseventdelivery.FieldID, businesseventdelivery.FieldProcessingState, businesseventdelivery.FieldOperations).All(ctx)
	if err != nil {
		return err
	}
	for _, delivery := range deliveries {
		switch delivery.ProcessingState {
		case businesseventprocessing.Pending, businesseventprocessing.Failed:
			err = m.discardIn(ctx, ts, delivery)
		case businesseventprocessing.Conflict:
			err = m.acknowledgeIn(ctx, ts, delivery.ID, 0)
		case businesseventprocessing.Applied, businesseventprocessing.Invalid, businesseventprocessing.Ignored,
			businesseventprocessing.Discarded:
			// Settled already, and not read above.
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// discardIn ends a delivery that waits or has failed without applying what is left of it.
func (m *Module) discardIn(ctx context.Context, ts *scoped.Scoped, delivery *ent.BusinessEventDelivery) error {
	for position, operation := range delivery.Operations {
		if operation.Unfinished() {
			delivery.Operations[position].Outcome = businesseventprocessing.OperationDiscarded
		}
	}
	// A Notification reference not resolved yet has no operation.
	if len(delivery.Operations) != 0 {
		if err := ts.BusinessEventDelivery().UpdateOneID(delivery.ID).SetOperations(delivery.Operations).Exec(ctx); err != nil {
			return err
		}
	}
	return m.move(ctx, ts, delivery, businesseventprocessing.Discarded)
}

// acknowledgeIn settles a Conflict, by the User userID or, for 0, by nobody. One acknowledged already is
// lifecycle.ErrInvalidTransition.
func (m *Module) acknowledgeIn(ctx context.Context, ts *scoped.Scoped, deliveryID, userID int64) error {
	now := m.now()
	return lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		u := ts.BusinessEventDelivery().Update().
			Where(businesseventdelivery.ID(deliveryID), businesseventdelivery.ConflictAcknowledgedAtIsNil()).
			SetConflictAcknowledgedAt(now).SetSettledAt(now)
		if userID != 0 {
			u.SetConflictAcknowledgedBy(userID)
		}
		count, err := u.Save(ctx)
		return count == 1, err
	})
}

// settleable reads a delivery by its own id, with the Connection it belongs to, and holds it to the end of
// the transaction: what an Erasure took from its operations meanwhile is not written back.
func (m *Module) settleable(ctx context.Context, ts *scoped.Scoped, eventID int64) (*ent.Connection, *ent.BusinessEventDelivery, error) {
	event, err := ts.BusinessEventDelivery().Query().Where(businesseventdelivery.ID(eventID)).ForUpdate().Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil, errDeliveryNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	account, err := connectionOf(ctx, ts, event.ConnectionID)
	return account, event, err
}

func (m *Module) auditSettled(ctx context.Context, ts *scoped.Scoped, account *ent.Connection, eventID int64, action auditaction.Action) error {
	return m.bus.RecordAuditIn(ctx, ts, &events.AuditEntry{
		WorkspaceID: ts.WorkspaceID(), Actor: ts.Actor(), Action: action,
		TargetType: connection.Label, TargetID: strconv.FormatInt(account.ID, 10), TargetName: account.Name,
		Diff: map[string]any{"eventId": strconv.FormatInt(eventID, 10)},
	})
}

// connectionOf reads the Connection the deliveries are of, which a Member's request may name wrongly.
func connectionOf(ctx context.Context, s *scoped.Scoped, id int64) (*ent.Connection, error) {
	row, err := s.Connection().Query().Where(connection.ID(id)).Select(connection.FieldID, connection.FieldName).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, errConnectionNotFound
	}
	return row, err
}
