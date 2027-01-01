package broadcasts

// The pick at the end of a Split test's window (ADR 0152): queued for the window's end when that is
// recorded (settleTestWindow), it reads each Variant once over its tracked messages, picks the
// leader and stores whether it was significant.

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"github.com/shopspring/decimal"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/statistics"
	"github.com/getsphericon/sphericon/internal/vocabulary/winnermetric"
	"github.com/getsphericon/sphericon/internal/vocabulary/winnerverdict"
)

// PickWinnerArgs is the job of the pick at the end of a Split test's window, queued for that moment.
type PickWinnerArgs struct {
	jobkind.Workspace

	BroadcastID int64 `json:"broadcast_id"`
}

// Kind is the job's kind.
func (PickWinnerArgs) Kind() string { return "pick_broadcast_winner" }

// InsertOpts puts the job in the broadcasts queue, with the sends it releases.
func (PickWinnerArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: Queue} }

// revenueReadChunk is how many messages one read of revenue names, below Postgres's limit on the
// parameters of a statement.
const revenueReadChunk = 10_000

// RunPickWinner runs the pick at the end of a test window. A job that comes before the end waits for
// it. One that has nothing to pick is done: the Winner was picked by hand, or the Broadcast was
// cancelled or has failed. A Hold does not move the pick: the rest is released, and its sends wait.
func (m *Module) RunPickWinner(ctx context.Context, s *scoped.Scoped, args PickWinnerArgs) jobrun.Outcome {
	b, err := s.Broadcast().QueryWithArchived().Where(broadcast.ID(args.BroadcastID)).Only(ctx)
	switch {
	case ent.IsNotFound(err) || err == nil && b.TestEndsAt == nil:
		return jobrun.Outcome{}
	case err != nil:
		return jobrun.Outcome{Err: fmt.Errorf("read broadcast %d: %w", args.BroadcastID, err)}
	}
	if wait := b.TestEndsAt.Sub(m.now()); wait > 0 {
		return jobrun.Outcome{Wait: wait}
	}
	err = m.pick(ctx, s, args.BroadcastID, m.leader)
	if errors.Is(err, ErrWinnerPicked) || errors.Is(err, ErrNoSplitTest) || errors.Is(err, ErrNotFound) {
		return jobrun.Outcome{}
	}
	return jobrun.Outcome{Err: err}
}

// leader chooses the Winner of a Split test whose window ended: the Variant with the higher Winner
// metric over its tracked messages, the first of equal ones, with the verdict of its one comparison
// with the runner-up (statistics.ReadOnce). A Broadcast that was sent is marked too: its rest was
// empty or it had none. It reads an archived Broadcast as any other: the pick is the system's.
func (m *Module) leader(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) (picked, error) {
	if err := refusePick(b); err != nil {
		return picked{}, err
	}
	if b.WinnerMetric == nil {
		return picked{}, ErrNoSplitTest
	}
	arms := make([]statistics.Arm, len(b.Edges.Variants))
	for i, v := range b.Edges.Variants {
		arm, err := m.armOf(ctx, s, b.ID, v.ID, *b.WinnerMetric)
		if err != nil {
			return picked{}, fmt.Errorf("read variant %d of broadcast %d: %w", v.ID, b.ID, err)
		}
		arms[i] = arm
	}
	first, significant := statistics.ReadOnce(arms)
	out := picked{variant: b.Edges.Variants[first].ID, verdict: winnerverdict.NoSignificantWinner}
	if significant {
		out.verdict = winnerverdict.Significant
	}
	return out, nil
}

// armOf is one Variant as the comparison takes it: its tracked messages, each clicked or not, or
// each with the revenue of the Orders credited to it, zero for most. A message sent untracked or
// whose tracking was withdrawn (ADR 0120) is not among them.
func (m *Module) armOf(ctx context.Context, s *scoped.Scoped, broadcastID, variantID int64, metric winnermetric.Metric) (statistics.Arm, error) {
	var arm statistics.Arm
	switch metric {
	case winnermetric.ClickRate:
		counted, err := statsOf(ctx, s, ofVariant(variantID), []int64{broadcastID})
		if err != nil {
			return arm, err
		}
		st := counted[broadcastID]
		clicked := float64(st.Clicked)
		return statistics.Moments(st.Tracked(), st.Clicked, clicked, clicked), nil
	case winnermetric.RevenuePerRecipient:
		ids, err := s.OutboundMessage().Query().
			Where(
				outboundmessage.BroadcastID(broadcastID),
				outboundmessages.SentTracked(),
				outboundmessage.HasBroadcastRecipientWith(broadcastrecipient.VariantID(variantID)),
			).
			IDs(ctx)
		if err != nil {
			return arm, err
		}
		var sum decimal.Decimal
		var earned int
		var squares float64
		for chunk := range slices.Chunk(ids, revenueReadChunk) {
			amounts, err := m.revenues.ByMessage(ctx, s, chunk)
			if err != nil {
				return arm, err
			}
			for _, a := range amounts {
				amount := a.Amount.Decimal()
				sum = sum.Add(amount)
				squares += amount.InexactFloat64() * amount.InexactFloat64()
				earned += lo.Ternary(amount.IsZero(), 0, 1)
			}
		}
		return statistics.Moments(len(ids), earned, sum.InexactFloat64(), squares), nil
	}
	return arm, fmt.Errorf("unknown winner metric %q", metric)
}
