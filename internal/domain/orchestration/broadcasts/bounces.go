package broadcasts

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// The limits of a Broadcast's hold for its bounces (ADR 0269): the core's, the same in every
// install, and not configurable. A Broadcast is held once at least MinHardBounces of its messages
// bounced hard and they are at least MinHardBounceShare percent of what it has sent. Ten bounces keep
// a small send from being held for two dead addresses. Both are our choice, not a provider's figure.
const (
	MinHardBounces     = 10
	MinHardBounceShare = 5
)

// ErrNotHeldForBounces is Continue asked of a Broadcast that is not held for its bounces (409).
var ErrNotHeldForBounces = validation.Conflict("broadcasts: broadcast is not held for its bounces", i18n.ErrorsBroadcastNotHeldForBounces)

// bouncesLimitReached says whether hard bounces out of sent messages reach the limits.
func bouncesLimitReached(hard, sent int) bool {
	return hard >= MinHardBounces && hard*100 >= sent*MinHardBounceShare
}

// heldForBounces says whether the Broadcast b holds for its bounces (ADR 0269).
func heldForBounces(b *ent.Broadcast) bool {
	return b.HoldReason != nil && *b.HoldReason == holdreason.HighBounces
}

// HoldOnBounces is the check a recorded hard bounce of Outbound message messageID asks of its
// Broadcast (ADR 0269): the Broadcast is held, with the reason high_bounces, when at least
// MinHardBounces of its messages bounced hard and they are at least MinHardBounceShare percent of
// those it has sent, over its whole send, a Split test included. A message that names no Broadcast,
// a Broadcast that is not an email Broadcast that is sending, and one whose bounces a person has
// accepted (Continue) change nothing. The time it was held is kept. It is idempotent: a
// Broadcast already held for its bounces is left as it is.
func (m *Module) HoldOnBounces(ctx context.Context, s *ent.Scoped, messageID int64) error {
	origin, err := m.out.FindOrigin(ctx, s, messageID)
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
	if b.SendState != broadcast.SendStateSending || b.BouncesAcceptedAt != nil || heldForBounces(b) {
		return nil
	}
	switch b.Channel {
	case channels.Email:
	case channels.SMS, channels.Telegram:
		return nil // only an email Broadcast bounces
	}
	hard, err := s.OutboundMessage().Query().
		Where(outboundmessage.BroadcastID(b.ID), outboundmessage.HardBouncedAtNotNil()).Count(ctx)
	if err != nil {
		return fmt.Errorf("count the hard bounces of broadcast %d: %w", b.ID, err)
	}
	sent, err := s.OutboundMessage().Query().
		Where(outboundmessage.BroadcastID(b.ID), outboundmessage.DeliveryStateEQ(outboundmessage.DeliveryStateSent)).Count(ctx)
	if err != nil {
		return fmt.Errorf("count the messages sent by broadcast %d: %w", b.ID, err)
	}
	if !bouncesLimitReached(hard, sent) {
		return nil
	}
	// Fenced on what was read, so a Cancel, a Continue or a finished send that landed meanwhile wins.
	return s.Broadcast().Update().
		Where(broadcast.ID(b.ID), broadcast.SendStateEQ(broadcast.SendStateSending), broadcast.BouncesAcceptedAtIsNil()).
		SetHoldReason(holdreason.HighBounces).
		SetBounceHeldAt(m.out.Now()).
		Exec(ctx)
}

// Continue lifts a Broadcast's hold for its bounces (ADR 0269): the person who continues it has
// accepted them. It names the revision the person saw (ErrRevisionChanged otherwise), clears the
// hold, records when and by whom its bounces were accepted, so the Broadcast is not held for them
// again, and wakes its pending Recipients (SendArgs.Resume: the Recipients it has, no new ones). The write is an update of the
// Broadcast by the scope's actor, which the Audit log records. A Broadcast not held for its bounces
// is ErrNotHeldForBounces.
func (m *Module) Continue(ctx context.Context, s *ent.Scoped, id, revision int64) (*ent.Broadcast, error) {
	userID, err := events.UserOf(s.Actor())
	if err != nil {
		return nil, err
	}
	err = m.bus.WithinScopedEnqueueTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher, q events.Enqueuer) error {
		// The acceptance is a latch (ADR 0109): it is written only while it is not set.
		err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
			u := ts.Broadcast().EditAt(id, &revision).
				Where(broadcast.SendStateEQ(broadcast.SendStateSending), broadcast.HoldReasonEQ(holdreason.HighBounces), broadcast.BouncesAcceptedAtIsNil()).
				Refusing(ErrNotFound, ErrRevisionChanged, refuseNotHeldForBounces).
				ClearHoldReason().
				SetBouncesAcceptedAt(m.out.Now())
			if userID != 0 {
				u.SetBouncesAcceptedBy(userID)
			}
			_, err := u.Save(ctx)
			return err == nil, err
		})
		if err != nil {
			return err
		}
		return q.Enqueue(ctx, SendArgs{WorkspaceID: ts.WorkspaceID(), BroadcastID: id, Resume: true}, nil)
	})
	if err != nil {
		return nil, err
	}
	return m.Get(ctx, s, id)
}

// refuseNotHeldForBounces is ErrNotHeldForBounces for a Broadcast the Continue found otherwise.
func refuseNotHeldForBounces(b *ent.Broadcast) error {
	if !heldForBounces(b) || b.SendState != broadcast.SendStateSending {
		return ErrNotHeldForBounces
	}
	return nil
}

// resume is the wake of a Continue (ADR 0269): it schedules the sends of the Recipients the Broadcast
// has and has not sent to, as the plan paces them, and plans nothing: the audience is the one the
// Broadcast was sent to, so a Contact that matches its Segment only since is never a Recipient.
// Their jobs are marked Send.Resumed, because the jobs queued before the hold were snoozed by it and
// a job of the same args is not queued twice. A Broadcast no longer sending, or held again, is
// lifecycle.ErrInvalidTransition (a stale wake); one with nothing left to send settles.
func (d *Delivery) resume(ctx context.Context, s *ent.Scoped, id int64) error {
	b, err := load(ctx, s, id)
	if err != nil {
		return err
	}
	if b.SendState != broadcast.SendStateSending || heldForBounces(b) {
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
		return finalize(ctx, s, d.bus, id, d.out.Now())
	}
	return d.schedule(ctx, s, id, ids, true)
}
