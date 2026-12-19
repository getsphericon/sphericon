package broadcasts

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

const (
	minContentRefusals     = 10
	minContentRefusalShare = 5
)

// ContentHoldSubscriber considers the Hold in the transaction that changes its inputs.
func ContentHoldSubscriber() events.Subscriber {
	return events.Subscriber{
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool {
			_, ok := ev.(*sendingevents.SmsBroadcastContentChanged)
			return ok
		},
		Handle: func(ctx context.Context, s *ent.Scoped, _ events.Publisher, _ events.Envelope, ev events.DomainEvent) error {
			e, ok := ev.(*sendingevents.SmsBroadcastContentChanged)
			if !ok {
				return nil
			}
			return holdOnContentRefusal(ctx, s, e.BroadcastID, e.ObservedAt)
		},
	}
}

func holdOnContentRefusal(ctx context.Context, s *ent.Scoped, id int64, at time.Time) error {
	_, err := s.Broadcast().Query().
		Where(broadcast.ID(id), broadcast.ChannelEQ(channels.SMS), broadcast.SendStateEQ(sendstate.SendStateSending),
			broadcast.ContentAcceptedAtIsNil(), noReviewHold()).
		ForUpdate(func(opts *sql.LockOptions) { opts.Strength = sql.LockNoKeyUpdate }).
		OnlyID(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("lock SMS broadcast %d to check content refusals: %w", id, err)
	}
	refused, err := s.OutboundMessage().Query().
		Where(outboundmessage.BroadcastID(id), outboundmessage.ContentRefusedAtNotNil()).Count(ctx)
	if err != nil {
		return fmt.Errorf("count content refusals of broadcast %d: %w", id, err)
	}
	if refused < minContentRefusals {
		return nil
	}
	sent, err := s.OutboundMessage().Query().
		Where(outboundmessage.BroadcastID(id), outboundmessage.DeliveryStateEQ(deliverystate.Sent)).Count(ctx)
	if err != nil {
		return fmt.Errorf("count messages sent by broadcast %d: %w", id, err)
	}
	if refused*100 < sent*minContentRefusalShare {
		return nil
	}
	pending, err := s.BroadcastRecipient().Query().Where(
		broadcastrecipient.BroadcastID(id), Pending(), notHandedOver(),
	).Exist(ctx)
	if err != nil || !pending {
		return err
	}
	return lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := s.Broadcast().Update().Where(broadcast.ID(id), broadcast.ContentHeldAtIsNil()).
			SetHoldReason(holdreason.ContentRefused).SetContentHeldAt(at).Save(ctx)
		return n == 1, err
	})
}

// notHandedOver matches recipients that have no message in flight.
func notHandedOver() func(*sql.Selector) {
	return func(sel *sql.Selector) {
		m := sql.Table(outboundmessage.Table).As("in_flight")
		sel.Where(sql.NotExists(sql.Select(m.C(outboundmessage.FieldID)).From(m).Where(sql.And(
			sql.ColumnsEQ(m.C(outboundmessage.FieldBroadcastRecipientID), sel.C(broadcastrecipient.FieldID)),
			sql.EQ(m.C(outboundmessage.FieldDeliveryState), deliverystate.Pending),
			sql.NotNull(m.C(outboundmessage.FieldHandedOverAt)),
		))))
	}
}

// reviewHoldBeforeDecision locks against the Hold until the pending recipient is decided or handed over.
func reviewHoldBeforeDecision(row *ent.Broadcast) func(context.Context, *ent.Scoped) (*outboundmessages.Result, error) {
	switch row.Channel {
	case channels.Telegram:
		return nil
	case channels.SMS, channels.Email:
	}
	id := row.ID
	return func(ctx context.Context, s *ent.Scoped) (*outboundmessages.Result, error) {
		b, err := lockForReview(ctx, s, id)
		if err != nil {
			return nil, err
		}
		if heldForReview(b) {
			return &outboundmessages.Result{Outcome: outboundmessages.Held, Hold: *b.HoldReason}, nil
		}
		// A claim could have reached this fence after Cancel lifted the Hold. It was
		// still pending at Cancel, so it cannot go out.
		if (b.ContentHeldAt != nil || b.BounceHeldAt != nil) && b.SendState == sendstate.SendStateCancelled {
			return &outboundmessages.Result{Outcome: outboundmessages.Withdrawn}, nil
		}
		return nil, nil
	}
}

func heldForContent(b *ent.Broadcast) bool {
	return b.HoldReason != nil && *b.HoldReason == holdreason.ContentRefused
}

// A shared lock lets concurrent sends proceed together but excludes a Hold
// until the claim or hand-over commits.
func lockForReview(ctx context.Context, s *ent.Scoped, id int64) (*ent.Broadcast, error) {
	b, err := s.Broadcast().QueryWithArchived().Where(broadcast.ID(id)).
		ForShare().
		Select(broadcast.FieldID, broadcast.FieldHoldReason, broadcast.FieldContentHeldAt, broadcast.FieldBounceHeldAt, broadcast.FieldSendState).Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("read review hold for broadcast %d: %w", id, err)
	}
	return b, nil
}
