// Package orderrecording records an order Event with the credit its Contact earned.
package orderrecording

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/lastclick"
)

type UseCase struct {
	bus      *events.Bus
	orders   *orders.Module
	messages *outboundmessages.Messages
}

func New(bus *events.Bus, o *orders.Module) *UseCase {
	return &UseCase{bus: bus, orders: o, messages: outboundmessages.NewMessages()}
}

// RecordInput is what RecordFromEvent records: the order Event, the row of the original Event a
// completion may recover its Contact from (SourceRowID, 0 for none), the attempt of the job that
// records it and Queue.
type RecordInput struct {
	SourceRowID int64
	Event       orders.OrderEvent
	Attempt     jobrun.Attempt
	// Queue queues the jobs that wait for the Order (ADR 0235), in the transaction it is handed.
	// recorded is false when the recording failed and no attempt follows.
	Queue func(ctx context.Context, s *ent.Scoped, q events.Enqueuer, recorded bool) error
}

// queueTimeout bounds the transaction that queues what waited for an Order that was not recorded.
const queueTimeout = 5 * time.Second

// RecordFromEvent reads one order Event into the Orders of the Workspace (ADR 0064) in one
// transaction the bus opens on the scope of the Workspace the orders worker builds from the raw
// client it alone holds (so this use case holds none), and applies the
// financial input independently of the analytical Event's lifetime. A completion may use the
// original Event row (in.SourceRowID) to recover the Contact for attribution. Erasure removes the
// personal row, in which case the Order still contributes anonymous revenue.
//
// in.Queue runs in the same transaction once the outcome is recorded, whatever it was (recorded,
// held, an identical repeat, a refused input), so its jobs exist iff the transaction commits. A
// recording that fails with no attempt left (jobrun.Attempt.Final, a refusal included) runs it in a
// transaction of its own, which outlives ctx; an interrupted one is no failure.
func (u *UseCase) RecordFromEvent(ctx context.Context, scope *ent.Scoped, in RecordInput) error {
	err := u.recordFromEvent(ctx, scope, in)
	if err == nil {
		return nil
	}
	interrupted, err := jobrun.Interrupted(ctx, err)
	if !interrupted && in.Attempt.Final(err) {
		u.queueUnrecorded(ctx, scope, in)
	}
	return err
}

// queueUnrecorded runs in.Queue for an Order that will not be recorded. A failure is logged, so the
// job ends with its own error; the jobs that waited are then lost.
func (u *UseCase) queueUnrecorded(ctx context.Context, scope *ent.Scoped, in RecordInput) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), queueTimeout)
	defer cancel()
	err := u.bus.WithinScopedEnqueueTx(ctx, scope, func(s *ent.Scoped, _ events.Publisher, q events.Enqueuer) error {
		return in.Queue(ctx, s, q, false)
	})
	if err != nil {
		slog.ErrorContext(ctx, "queue what waited for an order that was not recorded",
			"workspace_id", scope.WorkspaceID(), "event_id", in.Event.EventID, "error", err)
	}
}

func (u *UseCase) recordFromEvent(ctx context.Context, scope *ent.Scoped, in RecordInput) error {
	if err := u.Prepare(ctx, scope, in.Event); err != nil {
		return err
	}
	return u.bus.WithinScopedEnqueueTx(ctx, scope, func(s *ent.Scoped, _ events.Publisher, q events.Enqueuer) error {
		// One transaction at a time reads the order Events of a Workspace: an Order Completed that
		// creates an Order and an Event that finds it missing and is held would otherwise cross, and
		// the held one would wait for ever.
		if err := u.bus.LockIn(ctx, s, orders.LockKey(scope.WorkspaceID())); err != nil {
			return fmt.Errorf("lock the orders of the Workspace: %w", err)
		}
		if in.SourceRowID != 0 {
			// FOR SHARE orders the read with an Identify that stitches the Event: one that holds
			// the row commits first and the Contact is read, or it waits for this Order to commit
			// and finds it to attach (orders.AttachVisitorIn).
			source, err := s.Event().Query().Where(event.ID(in.SourceRowID)).Select(event.FieldContactID).ForShare().Only(ctx)
			switch {
			case ent.IsNotFound(err):
				// The Event was erased or pruned while the job waited.
			case err != nil:
				return fmt.Errorf("read the Contact of the order Event: %w", err)
			case source.ContactID != nil:
				in.Event.ContactID = *source.ContactID
			}
		}
		if err := u.Record(ctx, s, in.Event); err != nil {
			return err
		}
		return in.Queue(ctx, s, q, true)
	})
}

// Prepare does what commits on its own before the Event's transaction opens (the first Order
// Completed sets the Reporting currency), so the transaction never waits on a second one. It is
// safe to repeat: a redelivered Event prepares again.
func (u *UseCase) Prepare(ctx context.Context, s *ent.Scoped, in orders.OrderEvent) error {
	return u.orders.Prepare(ctx, s, in)
}

// HasCredit reports whether the recorded Order of the origin and the order_id has a credit
// (orders.Module.HasCredit).
func (u *UseCase) HasCredit(ctx context.Context, s *ent.Scoped, originKey, orderID string) (bool, error) {
	return u.orders.HasCredit(ctx, s, originKey, orderID)
}

// Record joins the caller's transaction so the clicked message stays locked until the Order commits.
func (u *UseCase) Record(ctx context.Context, s *ent.Scoped, in orders.OrderEvent) error {
	var credit *lastclick.Click
	if orders.CanAttribute(in) {
		since, err := u.orders.WindowStart(ctx, s, in.OccurredAt)
		if err != nil {
			return err
		}
		found, err := u.messages.LastClick(ctx, s, outboundmessages.LastClickInput{
			ContactID: in.ContactID, Since: since, Until: in.OccurredAt,
		})
		if err != nil {
			return fmt.Errorf("find the credit of the order: %w", err)
		}
		if found != nil {
			credit = &found.Click
		}
	}
	return u.orders.Record(ctx, s, in, credit)
}
