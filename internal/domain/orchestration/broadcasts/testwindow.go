package broadcasts

// The test window of a Split test (ADR 0152): when it ends, which is known once its test share went out.

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/broadcastvariant"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// windowKnown matches a Broadcast that may become sent as far as its Split test goes: one whose test
// window's end is stored, or one with a single Variant. A sent Split test with no end would never be
// picked a Winner.
func windowKnown() predicate.Broadcast {
	return broadcast.Or(broadcast.TestEndsAtNotNil(), broadcast.Not(broadcast.HasVariantsWith(broadcastvariant.PositionGT(0))))
}

// settleTestWindow records when the test window of a sending Split test ends, once no send of its
// test share is pending: the test duration after the last message of the share went out, else after
// at. A Deferral keeps its send pending, so it does not shorten the window. It is called once the
// audience's rows are written, by the plan and by finalize; it writes once, and with that write queues
// the pick at the window's end (RunPickWinner).
func settleTestWindow(ctx context.Context, bus *events.Bus, s *scoped.Scoped, id int64, at time.Time) error {
	b, err := s.Broadcast().Query().
		Where(broadcast.ID(id), broadcast.SendStateEQ(sendstate.Sending), broadcast.TestShareNotNil(),
			broadcast.TestDurationNotNil(), broadcast.TestEndsAtIsNil()).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read broadcast %d: %w", id, err)
	}
	variants, err := s.BroadcastVariant().Query().Where(broadcastvariant.BroadcastID(id)).Count(ctx)
	if err != nil || variants < 2 {
		return err
	}
	pending, err := s.BroadcastRecipient().Query().
		Where(broadcastrecipient.BroadcastID(id), broadcastrecipient.InTest(true), Pending()).
		Exist(ctx)
	if err != nil || pending {
		return err
	}
	last := at
	message, err := s.OutboundMessage().Query().
		Where(outboundmessage.BroadcastID(id), outboundmessage.SentAtNotNil(),
			outboundmessage.HasBroadcastRecipientWith(broadcastrecipient.InTest(true))).
		Order(ent.Desc(outboundmessage.FieldSentAt)).
		First(ctx)
	switch {
	case err == nil:
		last = *message.SentAt
	case !ent.IsNotFound(err):
		return fmt.Errorf("read the test messages of broadcast %d: %w", id, err)
	}
	ends := last.Add(time.Duration(*b.TestDuration) * time.Hour)
	record := func(ts *scoped.Scoped) error {
		err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
			n, err := ts.Broadcast().Update().
				Where(broadcast.ID(id), broadcast.TestEndsAtIsNil(), broadcast.SendStateEQ(sendstate.Sending)).
				SetTestEndsAt(ends).
				Save(ctx)
			return n > 0, err
		})
		if errors.Is(err, lifecycle.ErrInvalidTransition) {
			return nil // another send recorded it
		}
		if err != nil {
			return err
		}
		return bus.EnqueueIn(ctx, ts, PickWinnerArgs{WorkspaceID: ts.WorkspaceID(), BroadcastID: id}, &river.InsertOpts{ScheduledAt: ends})
	}
	if db.IsInTx(s) {
		return record(s)
	}
	return bus.WithinScopedTx(ctx, s, record)
}
