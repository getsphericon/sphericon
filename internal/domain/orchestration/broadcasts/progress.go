package broadcasts

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/dailylimit"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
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
	// ResumesAt is about when sending goes on while the Broadcasts have used their part of a maximum
	// per 24 hours (ADR 0406); nil while none is waited for.
	ResumesAt *time.Time
	// LimitedBy is the limit ResumesAt waits for, and with none what the estimate waits for: the Send
	// cap of the Workspace, the Provider limit of the Connection (the stricter of the two), or the
	// last due moment of a Local-time schedule (ADR 0157) when nothing else is later; "" when nothing
	// limits the sending (or it is held).
	LimitedBy Limit
}

// Limit is what sets a sending Broadcast's estimate: the two Deferral causes that pace a whole
// Broadcast (the Send cap and the Provider limit), and the Recipients' local time, which no
// Deferral waits for. Its value never leaves the process as a string: the contract's
// SiteBroadcastLimit is mapped from it by member.
type Limit string

const (
	// LimitSendCap is the Workspace's Send cap (ADR 0067).
	LimitSendCap Limit = "send_cap"
	// LimitProviderLimit is the Integration's Provider limit (ADR 0023).
	LimitProviderLimit Limit = "provider_limit"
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
	if b.LastDueAt == nil || b.SendState != sendstate.Sending || !b.LastDueAt.After(now) {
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
	if b.SendState != sendstate.Sending {
		return d, nil
	}
	d.Progress, err = m.progressOf(ctx, s, b, d, now)
	return d, err
}

// progressOf computes the progress of a sending Broadcast from its figures. The estimate is what the
// limits let out (dailylimit.Queue.Last) of its remaining recipients and those of the other sending
// Broadcasts under the same limits, never before the last send the plan expects or the last due moment
// of a Local-time schedule. The Automation and Transactional sends still to come are not guessed. A
// hold has no estimate, recorded or the route's own: the source is blocked, not busy, and nothing says
// when it lifts.
func (m *Module) progressOf(ctx context.Context, s *ent.Scoped, b *ent.Broadcast, d Detail, now time.Time) (*Progress, error) {
	p := &Progress{Remaining: d.Stats.Pending, Processed: d.Stats.Processed()}
	if p.Remaining == 0 || b.HoldReason != nil {
		return p, nil
	}
	route, err := m.out.Route(ctx, s, b.Channel, b.IntegrationID)
	if err != nil {
		return nil, err
	}
	if route.Held() {
		return p, nil
	}
	routes := accounts{}
	left, err := m.leftToSend(ctx, s, routes)
	if err != nil {
		return nil, err
	}
	account, err := routes.of(ctx, s, b)
	if err != nil {
		return nil, err
	}
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	queue, err := m.out.BroadcastQueue(ctx, s, outboundmessages.BroadcastQueueInput{
		Route: route, SendCap: m.out.SendCapOf(ws), Elsewhere: left.elsewhere(account),
	})
	if err != nil {
		return nil, err
	}
	p.estimate(b, queue, left[account.name], now)
	// Recipients whose local time has yet to come wait for it, not for the limit.
	if at, cause := queue.Opens(now); at.After(now) && d.Due.NotYetDueCount < p.Remaining {
		p.ResumesAt, p.LimitedBy = &at, limitOf(cause)
	}
	return p, nil
}

// estimate sets when the last of the n messages left to the account of the Broadcast b goes, and what
// that waits for.
func (p *Progress) estimate(b *ent.Broadcast, queue dailylimit.Queue, n int, now time.Time) {
	later := func(at *time.Time, by Limit) {
		if at != nil && at.After(lo.FromPtrOr(p.EstimatedCompletion, now)) {
			p.EstimatedCompletion, p.LimitedBy = at, by
		}
	}
	end := queue.Last(n, now)
	later(&end.At, limitOf(end.WaitedFor))
	// The last due moment is also the last scheduled one where nothing else is later.
	later(b.LastDueAt, LimitLocalTime)
	later(b.LastScheduledAt, LimitProviderLimit)
}

// limitOf is the Limit of the maximum per 24 hours cause names; the Provider limit, whose rate is all
// that is left, for "".
func limitOf(cause deferralcause.Cause) Limit {
	if cause == deferralcause.SendCap {
		return LimitSendCap
	}
	return LimitProviderLimit
}

// leftToSend is how many recipients the sending Broadcasts of a Workspace, held ones aside, still have
// to send, by the name of the account they go through (sendingAccount).
type leftToSend map[string]int

// elsewhere is how many go through the other accounts: they draw from the Workspace's Send cap and not
// from the Provider limit of account.
func (l leftToSend) elsewhere(account sendingAccount) int {
	return lo.Sum(lo.Values(l)) - l[account.name]
}

// leftToSend reads what the Workspace's sending Broadcasts have left, their accounts through routes.
func (m *Module) leftToSend(ctx context.Context, s *ent.Scoped, routes accounts) (leftToSend, error) {
	sending, err := s.Broadcast().Query().
		Where(broadcast.SendStateEQ(sendstate.Sending), broadcast.HoldReasonIsNil()).
		Select(broadcast.FieldID, broadcast.FieldChannel, broadcast.FieldIntegrationID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		BroadcastID int64 `json:"broadcast_id"`
		Count       int   `json:"count"`
	}
	if err := s.BroadcastRecipient().Query().
		Where(Pending(), broadcastrecipient.BroadcastIDIn(lo.Map(sending, func(b *ent.Broadcast, _ int) int64 { return b.ID })...)).
		GroupBy(broadcastrecipient.FieldBroadcastID).
		Aggregate(ent.Count()).
		Scan(ctx, &rows); err != nil {
		return nil, err
	}
	pending := map[int64]int{}
	for _, row := range rows {
		pending[row.BroadcastID] = row.Count
	}
	left := leftToSend{}
	for _, b := range sending {
		account, err := routes.of(ctx, s, b)
		if err != nil {
			return nil, err
		}
		left[account.name] += pending[b.ID]
	}
	return left, nil
}
