package broadcasts

import (
	"context"
	"errors"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/dailylimit"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// The reads of what in the Broadcasts Needs attention (ADR 0102): a Broadcast held by a check of
// its own source, one that failed, and the scheduled ones the Send cap will not let out in full.

// Held reads the Broadcasts still to send whose sending is held by a check of their own source
// (holdreason.Source), in id order, each with its id, name, Channel and hold reason. A failed Broadcast keeps
// the reason it was held for, and is a failure, not a hold. A Workspace-level hold (a suspension, a
// Staff hold, a pending deletion) is left out: it is no check of the Broadcast's own source.
func (m *Module) Held(ctx context.Context, s *ent.Scoped) ([]*ent.Broadcast, error) {
	return s.Broadcast().Query().
		Where(
			broadcast.SendStateIn(sendstate.Scheduled, sendstate.Sending),
			broadcast.HoldReasonIn(holdreason.Source()...),
		).
		Order(ent.Asc(broadcast.FieldID)).
		Select(broadcast.FieldID, broadcast.FieldName, broadcast.FieldChannel, broadcast.FieldHoldReason, broadcast.FieldBounceHeldAt, broadcast.FieldContentHeldAt).
		All(ctx)
}

// FailedSince reads the Broadcasts that failed at or after since, each with its id, name, Channel
// and the moment it failed.
func (m *Module) FailedSince(ctx context.Context, s *ent.Scoped, since time.Time) ([]*ent.Broadcast, error) {
	return s.Broadcast().Query().
		Where(broadcast.SendStateEQ(sendstate.Failed), broadcast.FailedAtGTE(since)).
		Select(broadcast.FieldID, broadcast.FieldName, broadcast.FieldChannel, broadcast.FieldFailedAt).
		All(ctx)
}

// OverSendCap is a scheduled Broadcast the Send cap will not let out in full when it starts.
type OverSendCap struct {
	Broadcast *ent.Broadcast
	// Audience is its estimated audience (AudienceSize).
	Audience int
	// FinishAt is when the Send cap is expected to have let it out.
	FinishAt time.Time
}

// overSendCapWindow is how far ahead a scheduled Broadcast is judged against the Send cap; one
// further ahead is judged by a later read.
const overSendCapWindow = 24 * time.Hour

// ScheduledOverSendCap reads the scheduled Broadcasts, held ones aside, that start within the 24
// hours after now, on Outbound send's clock, and that a Send cap of sendCap messages per 24
// hours will not let out in full when they start, in the order they start. Each is judged by what the Send cap counts at its
// start (now, for one past due that has not started yet), with the recipients the sending Broadcasts
// have left and the estimated audience of every one starting before it: they all draw from the same
// maximum. Taking them at its start leaves out what goes before it, so the read errs towards a
// Broadcast over the Send cap. When it is over, it finishes when every limit it goes out under has let
// it out (dailylimit). One whose plan would fail it draws nothing.
func (m *Module) ScheduledOverSendCap(ctx context.Context, s *ent.Scoped, sendCap int) ([]OverSendCap, error) {
	now := m.now()
	scheduled, err := s.Broadcast().Query().
		Where(
			broadcast.SendStateEQ(sendstate.Scheduled),
			broadcast.HoldReasonIsNil(),
			broadcast.ScheduledAtLTE(now.Add(overSendCapWindow)),
		).
		Order(ent.Asc(broadcast.FieldScheduledAt), ent.Asc(broadcast.FieldID)).
		All(ctx)
	if err != nil || len(scheduled) == 0 {
		return nil, err
	}
	routes := accounts{}
	// What the sending Broadcasts still have to send goes before any of these.
	left, err := m.leftToSend(ctx, s, routes)
	if err != nil {
		return nil, err
	}
	var over []OverSendCap
	for _, b := range scheduled {
		audience, err := m.AudienceSize(ctx, s, b)
		if errors.Is(err, ErrNoAudience) {
			// Its plan fails it instead, a failure of its own: it draws nothing.
			continue
		}
		if err != nil {
			return nil, err
		}
		account, err := routes.of(ctx, s, b)
		if err != nil {
			return nil, err
		}
		left[account.name] += audience
		queue, err := m.queueOf(ctx, s, b, sending{sendCap: &sendCap, elsewhere: left.elsewhere(account)})
		if err != nil {
			return nil, err
		}
		start := lo.Latest(*b.ScheduledAt, now)
		if queue.Under(deferralcause.SendCap).Last(left[account.name], start).WaitedFor == "" {
			continue
		}
		over = append(over, OverSendCap{Broadcast: b, Audience: audience, FinishAt: queue.Last(left[account.name], start).At})
	}
	return over, nil
}

// sending is what a Broadcast shares the limits with.
type sending struct {
	// sendCap is the Workspace's Send cap, nil for none.
	sendCap *int
	// elsewhere is the messages of Broadcasts through other accounts, which draw from it too.
	elsewhere int
}

// queueOf is what the Broadcast b goes out under.
func (m *Module) queueOf(ctx context.Context, s *ent.Scoped, b *ent.Broadcast, with sending) (dailylimit.Queue, error) {
	route, err := m.out.Route(ctx, s, b.Channel, b.IntegrationID)
	if err != nil {
		return dailylimit.Queue{}, err
	}
	return m.out.BroadcastQueue(ctx, s, outboundmessages.BroadcastQueueInput{Route: route, SendCap: with.sendCap, Elsewhere: with.elsewhere})
}
