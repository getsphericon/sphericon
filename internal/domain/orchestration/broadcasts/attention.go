package broadcasts

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/warnedlimit"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// The reads of what in the Broadcasts Needs attention (ADR 0102): a Broadcast held by a check of
// its own source, one that failed, and the scheduled ones a maximum per 24 hours will not let out in full.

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

// OverLimit is a scheduled Broadcast a maximum per 24 hours will not let out in full when it starts.
type OverLimit struct {
	Overrun

	Broadcast *ent.Broadcast
	// Audience is its estimated audience (AudienceSize).
	Audience int
}

// overLimitWindow is how far ahead a scheduled Broadcast is judged against the maximums per 24
// hours; one further ahead is judged by a later read.
const overLimitWindow = 24 * time.Hour

// ScheduledOverLimits reads the scheduled Broadcasts, held ones aside, that start within the 24
// hours after now, on Outbound send's clock, and that a maximum per 24 hours will not let out in full
// when they start, in the order they start: a Send cap of sendCap, nil for none, or the Provider
// limit of the Connection each goes through. Each is judged by what the limits count at its start
// (now, for one past due that has not started yet), with the recipients the sending Broadcasts have
// left and the estimated audience of every one starting before it: all of them draw from the same
// Send cap, those through the same Connection from its maximum too. Taking them at its start leaves
// out what goes before it, so the read errs towards a Broadcast over a limit. One whose plan would
// fail it draws nothing.
func (m *Module) ScheduledOverLimits(ctx context.Context, s *ent.Scoped, sendCap *int) ([]OverLimit, error) {
	now := m.now()
	scheduled, err := scheduledToStart(s).
		Where(broadcast.ScheduledAtLTE(now.Add(overLimitWindow))).
		All(ctx)
	if err != nil || len(scheduled) == 0 {
		return nil, err
	}
	// What the sending Broadcasts still have to send goes before any of these.
	left, err := m.leftToSend(ctx, s, sendCap)
	if err != nil {
		return nil, err
	}
	var over []OverLimit
	for _, b := range scheduled {
		audience, draws, err := m.drawnBy(ctx, s, left, b)
		if err != nil {
			return nil, err
		}
		if !draws {
			continue
		}
		found, err := left.overrunsOf(ctx, s, b, audience, lo.Latest(*b.ScheduledAt, now))
		if err != nil {
			return nil, err
		}
		if overrun := found.of(warnedlimit.Later(found.ends())); overrun != nil {
			over = append(over, OverLimit{Broadcast: b, Audience: audience, Overrun: *overrun})
		}
	}
	return over, nil
}

// scheduledToStart is the scheduled Broadcasts, held ones aside, in the order they start.
func scheduledToStart(s *ent.Scoped) *ent.BroadcastQuery {
	return s.Broadcast().Query().
		Where(broadcast.SendStateEQ(sendstate.Scheduled), broadcast.HoldReasonIsNil()).
		Order(ent.Asc(broadcast.FieldScheduledAt), ent.Asc(broadcast.FieldID))
}
