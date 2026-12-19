package broadcasts

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

// Progress is how far a sending Broadcast has got (ADR 0023). A Broadcast stays
// "sending" while it is paced, held or deferred, so the progress is derived from its
// recipients, not from a status.
type Progress struct {
	// Processed counts recipients already decided: sent, skipped or failed.
	Processed int
	// Remaining counts recipients still pending.
	Remaining int
	// EstimatedCompletion is when the last remaining recipient is expected to go out;
	// nil when it cannot be known (a hold, or nothing that limits the sending).
	EstimatedCompletion *time.Time
	// LimitedBy is what the estimate waits for: the Send cap of the Workspace (when it lets the
	// remaining recipients out later than the Provider limit would), the Provider limit of the
	// Integration, or the last due moment of a Local-time schedule (ADR 0157) when nothing else is
	// later; "" when nothing limits the sending (or it is held).
	LimitedBy Limit
}

// Limit is what sets a sending Broadcast's estimate: the two Deferral causes that pace a whole
// Broadcast, which keep the value of their cause so the two cannot drift, and the Recipients'
// local time, which no Deferral waits for.
type Limit string

const (
	// LimitSendCap is the Workspace's Send cap (ADR 0067).
	LimitSendCap Limit = Limit(deferralcause.SendCap)
	// LimitProviderLimit is the Integration's Provider limit (ADR 0023).
	LimitProviderLimit Limit = Limit(deferralcause.ProviderLimit)
	// LimitLocalTime is the last due moment of a Local-time schedule (ADR 0157): the Recipients'
	// own time sets when the send ends.
	LimitLocalTime Limit = "local_time"
)

// Due is how a Local-time schedule spread a Broadcast's sending (ADR 0157): the first and the last
// moment a Recipient is due, frozen when the plan ran, and how many Recipients are still not due
// while the Broadcast is sending. It is empty for a Broadcast scheduled by a moment.
type Due struct {
	FirstDueAt, LastDueAt *time.Time
	NotYetDueCount        int
}

// dueOf reads the Due of the Broadcast b at now.
func (m *Module) dueOf(ctx context.Context, s *ent.Scoped, b *ent.Broadcast, now time.Time) (Due, error) {
	d := Due{FirstDueAt: b.FirstDueAt, LastDueAt: b.LastDueAt}
	if b.LastDueAt == nil || b.SendState != sendstate.SendStateSending || !b.LastDueAt.After(now) {
		return d, nil
	}
	n, err := s.BroadcastRecipient().Query().
		Where(broadcastrecipient.BroadcastID(b.ID), Pending(), broadcastrecipient.DueAtGT(now)).
		Count(ctx)
	d.NotYetDueCount = n
	return d, err
}

// Detail is one Broadcast's figures and, while it is sending, its Progress, both from a
// single count of its recipients. A list of Broadcasts reads StatsOf instead: no Progress,
// two grouped queries for the page (ADR 0023).
type Detail struct {
	Stats    Stats
	Progress *Progress
	// Due is how a Local-time schedule spread the sending (ADR 0157).
	Due Due
}

// Detail reads a Broadcast's figures and, when it is sending, its Progress at now on Outbound
// send's clock.
func (m *Module) Detail(ctx context.Context, s *ent.Scoped, b *ent.Broadcast) (Detail, error) {
	figures, err := m.StatsFor(ctx, s, b)
	if err != nil {
		return Detail{}, err
	}
	now := m.now()
	d := Detail{Stats: figures[b.ID]}
	if d.Due, err = m.dueOf(ctx, s, b, now); err != nil {
		return Detail{}, err
	}
	if b.SendState != sendstate.SendStateSending {
		return d, nil
	}
	d.Progress, err = m.progressOf(ctx, s, b, d.Stats, now)
	return d, err
}

// progressOf computes the progress of a sending Broadcast from its figures. The estimate is the
// later of two: the Provider limit's, which is the last scheduled recipient job while that is still
// ahead and otherwise (jobs were deferred, or the limit was lowered mid-send) the remaining
// recipients at the current rate of its Send route; and the Send cap's, the remaining recipients
// beyond the Workspace bucket's current tokens at the Send cap per 24 hours (the planner paces by
// the Provider limit alone, so the Send cap shows only here). A hold has no estimate, recorded or
// the route's own: the source is blocked, not busy, and nothing says when it lifts.
func (m *Module) progressOf(ctx context.Context, s *ent.Scoped, b *ent.Broadcast, st Stats, now time.Time) (*Progress, error) {
	pending := st.Pending
	p := &Progress{Remaining: pending, Processed: st.Processed()}
	if pending == 0 || b.HoldReason != nil {
		return p, nil
	}
	channel := b.Channel
	route, err := m.out.Route(ctx, s, channel, b.IntegrationID)
	if err != nil {
		return nil, err
	}
	if route.Held() {
		return p, nil
	}
	switch {
	case b.LastScheduledAt != nil && b.LastScheduledAt.After(now):
		p.EstimatedCompletion, p.LimitedBy = b.LastScheduledAt, LimitProviderLimit
	case route.Interval() > 0:
		eta := now.Add(time.Duration(pending) * route.Interval())
		p.EstimatedCompletion, p.LimitedBy = &eta, LimitProviderLimit
	}
	drain, err := m.out.SendCapDrain(ctx, s, pending)
	if err != nil {
		return nil, err
	}
	if eta := now.Add(drain.Wait); drain.Capped && drain.Wait > 0 && (p.EstimatedCompletion == nil || eta.After(*p.EstimatedCompletion)) {
		p.EstimatedCompletion, p.LimitedBy = &eta, LimitSendCap
	}
	// Under a Local-time schedule the last Recipient is not due before its due moment, so the
	// estimate is never earlier; when nothing is later, the Recipients' local time sets it.
	if last := b.LastDueAt; last != nil && last.After(now) && (p.EstimatedCompletion == nil || !p.EstimatedCompletion.After(*last)) {
		p.EstimatedCompletion, p.LimitedBy = last, LimitLocalTime
	}
	return p, nil
}
