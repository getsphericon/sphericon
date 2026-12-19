package broadcasts

import (
	"context"
	"errors"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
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
			broadcast.SendStateIn(sendstate.SendStateScheduled, sendstate.SendStateSending),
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
		Where(broadcast.SendStateEQ(sendstate.SendStateFailed), broadcast.FailedAtGTE(since)).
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
// hours after now, on Outbound send's clock, and that a Send cap of sendCap messages per 24 hours
// will not let out in full when they start, in the order they start. Each is judged by the bucket as it will be at its start (now,
// for one past due that has not started yet), the bucket the send path paces by: the wait is how
// long it then takes to let out the Broadcast's estimated audience, those of every one starting
// before it and the recipients the sending Broadcasts have left, since they all draw from the same
// bucket, and the Broadcast is over the Send cap when there is a wait, finishing at its start plus
// the wait. Taking the earlier audiences at its start leaves out what the bucket refills between
// their starts, so the read errs towards a Broadcast over the Send cap. One whose plan would fail it
// draws nothing from the bucket.
func (m *Module) ScheduledOverSendCap(ctx context.Context, s *ent.Scoped, sendCap int) ([]OverSendCap, error) {
	now := m.now()
	scheduled, err := s.Broadcast().Query().
		Where(
			broadcast.SendStateEQ(sendstate.SendStateScheduled),
			broadcast.HoldReasonIsNil(),
			broadcast.ScheduledAtLTE(now.Add(overSendCapWindow)),
		).
		Order(ent.Asc(broadcast.FieldScheduledAt), ent.Asc(broadcast.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	// What the sending Broadcasts still have to send goes out of the bucket before any of these.
	accumulated, err := m.pendingOfSending(ctx, s)
	if err != nil || len(scheduled) == 0 {
		return nil, err
	}
	// The bucket is read once, and each Broadcast judged against it as it will be at its start.
	bucket, err := m.limits.SendCapBucket(ctx, s)
	if err != nil {
		return nil, err
	}
	var over []OverSendCap
	for _, b := range scheduled {
		audience, err := m.AudienceSize(ctx, s, b)
		if errors.Is(err, ErrNoAudience) {
			// Its plan fails it instead, a failure of its own: it draws nothing from the bucket.
			continue
		}
		if err != nil {
			return nil, err
		}
		accumulated += audience
		start := *b.ScheduledAt
		if start.Before(now) {
			start = now
		}
		wait := bucket.Drain(providerlimit.DrainInput{SendCap: sendCap, N: accumulated, At: start})
		if wait == 0 {
			continue
		}
		over = append(over, OverSendCap{Broadcast: b, Audience: audience, FinishAt: start.Add(wait)})
	}
	return over, nil
}
