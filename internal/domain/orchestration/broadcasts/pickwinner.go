package broadcasts

// The pick of a Split test's Winner (ADR 0152), by hand or at the test's end (testend.go), and the
// release of the waiting rest to it.

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/broadcastvariant"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/winnerpick"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/winnerverdict"
)

// winnerTest is what winnerpick reads of b, loaded with its Variants.
func winnerTest(b *ent.Broadcast) winnerpick.Test {
	return winnerpick.Test{Variants: len(b.Edges.Variants), SendState: b.SendState, Picked: WinnerOf(b.Edges.Variants) != nil, Archived: b.ArchivedAt != nil}
}

// WinnerPickable says whether PickWinner would take a pick of b, loaded with its Variants, now.
func WinnerPickable(b *ent.Broadcast) bool { return winnerTest(b).ByHand() }

// refusePick refuses a pick, by hand or at the test's end, of a Broadcast with no Split test to pick
// a Winner of, or with its Winner picked.
func refusePick(b *ent.Broadcast) error {
	test := winnerTest(b)
	if !test.HasTest() {
		return ErrNoSplitTest
	}
	if test.Picked {
		return ErrWinnerPicked
	}
	return nil
}

// PickWinner picks the Variant variantID as the Winner of the Split test of Broadcast id by hand
// (ADR 0152): the rest of the audience, which waited, is sent its content at once; with no rest left,
// as in a Broadcast already sent, the pick only marks the Winner. The pick is final
// (ErrWinnerPicked). A Broadcast with no Split test, or one whose test share is not going out or gone,
// is ErrNoSplitTest. WinnerPickable answers the same rule to a read. The pick by hand and the pick at
// the test's end are this one operation (pick).
func (m *Module) PickWinner(ctx context.Context, s *scoped.Scoped, id, variantID int64) (*ent.Broadcast, error) {
	err := m.pick(ctx, s, id, func(_ context.Context, _ *scoped.Scoped, b *ent.Broadcast) (picked, error) {
		if err := refuseArchived(b); err != nil {
			return picked{}, err
		}
		if err := refusePick(b); err != nil {
			return picked{}, err
		}
		winner, ok := lo.Find(b.Edges.Variants, func(v *ent.BroadcastVariant) bool { return v.ID == variantID })
		if !ok {
			return picked{}, ErrWinnerVariantNotFound
		}
		return picked{variant: winner.ID, verdict: winnerverdict.PickedByHand}, nil
	})
	if err != nil {
		return nil, err
	}
	return m.Get(ctx, s, id)
}

// picked is the Winner a pick chose and what is said of it.
type picked struct {
	variant int64
	verdict winnerverdict.Verdict
}

// pick makes the Variant choose names the Winner of the Split test of Broadcast id and releases the
// waiting rest to it. choose reads the Broadcast and its Variants in the pick's transaction, under
// its row lock, and refuses a pick that cannot be made, so of two picks the first is final.
func (m *Module) pick(ctx context.Context, s *scoped.Scoped, id int64, choose func(context.Context, *scoped.Scoped, *ent.Broadcast) (picked, error)) error {
	return m.bus.WithinOneEntryTx(ctx, s, func(ts *scoped.Scoped) (*scoped.AuditChange, error) {
		b, err := withVariants(ts, ts.Broadcast().QueryWithArchived().Where(broadcast.ID(id))).ForUpdate().Only(ctx)
		if ent.IsNotFound(err) {
			return nil, ErrNotFound
		}
		if err != nil {
			return nil, err
		}
		winner, err := choose(ctx, ts, b)
		if err != nil {
			return nil, err
		}
		err = lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
			n, err := ts.BroadcastVariant().Update().
				Where(broadcastvariant.ID(winner.variant), broadcastvariant.WonAtIsNil()).
				SetWonAt(m.now()).
				Save(ctx)
			return n > 0, err
		})
		if errors.Is(err, lifecycle.ErrInvalidTransition) {
			return nil, ErrWinnerPicked
		}
		if err != nil {
			return nil, err
		}
		if err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
			n, err := ts.Broadcast().Update().
				Where(broadcast.ID(id), broadcast.WinnerVerdictIsNil()).
				SetWinnerVerdict(winner.verdict).
				Save(ctx)
			return n > 0, err
		}); err != nil {
			return nil, fmt.Errorf("store the verdict of broadcast %d: %w", id, err)
		}
		released, err := releaseRest(ctx, ts, id, winner.variant, m.now())
		if err != nil {
			return nil, err
		}
		change := &scoped.AuditChange{
			Action:     auditaction.BroadcastUpdate,
			TargetType: broadcast.Label,
			TargetID:   strconv.FormatInt(b.ID, 10),
			TargetName: b.Name,
			Diff:       scoped.AuditDiff(nil, map[string]any{auditWinner: strconv.FormatInt(winner.variant, 10)}, nil),
		}
		if released == 0 {
			return change, nil
		}
		return change, m.bus.EnqueueIn(ctx, ts, SendArgs{WorkspaceID: ts.WorkspaceID(), BroadcastID: id, Release: true}, nil)
	})
}

// auditWinner is the key of the Winner in the Audit entry of a pick.
const auditWinner = "winner_variant_id"

// releaseRest gives the waiting rest of Broadcast id the Winner and its place in the backlog from now,
// and reports how many it released.
func releaseRest(ctx context.Context, s *scoped.Scoped, id, winnerID int64, now time.Time) (int, error) {
	n, err := s.BroadcastRecipient().Update().
		Where(broadcastrecipient.BroadcastID(id), waitingRest(), Pending()).
		SetVariantID(winnerID).
		SetQueueAt(now).
		Save(ctx)
	if err != nil {
		return 0, fmt.Errorf("release the rest of broadcast %d: %w", id, err)
	}
	return n, nil
}
