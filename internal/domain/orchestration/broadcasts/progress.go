package broadcasts

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/sendingplaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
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
	// LimitProviderLimit is the Connection's Provider limit (ADR 0023, ADR 0327).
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
func (m *Module) dueOf(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast, now time.Time) (Due, error) {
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
func (m *Module) Detail(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) (Detail, error) {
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
func (m *Module) progressOf(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast, d Detail, now time.Time) (*Progress, error) {
	p := &Progress{Remaining: d.Stats.Pending, Processed: d.Stats.Processed()}
	if p.Remaining == 0 || b.HoldReason != nil {
		return p, nil
	}
	// The rest of a Split test goes when its Winner is picked, which no limit tells.
	if b.TestShare != nil {
		waiting, err := s.BroadcastRecipient().Query().Where(broadcastrecipient.BroadcastID(b.ID), waitingRest(), Pending()).Exist(ctx)
		if err != nil || waiting {
			return p, err
		}
	}
	route, err := m.out.Route(ctx, s, b.Channel, b.IntegrationID)
	if err != nil {
		return nil, err
	}
	if route.Held() {
		return p, nil
	}
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	left, err := m.leftToSend(ctx, s, m.out.SendCapOf(ws))
	if err != nil {
		return nil, err
	}
	queue, batches, err := left.queueOf(ctx, s, b)
	if err != nil {
		return nil, err
	}
	until := now
	if d.Due.NotYetDueCount > 0 {
		until = *d.Due.LastDueAt
	}
	p.estimate(b, queue.Last(now, until, batches...), now)
	// Recipients whose local time has yet to come wait for it, not for the limit.
	if at, cause := queue.Opens(now); at.After(now) && d.Due.NotYetDueCount < p.Remaining {
		p.ResumesAt, p.LimitedBy = &at, limitOf(cause)
	}
	return p, nil
}

// estimate sets when the last message of the Broadcast b goes, by the end its limits give, and what that
// waits for.
func (p *Progress) estimate(b *ent.Broadcast, end dailylimit.End, now time.Time) {
	later := func(at *time.Time, by Limit) {
		if at != nil && at.After(lo.FromPtrOr(p.EstimatedCompletion, now)) {
			p.EstimatedCompletion, p.LimitedBy = at, by
		}
	}
	by := limitOf(end.WaitedFor)
	if end.OnDue && end.WaitedFor == "" {
		by = LimitLocalTime
	}
	later(&end.At, by)
	// The last due moment is also the last scheduled one where nothing else is later.
	later(b.LastDueAt, LimitLocalTime)
	later(b.LastScheduledAt, LimitProviderLimit)
}

// limitOf is the Limit of the maximum per 24 hours cause names; the Provider limit, whose rate is all
// that is left, for "". The other causes name no such maximum, and no Limit.
func limitOf(cause deferralcause.Cause) Limit {
	if cause == "" {
		return LimitProviderLimit
	}
	switch cause {
	case deferralcause.SendCap:
		return LimitSendCap
	case deferralcause.ProviderLimit:
		return LimitProviderLimit
	case deferralcause.SlowDown, deferralcause.NotAnswering, deferralcause.SendingWindow, deferralcause.FrequencyCap:
	}
	return ""
}

// leftToSend is the messages the Broadcasts of a Workspace have left to send, by the name of the
// account they go through (sendingplaces.Account), each account's Connection, and the Send cap they share.
type leftToSend struct {
	out       *outboundmessages.Module
	sendCap   *int
	routes    *sendingplaces.Accounts
	byAccount map[string][]dailylimit.Batch
	// connections is the Connection of each account of byAccount, zero with none.
	connections map[string]int64
}

// leftToSend reads what the Workspace's sending Broadcasts, held ones aside, have left under a Send cap
// of sendCap, nil for none.
func (m *Module) leftToSend(ctx context.Context, s *scoped.Scoped, sendCap *int) (*leftToSend, error) {
	sending, err := s.Broadcast().Query().
		Where(broadcast.SendStateEQ(sendstate.Sending), broadcast.HoldReasonIsNil()).
		Select(broadcast.FieldID, broadcast.FieldChannel, broadcast.FieldIntegrationID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		BroadcastID int64      `json:"broadcast_id"`
		DueAt       *time.Time `json:"due_at"`
		Count       int        `json:"count"`
	}
	if err := s.BroadcastRecipient().Query().
		Where(Pending(), broadcastrecipient.BroadcastIDIn(lo.Map(sending, func(b *ent.Broadcast, _ int) int64 { return b.ID })...)).
		// A Local-time schedule has a due moment for each time zone, any other none.
		GroupBy(broadcastrecipient.FieldBroadcastID, broadcastrecipient.FieldDueAt).
		Aggregate(ent.Count()).
		Scan(ctx, &rows); err != nil {
		return nil, err
	}
	byID := lo.KeyBy(sending, func(b *ent.Broadcast) int64 { return b.ID })
	left := &leftToSend{out: m.out, sendCap: sendCap, routes: sendingplaces.NewAccounts(), byAccount: map[string][]dailylimit.Batch{}, connections: map[string]int64{}}
	for _, row := range rows {
		if err := left.add(ctx, s, byID[row.BroadcastID], dailylimit.Batch{From: lo.FromPtr(row.DueAt), Messages: row.Count}); err != nil {
			return nil, err
		}
	}
	return left, nil
}

// add counts a batch more of the Broadcast b.
func (l *leftToSend) add(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast, batch dailylimit.Batch) error {
	account, err := l.routes.Of(ctx, s, routeOf(b))
	if err != nil {
		return err
	}
	l.byAccount[account.Name] = append(l.byAccount[account.Name], batch)
	l.connections[account.Name] = account.Connection
	return nil
}

// queueOf is what the messages of b's account go out under, and those left to it. Those of the other
// accounts draw from the Send cap, and those of the same Connection from its maximum per 24 hours too,
// each from its own moment (dailylimit says when that counts).
func (l *leftToSend) queueOf(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) (dailylimit.Queue, []dailylimit.Batch, error) {
	account, err := l.routes.Of(ctx, s, routeOf(b))
	if err != nil {
		return dailylimit.Queue{}, nil, err
	}
	route, err := l.out.Route(ctx, s, b.Channel, b.IntegrationID)
	if err != nil {
		return dailylimit.Queue{}, nil, err
	}
	var elsewhere providerlimit.Elsewhere
	for name, batches := range lo.OmitByKeys(l.byAccount, []string{account.Name}) {
		elsewhere.SendCap = append(elsewhere.SendCap, batches...)
		if account.Connection != 0 && l.connections[name] == account.Connection {
			elsewhere.Connection = append(elsewhere.Connection, batches...)
		}
	}
	queue, err := l.out.BroadcastQueue(ctx, s, outboundmessages.BroadcastQueueInput{Route: route, SendCap: l.sendCap, Elsewhere: elsewhere})
	return queue, l.byAccount[account.Name], err
}
