package webhookendpoints

import (
	"context"

	"github.com/qmuntal/stateless"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookattemptorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookwait"
)

// settled is the wait state of a delivery that waits for nothing, which its column holds as null.
const settled webhookwait.State = ""

// waitTrigger is what happens to a kept delivery that may wait for its endpoint (ADR 0418).
type waitTrigger string

const (
	// settle: the delivery had its turn, or was given up.
	settle waitTrigger = "settle"
	// delay: the receiver answered 429, so the delivery waits for another turn.
	delay waitTrigger = "delay"
	// park: its job found the endpoint disabled and ends, or a Requeue took its job back.
	park waitTrigger = "park"
	// requeue: a Requeue gives the parked delivery a job again.
	requeue waitTrigger = "requeue"
)

// waitMachine is the table of legal moves of the wait state of deliveries that stand in before, over
// the write of storage (its Read is not called). Fire it once.
func waitMachine(before webhookwait.State, storage lifecycle.Storage[webhookwait.State]) *stateless.StateMachine {
	m, _ := lifecycle.Loaded(before, storage.Write)
	m.Configure(settled).Ignore(settle).Permit(delay, webhookwait.Waiting).Permit(park, webhookwait.Parked)
	m.Configure(webhookwait.Waiting).Permit(settle, settled).Ignore(delay).Permit(park, webhookwait.Parked)
	m.Configure(webhookwait.Parked).Permit(settle, settled).Permit(delay, webhookwait.Waiting).Ignore(park).
		Permit(requeue, webhookwait.Waiting)
	return m
}

// inWait matches the deliveries that stand in the state.
func inWait(state webhookwait.State) predicate.WebhookDelivery {
	if state == settled {
		return webhookdelivery.WaitStateIsNil()
	}
	return webhookdelivery.WaitStateEQ(state)
}

// moveWait fires the trigger on the deliveries of ids, which the transaction of ts read in the state
// before and holds locked.
func moveWait(ctx context.Context, ts *scoped.Scoped, before webhookwait.State, on waitTrigger, ids ...int64) error {
	return waitMachine(before, lifecycle.Storage[webhookwait.State]{
		Write: func(ctx context.Context, from, to webhookwait.State) (bool, error) {
			update := ts.WebhookDelivery().Update().Where(webhookdelivery.IDIn(ids...), inWait(from))
			if to == settled {
				update.ClearWaitState()
			} else {
				update.SetWaitState(to)
			}
			moved, err := update.Save(ctx)
			return moved == len(ids), err
		},
	}).FireCtx(ctx, on)
}

// moveKept fires the trigger on the kept deliveries of the ids to the endpoint of id. One that is gone
// (erased with its Contact, or aged out) waits for nothing.
func moveKept(ctx context.Context, ts *scoped.Scoped, id int64, on waitTrigger, deliveryIDs ...string) error {
	kept, err := ts.WebhookDelivery().Query().
		Where(webhookdelivery.WebhookEndpointID(id), webhookdelivery.DeliveryIDIn(deliveryIDs...)).
		Order(ent.Asc(webhookdelivery.FieldCreatedAt, webhookdelivery.FieldID)).
		Select(webhookdelivery.FieldID, webhookdelivery.FieldWaitState).ForUpdate().All(ctx)
	if err != nil {
		return err
	}
	for before, deliveries := range lo.GroupBy(kept, waitStateOf) {
		if err := moveWait(ctx, ts, before, on, idsOf(deliveries)...); err != nil {
			return err
		}
	}
	return nil
}

func waitStateOf(d *ent.WebhookDelivery) webhookwait.State { return lo.FromPtr(d.WaitState) }

func idsOf(deliveries []*ent.WebhookDelivery) []int64 {
	return lo.Map(deliveries, func(d *ent.WebhookDelivery, _ int) int64 { return d.ID })
}

// holding runs do in a transaction that holds the row of the endpoint of id, and reports whether the
// endpoint is in the state: one that is not, or is gone, is left alone. An enable, a disable or a new URL
// under way either commits first, and do sees it, or waits for do.
func (m *Module) holding(ctx context.Context, s *scoped.Scoped, id int64, state predicate.WebhookEndpoint, do func(ts *scoped.Scoped, e *ent.WebhookEndpoint) error) (bool, error) {
	held := false
	err := m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		e, err := ts.WebhookEndpoint().Query().Where(webhookendpoint.ID(id), state).ForShare().Only(ctx)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		held = true
		return do(ts, e)
	})
	return held, err
}

// park leaves the kept delivery without a job until its endpoint is enabled, and reports false when
// the endpoint is not disabled any more. An enable at the same moment either commits first, and the
// delivery is not parked, or its Requeue finds the delivery parked.
func (m *Module) park(ctx context.Context, s *scoped.Scoped, id int64, deliveryID string) (bool, error) {
	return m.holding(ctx, s, id, webhookendpoint.DisabledAtNotNil(), func(ts *scoped.Scoped, _ *ent.WebhookEndpoint) error {
		return moveKept(ctx, ts, id, park, deliveryID)
	})
}

// parkRedelivery is park for a Redelivery that finds the endpoint disabled: its delivery is sent after the
// enable. One that waits already is sent then anyway. One past the retry horizon would not be, so it is
// given up here, with an attempt that says so.
func (m *Module) parkRedelivery(ctx context.Context, s *scoped.Scoped, id int64, deliveryID string) (bool, error) {
	return m.holding(ctx, s, id, webhookendpoint.DisabledAtNotNil(), func(ts *scoped.Scoped, _ *ent.WebhookEndpoint) error {
		kept, err := ts.WebhookDelivery().Query().
			Where(webhookdelivery.WebhookEndpointID(id), webhookdelivery.DeliveryID(deliveryID), inWait(settled)).
			Select(webhookdelivery.FieldID, webhookdelivery.FieldDeliveryID, webhookdelivery.FieldEventType, webhookdelivery.FieldCreatedAt).
			ForUpdate().Only(ctx)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if m.pastHorizon(kept) {
			return m.saveAttempts(ctx, ts, expiredAttempt(id, kept, webhookattemptorigin.Redelivery))
		}
		return moveWait(ctx, ts, settled, park, kept.ID)
	})
}

// pastHorizon reports whether the kept delivery is too old to be sent: the retry horizon runs from
// when it was kept, whichever job sends it.
func (m *Module) pastHorizon(kept *ent.WebhookDelivery) bool {
	return webhook.PastHorizon(kept.CreatedAt, m.now())
}

// expire gives up the kept delivery whose turn came past the retry horizon.
func (m *Module) expire(ctx context.Context, s *scoped.Scoped, id int64, kept *ent.WebhookDelivery) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		if err := moveKept(ctx, ts, id, settle, kept.DeliveryID); err != nil {
			return err
		}
		return m.saveAttempts(ctx, ts, expiredAttempt(id, kept, webhookattemptorigin.Schedule))
	})
}

// expiredAttempt is how a delivery given up without a request stays in the endpoint's attempts, where
// its owner finds its id for a Redelivery.
func expiredAttempt(id int64, d *ent.WebhookDelivery, origin webhookattemptorigin.Origin) saved {
	return saved{endpoint: id, deliveryID: d.DeliveryID, eventType: d.EventType, origin: origin, result: TestResult{Kind: webhookerror.Expired}}
}
