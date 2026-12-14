package outboundmessages

import (
	"context"
	"errors"

	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// The moves of a pending claim that leave it pending (ADR 0245): the attempt's mark that it hands
// the message to the provider, the clearing of that mark, a release and a takeover. Each rewrites the
// claim's own columns (handed_over_at, lease_ends_at, attempt) in the compare-and-swap of the table,
// so no write of them happens outside the machine.
const (
	triggerHandOver = "hand_over"
	triggerUnmark   = "unmark"
	triggerRelease  = "release"
	triggerTakeOver = "take_over"
)

// newLifecycle is the Outbound message's transition table (ADR 0046): a trigger is the status it
// moves to, and only pending leaves. sent, skipped, failed and unconfirmed are final.
func newLifecycle(storage lifecycle.Storage[outboundmessage.DeliveryState]) *stateless.StateMachine {
	m := lifecycle.New(storage)
	m.Configure(outboundmessage.DeliveryStatePending).
		Permit(outboundmessage.DeliveryStateSent, outboundmessage.DeliveryStateSent).
		Permit(outboundmessage.DeliveryStateSkipped, outboundmessage.DeliveryStateSkipped).
		Permit(outboundmessage.DeliveryStateFailed, outboundmessage.DeliveryStateFailed).
		Permit(outboundmessage.DeliveryStateUnconfirmed, outboundmessage.DeliveryStateUnconfirmed).
		PermitReentry(triggerHandOver).
		PermitReentry(triggerUnmark).
		PermitReentry(triggerRelease).
		PermitReentry(triggerTakeOver)
	return m
}

// move fires trigger on msg through the table: the status it moves to, or one of the moves that
// leave a pending claim pending. The write is the compare-and-swap:
// it matches the row only in the status the machine read AND under fence (the claim token, or
// for MarkFailed the expired lease), so a stale attempt matches nothing and gets
// lifecycle.ErrInvalidTransition. set adds the move's other columns.
func move(ctx context.Context, s *ent.Scoped, msg *ent.OutboundMessage, fence []predicate.OutboundMessage, trigger stateless.Trigger, set func(*ent.OutboundMessageScopedUpdate)) error {
	m := newLifecycle(lifecycle.Storage[outboundmessage.DeliveryState]{
		Read: func(context.Context) (outboundmessage.DeliveryState, error) { return msg.DeliveryState, nil },
		Write: func(ctx context.Context, from, to outboundmessage.DeliveryState) (bool, error) {
			upd := s.OutboundMessage().Update().
				Where(outboundmessage.ID(msg.ID), outboundmessage.DeliveryStateEQ(from)).
				Where(fence...).
				SetDeliveryState(to)
			set(upd)
			n, err := upd.Save(ctx)
			return n > 0, err
		},
	})
	return m.FireCtx(ctx, trigger)
}

// moveOrStale is move for an attempt that holds the claim: losing the fence means the claim
// was taken over, which callers report as ErrInProgress.
func moveOrStale(ctx context.Context, s *ent.Scoped, msg *ent.OutboundMessage, trigger stateless.Trigger, set func(*ent.OutboundMessageScopedUpdate)) error {
	err := move(ctx, s, msg, claimFence(msg), trigger, set)
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return ErrInProgress
	}
	return err
}
