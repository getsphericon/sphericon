package outboundmessages

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
)

func (m *Module) capacity(ctx context.Context, s *ent.Scoped, r Route) (providerlimit.Reservation, error) {
	var res providerlimit.Reservation
	if r.Integration == nil {
		return res, nil
	}
	res.IntegrationID, res.Limits = r.Integration.ID, r.Limits
	if r.Integration.ConnectionID != nil {
		res.ConnectionID = *r.Integration.ConnectionID
		limits, err := m.limits.AccountLimits(ctx, s, res.ConnectionID)
		if err != nil {
			return res, fmt.Errorf("outbound: read account quota: %w", err)
		}
		res.AccountLimits = limits
	}
	return res, nil
}

// reserve takes one token from each applicable limit: the Integration, the shared Connection
// quota (ADR 0023), and the Workspace Send cap (ADR 0067), at the module's clock. It
// returns the shortfall when a limit is spent (how long until capacity returns and whether the Send
// cap is why), and the zero Shortfall when the message may go (also when neither applies, which
// costs no write). A message that never defers (sendpolicy.Kind.Defers: Transactional) is never delayed
// by either, but it is spent from every bucket unconditionally, so they may go negative and later
// marketing sends wait longer. A route with no Integration row (a test double) has no Provider
// limit; its Workspace's Send cap still applies.
func (m *Module) reserve(ctx context.Context, s *ent.Scoped, req Request, r Route, ws *ent.Workspace) (providerlimit.Shortfall, error) {
	res, err := m.capacity(ctx, s, r)
	if err != nil {
		return providerlimit.Shortfall{}, err
	}
	res.SendCap = m.sendCaps.Of(ws)
	policy := req.policy()
	if !policy.Defers {
		if err := m.buckets.Spend(ctx, s, res); err != nil {
			return providerlimit.Shortfall{}, fmt.Errorf("outbound: spend send capacity: %w", err)
		}
		return providerlimit.Shortfall{}, nil
	}
	short, err := m.buckets.Reserve(ctx, s, res)
	if err != nil {
		return providerlimit.Shortfall{}, fmt.Errorf("outbound: reserve send capacity: %w", err)
	}
	return short, nil
}

// spendCall takes one token of the Provider limit for one more call to the provider within a
// message already reserved: a Channel that sends one message to several targets calls the provider
// once per target, and the limit counts calls. It never waits (the message is under way and its
// first call is made), so the bucket may go negative and later sends wait longer. The Send cap
// counts messages and is spent once, by reserve. A failed spend is logged and the call goes on:
// retrying the message would send its first call again.
func (m *Module) spendCall(ctx context.Context, s *ent.Scoped, r Route, messageID int64) {
	if r.Integration == nil {
		return
	}
	res, err := m.capacity(ctx, s, r)
	if err == nil {
		err = m.buckets.Spend(ctx, s, res)
	}
	if err != nil {
		slog.WarnContext(ctx, "outbound: spend of the provider limit failed", "message_id", messageID, "err", err)
	}
}

// SendCapStatus is the Send cap that applies to the Workspace ws, whose scope s is, with its sends
// over the last 24 hours at the module's clock: what the send path enforces, as its members and
// agents read it. Nil when none applies (the Workspace has none, or the Instance has no Send caps,
// whatever is stored), which costs no query.
func (m *Module) SendCapStatus(ctx context.Context, s *ent.Scoped, ws *ent.Workspace) (*providerlimit.SendCapStatus, error) {
	perDay := m.sendCaps.Of(ws)
	if perDay == nil {
		return nil, nil
	}
	sent, err := m.limits.SentLast24h(ctx, s)
	if err != nil {
		return nil, fmt.Errorf("outbound: count the sends of the last 24 hours: %w", err)
	}
	return &providerlimit.SendCapStatus{PerDay: *perDay, Sent24h: sent}, nil
}

// SendCapStatuses is SendCapStatus of each Workspace of wss, by Workspace id, whose sends it reads in
// one query for all of them. A Workspace to which no Send cap applies is absent, and with none
// applying to any, no query is run.
func (m *Module) SendCapStatuses(ctx context.Context, wss []*ent.Workspace) (map[int64]*providerlimit.SendCapStatus, error) {
	type capped struct {
		ws     *ent.Workspace
		perDay int
	}
	var cappedWs []capped
	for _, ws := range wss {
		if perDay := m.sendCaps.Of(ws); perDay != nil {
			cappedWs = append(cappedWs, capped{ws: ws, perDay: *perDay})
		}
	}
	sent, err := m.limits.SentLast24hOf(ctx, lo.Map(cappedWs, func(c capped, _ int) int64 { return c.ws.ID }))
	if err != nil {
		return nil, fmt.Errorf("outbound: count the sends of the last 24 hours: %w", err)
	}
	return lo.SliceToMap(cappedWs, func(c capped) (int64, *providerlimit.SendCapStatus) {
		return c.ws.ID, &providerlimit.SendCapStatus{PerDay: c.perDay, Sent24h: sent[c.ws.ID]}
	}), nil
}

// SendCapWait is how long the Workspace's Send cap holds back the messages SendCapDrain was asked
// about.
type SendCapWait struct {
	// Wait is how long the bucket takes, from the module's now, to let them out: zero when it
	// holds them all.
	Wait time.Duration
	// Capped is false when no Send cap applies (none is set, or the Instance has none), so nothing
	// but the Provider limit paces the Workspace's sends.
	Capped bool
	// PerDay is the Send cap in messages per 24 hours, zero when none applies.
	PerDay int
}

// SendCapDrain is how long the Workspace's Send cap (ADR 0067) takes, from the module's clock, to
// let n more messages out.
func (m *Module) SendCapDrain(ctx context.Context, s *ent.Scoped, n int) (SendCapWait, error) {
	ws, err := m.workspace(ctx, s)
	if err != nil {
		return SendCapWait{}, err
	}
	sendCap := m.sendCaps.Of(ws)
	if sendCap == nil {
		return SendCapWait{}, nil
	}
	wait, err := m.limits.SendCapDrain(ctx, s, providerlimit.DrainInput{SendCap: *sendCap, N: n, At: m.now()})
	if err != nil {
		return SendCapWait{}, fmt.Errorf("outbound: read the send cap bucket: %w", err)
	}
	return SendCapWait{Wait: wait, Capped: true, PerDay: *sendCap}, nil
}
