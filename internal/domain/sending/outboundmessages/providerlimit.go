package outboundmessages

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/dailylimit"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
)

// capacity is what a message through r spends from: the Provider limit of its Connection, shared by
// every Integration through it (ADR 0327), and the Integration's own (ADR 0403). A route with no
// Integration has no Provider limit.
func capacity(r Route) providerlimit.Reservation {
	var res providerlimit.Reservation
	if r.Integration != nil {
		res.IntegrationID, res.ConnectionID, res.Limits = r.Integration.ID, lo.FromPtr(r.Integration.ConnectionID), r.Limits
	}
	return res
}

// SlotWait waits for the slot a send took under a Provider limit per second (ADR 0409); it returns
// early with ctx's error.
type SlotWait func(ctx context.Context, d time.Duration) error

// sleep is the SlotWait of a running Instance.
func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Pause runs wait with nothing held that the caller of a send holds around it (a transaction, a
// row's lock) and takes it again after. An error means the send does not go: wait's own, or
// lifecycle.ErrInvalidTransition when what the send is for ended meanwhile.
type Pause func(ctx context.Context, wait func(context.Context) error) error

// pause waits through the caller's Pause, or as it is for a caller that holds nothing.
func (call *send) pause(ctx context.Context, slot time.Duration) error {
	wait := func(ctx context.Context) error { return call.m.wait(ctx, slot) }
	if call.req.Pause == nil {
		return wait(ctx)
	}
	return call.req.Pause(ctx, wait)
}

// awaitSlot waits, before the hand-over, for the slot the claim c took, and asks again what may have
// stopped the send meanwhile: a Hold, a Cancel of its source that came during the wait and the
// Send-eligibility of its targets. It returns the targets the message still goes to, or the Result that
// stops it. A Skipped is not yet recorded on the claim.
func (call *send) awaitSlot(ctx context.Context, s *ent.Scoped, c claimed, slot time.Duration) ([]target, *Result, error) {
	if err := call.pause(ctx, slot); err != nil {
		return nil, nil, fmt.Errorf("outbound: wait for a slot: %w", err)
	}
	ws, err := workspace(ctx, s)
	if err != nil {
		return nil, nil, err
	}
	g, err := call.m.gate(ctx, s, ws, call.req.Content, call.req.IntegrationID)
	if err != nil {
		return nil, nil, err
	}
	if g.hold != "" {
		return nil, &Result{Outcome: Held, Hold: g.hold}, nil
	}
	if call.req.Stopped != nil {
		// A claim written before a Cancel goes on (ADR 0150), unless it still waits for its slot: nothing
		// of it was handed over.
		withdrawn, err := withdrawIfStopped(ctx, s, call.req.Stopped, c.msg.ID, ownsClaim(c.msg)...)
		if err != nil || withdrawn {
			return nil, withdrawnResult(withdrawn), err
		}
	}
	eligible, skip, err := call.m.eligibleTargets(ctx, s, call.req, call.g.route, c.targets)
	if err != nil {
		return nil, nil, err
	}
	if len(eligible) == 0 {
		return nil, &Result{Outcome: Skipped, SkippedReason: skip}, nil
	}
	if dropped := lo.Without(c.targets, eligible...); len(dropped) > 0 {
		if err := call.drop(ctx, s, c.msg, dropped, eligible); err != nil {
			return nil, nil, err
		}
	}
	return eligible, nil, nil
}

// drop takes the dropped targets off the claimed message msg, which goes on to kept: their places
// under the Frequency cap are freed, and the Destinations recorded on the message are kept's, so that
// it names no chat it never reached. A claim that recorded none keeps none.
func (call *send) drop(ctx context.Context, s *ent.Scoped, msg *ent.OutboundMessage, dropped, kept []target) error {
	return call.m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		for _, t := range dropped {
			if err := call.m.caps.Uncount(ctx, ts, frequencycap.UncountInput{MessageID: msg.ID, Destination: t.dest}); err != nil {
				return err
			}
		}
		update := ts.OutboundMessage().Update().Where(append(ownsClaim(msg), outboundmessage.DestinationNEQ(""))...).
			SetDestination(kept[0].dest)
		if len(kept) > 1 {
			update.SetDestinations(destinationsOf(kept))
		} else {
			update.ClearDestinations()
		}
		if _, err := update.Save(ctx); err != nil {
			return fmt.Errorf("outbound: record the destinations of message %d: %w", msg.ID, err)
		}
		return nil
	})
}

// reserve spends one message from each applicable limit: the Workspace Send cap (ADR 0067), then the
// Connection's Provider limit (ADR 0023, ADR 0327), at the module's clock. It
// returns the wait for the slot the message took under a rate per second, the shortfall when a limit is spent (how long until capacity returns and whether the Send
// cap is why), and the zero Shortfall with what was spent when the message may go (also when neither
// applies, which costs no write). A message that never defers (sendpolicy.Kind.Defers: Transactional)
// is never delayed by either, but it is spent from every limit unconditionally, so later marketing
// sends wait longer.
// A Broadcast's message leaves the Daily headroom of both free (sendpolicy.Kind.LeavesHeadroom).
func (m *Claims) reserve(ctx context.Context, s *ent.Scoped, req Request, r Route, ws *ent.Workspace) (providerlimit.Reserved, error) {
	res := capacity(r)
	res.SendCap = m.sendCaps.Of(ws)
	policy := req.policy()
	res.Broadcast = policy.LeavesHeadroom
	if !policy.Defers {
		spent, err := m.buckets.Spend(ctx, s, res)
		if err != nil {
			return providerlimit.Reserved{}, fmt.Errorf("outbound: spend send capacity: %w", err)
		}
		return providerlimit.Reserved{Spent: spent}, nil
	}
	reserved, err := m.buckets.Reserve(ctx, s, res)
	if err != nil {
		return providerlimit.Reserved{}, fmt.Errorf("outbound: reserve send capacity: %w", err)
	}
	return reserved, nil
}

