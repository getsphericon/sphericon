package broadcasts

import (
	"context"
	"fmt"
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/bouncestop"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// ErrNotHeldForReview is Continue asked of a Broadcast that is not held for review (409).
var ErrNotHeldForReview = validation.Conflict("broadcasts: broadcast is not held for review", i18n.ErrorsBroadcastNotHeldForBounces)

// heldForBounces says whether the Broadcast b holds for its bounces (ADR 0269).
func heldForBounces(b *ent.Broadcast) bool {
	return b.HoldReason != nil && *b.HoldReason == holdreason.HighBounces
}

func heldForReview(b *ent.Broadcast) bool {
	return b.HoldReason != nil && holdreason.IsReview(*b.HoldReason)
}

// HoldOnBounces is the check a recorded hard bounce of Outbound message messageID asks of its
// Broadcast (ADR 0269): the Broadcast is held, with the reason high_bounces, when at least
// bouncestop.MinHardBounces of its messages bounced hard and they are at least bouncestop.MinHardBounceShare percent of
// those it has sent, over its whole send, a Split test included. A message that names no Broadcast,
// a Broadcast that is not an email Broadcast that is sending, and one whose bounces a person has
// accepted (Continue) change nothing. The time it was held is kept. It is idempotent: a
// Broadcast already held for its bounces is left as it is.
func (m *Module) HoldOnBounces(ctx context.Context, s *ent.Scoped, messageID int64) error {
	origin, err := outboundmessages.NewMessages().FindOrigin(ctx, s, messageID)
	if err != nil || origin.BroadcastID == 0 {
		return err
	}
	b, err := s.Broadcast().Query().Where(broadcast.ID(origin.BroadcastID)).
		Select(broadcast.FieldID, broadcast.FieldChannel, broadcast.FieldSendState, broadcast.FieldHoldReason, broadcast.FieldBouncesAcceptedAt).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read broadcast %d: %w", origin.BroadcastID, err)
	}
	if b.SendState != sendstate.Sending || b.BouncesAcceptedAt != nil || heldForBounces(b) {
		return nil
	}
	switch b.Channel {
	case channels.Email:
	case channels.SMS, channels.WhatsApp, channels.Telegram:
		return nil // only an email Broadcast bounces
	}
	hard, err := s.OutboundMessage().Query().
		Where(outboundmessage.BroadcastID(b.ID), outboundmessage.HardBouncedAtNotNil()).Count(ctx)
	if err != nil {
		return fmt.Errorf("count the hard bounces of broadcast %d: %w", b.ID, err)
	}
	sent, err := s.OutboundMessage().Query().
		Where(outboundmessage.BroadcastID(b.ID), outboundmessage.DeliveryStateEQ(deliverystate.Sent)).Count(ctx)
	if err != nil {
		return fmt.Errorf("count the messages sent by broadcast %d: %w", b.ID, err)
	}
	if !bouncestop.LimitReached(hard, sent) {
		return nil
	}
	// Fenced on what was read, so a Cancel, a Continue or a finished send that landed meanwhile wins.
	return s.Broadcast().Update().
		Where(broadcast.ID(b.ID), broadcast.SendStateEQ(sendstate.Sending), broadcast.BouncesAcceptedAtIsNil()).
		SetHoldReason(holdreason.HighBounces).
		SetBounceHeldAt(m.now()).
		Exec(ctx)
}

