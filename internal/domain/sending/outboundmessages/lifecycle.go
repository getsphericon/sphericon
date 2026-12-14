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

// newLifecycle is the Outbound message's transition table (ADR 0046): a trigger is the status it
// moves to, and only pending leaves. sent, skipped, failed and unconfirmed are final.
func newLifecycle(storage lifecycle.Storage[outboundmessage.DeliveryState]) *stateless.StateMachine {
	m := lifecycle.New(storage)
	m.Configure(outboundmessage.DeliveryStatePending).
		Permit(outboundmessage.DeliveryStateSent, outboundmessage.DeliveryStateSent).
		Permit(outboundmessage.DeliveryStateSkipped, outboundmessage.DeliveryStateSkipped).
		Permit(outboundmessage.DeliveryStateFailed, outboundmessage.DeliveryStateFailed).
		Permit(outboundmessage.DeliveryStateUnconfirmed, outboundmessage.DeliveryStateUnconfirmed)
	return m
}

// move takes msg from its status to `to` through the table. The write is the compare-and-swap:
// it matches the row only in the status the machine read AND under fence (the claim token, or
// for MarkFailed the expired lease), so a stale attempt matches nothing and gets
// lifecycle.ErrInvalidTransition. set adds the move's other columns.
func move(ctx context.Context, s *ent.Scoped, msg *ent.OutboundMessage, fence []predicate.OutboundMessage, to outboundmessage.DeliveryState, set func(*ent.OutboundMessageScopedUpdate)) error {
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
	return m.FireCtx(ctx, to)
}

// moveOrStale is move for an attempt that holds the claim: losing the fence means the claim
// was taken over, which callers report as ErrInProgress.
func moveOrStale(ctx context.Context, s *ent.Scoped, msg *ent.OutboundMessage, to outboundmessage.DeliveryState, set func(*ent.OutboundMessageScopedUpdate)) error {
	err := move(ctx, s, msg, claimFence(msg), to, set)
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return ErrInProgress
	}
	return err
}
