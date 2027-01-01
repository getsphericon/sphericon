package businesseventintake

import (
	"context"
	"errors"
	"time"

	"google.golang.org/protobuf/proto"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
)

var errDeliveryPending = errors.New("delivery processing could not finish")

// ProcessEvent commits each operation and its progress together. After a temporary failure
// the next run resumes the incomplete suffix, including any accepted Identify context. A held
// or busy source waits, and a failure of the last attempt marks the delivery failed.
func (m *Module) ProcessEvent(ctx context.Context, s *scoped.Scoped, eventID int64, attempt jobrun.Attempt) jobrun.Outcome {
	for {
		more, position, err := m.processOperation(ctx, s, eventID)
		if errors.Is(err, errUnresolvedNotification) {
			position = businesseventdeliveries.UnresolvedPosition
			more, err = m.resolveBusinessDelivery(ctx, s, eventID)
		}
		if wait, held := providerexecutor.Postponed(err); held {
			// The account was not read for now: no attempt is spent, and none is the last (ADR 0351).
			return jobrun.Outcome{Err: err, Wait: wait}
		}
		if err != nil {
			if interrupted, cause := jobrun.Interrupted(ctx, errDeliveryPending); interrupted {
				return jobrun.Outcome{Err: cause}
			}
			if attempt.Last() {
				recovery, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
				markErr := m.deliveries.MarkFailed(recovery, s, eventID, position)
				cancel()
				if markErr != nil {
					// Keep the job until it can record an outcome the Member can recover.
					return jobrun.Outcome{Err: errors.Join(err, markErr), Wait: time.Minute}
				}
			}
			// The job runner retains a failed attempt's error. Only the stable message belongs in that history.
			return jobrun.Outcome{Err: errDeliveryPending}
		}
		if !more {
			return jobrun.Outcome{}
		}
	}
}

func (m *Module) processOperation(ctx context.Context, s *scoped.Scoped, eventID int64) (more bool, position int, err error) {
	position = -1
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		event, err := m.deliveries.HoldPendingIn(ctx, ts, eventID)
		if err != nil || event == nil {
			return err
		}
		row, err := m.connections.BusinessEventConnection(ctx, ts, event.ConnectionID)
		if errors.Is(err, connections.ErrNotFound) {
			return m.deliveries.SettleIn(ctx, ts, event, businesseventprocessing.Invalid)
		}
		if err != nil || row.Paused {
			// A paused delivery stays waiting: resuming the Connection queues it again.
			return err
		}
		var delivery v1.BusinessEvents
		if proto.Unmarshal(event.NormalizedDelivery, &delivery) != nil || len(delivery.GetOperations()) != len(event.Operations) {
			return m.deliveries.SettleIn(ctx, ts, event, businesseventprocessing.Invalid)
		}
		if len(delivery.GetNotificationReferences()) != 0 {
			return errUnresolvedNotification
		}
		position = businesseventprocessing.Next(event.Operations)
		if position >= 0 {
			done, err := m.recordBusinessOperation(ctx, ts, row, event, position, delivery.GetOperations())
			if err != nil {
				return err
			}
			event.Operations[position].Outcome = done.outcome
			event.Operations[position].LeftOut = done.leftOut
			if err := m.deliveries.SaveProgressIn(ctx, ts, event, done.identified); err != nil {
				return err
			}
			more = businesseventprocessing.Next(event.Operations) >= 0
		}
		if more {
			return nil
		}
		return m.deliveries.SettleIn(ctx, ts, event, businesseventprocessing.Outcome(event.Operations))
	})
	return more, position, err
}

func (m *Module) recordOrder(ctx context.Context, ts *scoped.Scoped, row *ent.Connection, in eventrecording.BusinessEvent) (attempted, error) {
	account := connections.StableAccountID(row)
	if account == "" {
		return attempted{outcome: businesseventprocessing.OperationRefused}, nil
	}
	record, err := m.recording.RecordProviderOrderIn(ctx, ts, eventrecording.ProviderOrder{
		Origin: orderorigin.Origin{System: string(row.ProviderID), Store: account}, Order: in.Operation.GetOrder(), Delivery: in,
	})
	switch {
	case err == nil && !record.Taken:
		return attempted{outcome: businesseventprocessing.OperationIgnored}, nil
	case err == nil:
		return attempted{outcome: businesseventprocessing.OperationAccepted, leftOut: record.LeftOut}, nil
	case errors.Is(err, orders.ErrConflictingFact):
		return attempted{outcome: businesseventprocessing.OperationConflict}, nil
	case errors.Is(err, events.ErrRejected), validation.IsRefusal(err):
		return attempted{outcome: businesseventprocessing.OperationRefused}, nil
	default:
		return attempted{}, err
	}
}