// Continue lifts a review Hold and records its acceptance in the Audit log. It checks
// the Member's revision, latches the decision, and queues a wake for the pending Recipients.
func (m *Module) Continue(ctx context.Context, s *ent.Scoped, id, revision int64) (*ent.Broadcast, error) {
	userID, err := events.UserOf(s.Actor())
	if err != nil {
		return nil, err
	}
	err = m.bus.WithinScopedEnqueueTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher, _ events.Enqueuer) error {
		b, err := ts.Broadcast().Query().Where(broadcast.ID(id)).
			Select(broadcast.FieldID, broadcast.FieldHoldReason).Only(ctx)
		if err != nil {
			return db.NotFoundAs(err, ErrNotFound)
		}
		// The acceptance is a latch (ADR 0109): it is written only while it is not set.
		err = lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
			u := ts.Broadcast().EditAt(id, &revision).
				Where(broadcast.SendStateEQ(sendstate.Sending)).
				Refusing(ErrNotFound, ErrRevisionChanged, refuseNotHeldForReview).
				ClearHoldReason()
			if heldForContent(b) {
				u.Where(broadcast.HoldReasonEQ(holdreason.ContentRefused), broadcast.ContentAcceptedAtIsNil()).
					SetContentAcceptedAt(m.now())
			} else {
				u.Where(broadcast.HoldReasonEQ(holdreason.HighBounces), broadcast.BouncesAcceptedAtIsNil()).
					SetBouncesAcceptedAt(m.now())
				if userID != 0 {
					u.SetBouncesAcceptedBy(userID)
				}
			}
			_, err := u.Save(ctx)
			return err == nil, err
		})
		if err != nil {
			return err
		}
		return m.bus.EnqueueIn(ctx, ts, SendArgs{WorkspaceID: ts.WorkspaceID(), BroadcastID: id, Resume: true}, nil)
	})
	if err != nil {
		return nil, err
	}
	return m.Get(ctx, s, id)
}

// refuseNotHeldForReview refuses Continue when no review Hold applies.
func refuseNotHeldForReview(b *ent.Broadcast) error {
	if !heldForReview(b) || b.SendState != sendstate.Sending {
		return ErrNotHeldForReview
	}
	return nil
}

// resume is the wake of a Continue (ADR 0269): it puts the Recipients the Broadcast has and has not
// sent to back in the backlog, records the pace as the plan does, fills the places and plans nothing: the audience is the one the
// Broadcast was sent to, so a Contact that matches its Segment only since is never a Recipient.
// The jobs queued before the hold were snoozed by it, so each of their recipients goes back to the
// backlog and gets a new job as a place is free; the snoozed one finds the recipient decided and ends. A
// Broadcast no longer sending, or held again, is
// lifecycle.ErrInvalidTransition (a stale wake); one with nothing left to send settles.
func (d *Delivery) resume(ctx context.Context, s *ent.Scoped, id int64) error {
	b, err := load(ctx, s, id)
	if err != nil {
		return err
	}
	if b.SendState != sendstate.Sending || heldForReview(b) {
		return fmt.Errorf("%w: broadcast %d is not sending", lifecycle.ErrInvalidTransition, id)
	}
	ids, err := s.BroadcastRecipient().Query().
		Where(broadcastrecipient.BroadcastID(id), Pending()).
		Order(ent.Asc(broadcastrecipient.FieldDueAt), ent.Asc(broadcastrecipient.FieldID)).
		IDs(ctx)
	if err != nil {
		return fmt.Errorf("read the pending recipients of broadcast %d: %w", id, err)
	}
	if len(ids) == 0 {
		return finalize(ctx, s, d.bus, d.segments, id, d.now())
	}
	if err := d.putBack(ctx, s, id); err != nil {
		return err
	}
	return d.schedule(ctx, s, id, ids)
}

// putBack returns the queued pending Recipients of Broadcast id to the backlog, each from now, or from
// its due moment when that is later (ADR 0157).
func (d *Delivery) putBack(ctx context.Context, s *ent.Scoped, id int64) error {
	now := d.now()
	// The clip keeps the two appends below from sharing one array.
	queued := slices.Clip([]predicate.BroadcastRecipient{broadcastrecipient.BroadcastID(id), broadcastrecipient.QueueAtIsNil(), Pending()})
	early, err := s.BroadcastRecipient().Query().
		Where(append(queued, broadcastrecipient.DueAtGT(now))...).
		Select(broadcastrecipient.FieldID, broadcastrecipient.FieldDueAt).
		All(ctx)
	if err != nil {
		return fmt.Errorf("read the recipients of broadcast %d not yet due: %w", id, err)
	}
	// Only the ones queued within the horizon are not due yet, so they are few.
	for _, r := range early {
		if err := s.BroadcastRecipient().UpdateOneID(r.ID).SetQueueAt(*r.DueAt).Exec(ctx); err != nil {
			return fmt.Errorf("put recipient %d back: %w", r.ID, err)
		}
	}
	err = s.BroadcastRecipient().Update().
		Where(append(queued, broadcastrecipient.Or(broadcastrecipient.DueAtIsNil(), broadcastrecipient.DueAtLTE(now)))...).
		SetQueueAt(now).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("put the recipients of broadcast %d back: %w", id, err)
	}
	return nil
}