// spending is what one send was counted as under the maximums per 24 hours, and what of it went out
// (ADR 0406): the message under the Send cap, and each call to the provider under the Provider limit.
type spending struct {
	message providerlimit.Spent
	// call is the call not answered yet: one Spent for each address of an email.
	call []providerlimit.Spent
	// refused are the calls the provider certainly did not take.
	refused []providerlimit.Spent
	// taken says a target took the message, or may have.
	taken bool
}

// spendingOf is the spending of a message reserved with its first call, before that call is made.
func spendingOf(reserved providerlimit.Spent) spending {
	return spending{message: reserved.UnderSendCap(), call: []providerlimit.Spent{reserved.UnderProviderLimit()}}
}

// answered settles the call under way by its classified answer: any error but messaging.ErrAmbiguous
// says the provider did not take it.
func (sp *spending) answered(err error) {
	if err == nil || errors.Is(err, messaging.ErrAmbiguous) {
		sp.taken = true
	} else {
		// A call that no executor took spent no slot at the provider.
		if errors.Is(err, messaging.ErrExecutorBusy) {
			sp.refused = append(sp.refused, sp.call...)
		} else {
			sp.refused = append(sp.refused, lo.Map(sp.call, func(c providerlimit.Spent, _ int) providerlimit.Spent { return c.Called() })...)
		}
	}
	sp.call = nil
}

// unsent is what certainly did not go out: the calls refused or never made, and the message when no
// target took it or may have.
func (sp *spending) unsent() []providerlimit.Spent {
	unsent := slices.Concat(sp.refused, sp.call)
	if !sp.taken {
		unsent = append(unsent, sp.message)
	}
	return unsent
}

// giveBack takes what of spent certainly did not go out off the maximums per 24 hours, and gives back
// the slots no call used. It runs once
// the claim is settled, so that a worker lost in between leaves the count too high and never too low.
// A failure is logged and changes nothing: the messages stay counted.
func (m *Claims) giveBack(ctx context.Context, s *ent.Scoped, messageID int64, spent *spending) {
	ctx, cancel := outliving(ctx)
	defer cancel()
	if err := m.buckets.GiveBack(ctx, s, spent.unsent()...); err != nil {
		slog.WarnContext(ctx, "outbound: give back of the send limits failed", "message_id", messageID, "err", err)
	}
}

// spendCall takes one token of the Provider limit, and returns it, for one more call to the provider
// within a message already reserved: a Channel that sends one message to several targets calls the provider
// once per target, and the limit counts calls; a copy of an email counts as one too. It never waits (the message is under way and its
// first call is made), so the bucket may go negative and later sends wait longer. The Send cap
// counts messages and is spent once, by reserve. A failed spend is logged and the call goes on:
// retrying the message would send its first call again.
func (m *Claims) spendCall(ctx context.Context, s *ent.Scoped, r Route, messageID int64) providerlimit.Spent {
	if r.Integration == nil {
		return providerlimit.Spent{}
	}
	spent, err := m.buckets.Spend(ctx, s, capacity(r))
	if err != nil {
		slog.WarnContext(ctx, "outbound: spend of the provider limit failed", "message_id", messageID, "err", err)
	}
	return spent
}

// SendCapStatus is the Send cap that applies to the Workspace ws, whose scope s is, with its sends
// over the last 24 hours at the module's clock: what the send path enforces, as its members and
// agents read it. Nil when none applies (the Workspace has none, or the Instance has no Send caps,
// whatever is stored), which costs no query.
func (m *Claims) SendCapStatus(ctx context.Context, s *ent.Scoped, ws *ent.Workspace) (*providerlimit.SendCapStatus, error) {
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
func (m *Claims) SendCapStatuses(ctx context.Context, wss []*ent.Workspace) (map[int64]*providerlimit.SendCapStatus, error) {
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

// SendCapOf is the Send cap the send path enforces on the Workspace ws, nil when none applies.
func (m *Claims) SendCapOf(ws *ent.Workspace) *int { return m.sendCaps.Of(ws) }

// BroadcastQueueInput is what the Broadcasts of one account go out under.
type BroadcastQueueInput struct {
	// Route is the account's: its Connection's Provider limit is read off it.
	Route Route
	// SendCap is the Workspace's Send cap (SendCapOf), nil for none.
	SendCap *int
	// Elsewhere is how many messages of Broadcasts through other accounts draw from the same maximums.
	Elsewhere providerlimit.Elsewhere
}

// BroadcastQueue is what the Broadcasts of in go out under, with what the limits count.
func (m *Claims) BroadcastQueue(ctx context.Context, s *ent.Scoped, in BroadcastQueueInput) (dailylimit.Queue, error) {
	res := capacity(in.Route)
	res.SendCap = in.SendCap
	queue, err := m.limits.Queue(ctx, s, res, in.Elsewhere)
	if err != nil {
		return dailylimit.Queue{}, fmt.Errorf("outbound: read what the limits count: %w", err)
	}
	return queue, nil
}
