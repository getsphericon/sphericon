package broadcasts

import (
	"context"
	"errors"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// Finalize flips a Broadcast to "sent" once none of its recipients' sends is still pending, at now on
// Outbound send's clock. The Delivery settles the same way after each send, a recipient it closed
// unsent included (closeUnsent).
func (m *Module) Finalize(ctx context.Context, s *scoped.Scoped, broadcastID int64) error {
	return finalize(ctx, s, m.bus, m.segments, broadcastID, m.now())
}

// finalize is Finalize at the time at. The finalize move (sending -> sent, a compare-and-swap) makes
// concurrent finalizers (one per per-recipient job) a no-op after the first, as is a Broadcast
// that is not sending at all, so sent_at is set exactly once.
//
// What is pending is read before the test window is settled, and never the other way round: a decided
// send stays decided, so once nothing is pending the test share is not either, and settleTestWindow
// stores the window's end whatever other finalizers do between the reads. The move to sent is fenced on
// that end (windowKnown).
func finalize(ctx context.Context, s *scoped.Scoped, bus *events.Bus, segs *segments.Module, broadcastID int64, at time.Time) error {
	// Every send asks this. The sends go up from the first recipient, so the search comes down from
	// the last one: it meets one still pending at once, and not after all those already sent.
	pending, err := s.BroadcastRecipient().Query().
		Where(broadcastrecipient.BroadcastID(broadcastID), Pending()).
		Order(ent.Desc(broadcastrecipient.FieldContactID)).
		Exist(ctx)
	if err != nil {
		return err
	}
	if err := settleTestWindow(ctx, bus, s, broadcastID, at); err != nil {
		return err
	}
	if pending {
		return nil // not all recipients resolved yet
	}

	err = tableOn(bus, segs).fire(ctx, s, broadcastID, change{trigger: triggerFinalize}, at, func(u *scoped.BroadcastScopedUpdate) {
		u.SetSentAt(at).ClearHoldReason()
	})
	if errors.Is(err, lifecycle.ErrInvalidTransition) || errors.Is(err, ErrNotFound) {
		return nil // not sending (or gone): another finalizer won, or there is nothing to settle
	}
	return err
}
