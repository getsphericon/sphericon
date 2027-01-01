package outboundmessages

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/sendpolicy"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/zonejudgment"
)

// The unique constraints of the Outbound messages and their tracked links (ADR 0106): no client can
// break them.
var _ = db.Declare(
	db.Fault("outbound_messages_workspace_id_idempotency_key",
		"a claim, a Skipped decided before the claim and a failed attempt are written with ON CONFLICT DO NOTHING, and judge the row that holds the key"),
	db.Fault("outbound_messages_workspace_id_broadcast_recipient_id_key",
		"a Broadcast recipient has one message (ADR 0015) and every sender of it builds its idempotency key from the recipient: a second message under another key is two keys for one send, a writer's bug"),
	db.Fault("outbound_messages_workspace_id_automation_run_id_step_key",
		"an Enrollment's Step has one message (ADR 0015) and every sender of it builds its idempotency key from the Enrollment and the Step: a second message under another key is two keys for one send, a writer's bug"),
	db.Fault("tracked_links_token_key",
		"a short token is drawn at random and written with ON CONFLICT DO NOTHING: a draw that meets one draws again"),
)

// ErrSourceMoved is the refusal of a claim whose Automation's Topic is not the one the send was checked under, a change of it
// having committed since the send read the Automation (ADR 0276). Nothing was claimed or written; the
// caller reads the Automation again and sends under what it has now.
var ErrSourceMoved = errors.New("outbound: the sender's topic changed since the send read it")

// errKeyVanished: an insert under an idempotency key found the key taken, and then no row under it.
var errKeyVanished = errors.New("outboundmessages: the idempotency key was taken, then held no row")

// find loads the Outbound message recorded under (workspace, key), or nil.
func (m *Module) find(ctx context.Context, s *scoped.Scoped, key string) (*ent.OutboundMessage, error) {
	msg, err := s.OutboundMessage().Query().
		Where(outboundmessage.IdempotencyKey(key)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return msg, err
}

// claimAttempt keeps the window decision for this attempt. A new row and a takeover
// record the same judgement, even when the send ends before delivery.
type claimAttempt struct {
	*send

	zones zonejudgment.Judgment
}

func (call *send) attempt(window sendpolicy.Judgement) claimAttempt {
	return claimAttempt{send: call, zones: windowZones(window)}
}

// claimed is a claim Send goes on with: the claimed message and the targets it goes to.
type claimed struct {
	msg     *ent.OutboundMessage
	targets []target
}

// claim takes the right to send under req.Key to targets: it inserts the pending row before
// the provider is called (claimNew), with the targets under their Frequency caps, or decides the
// send Skipped or deferred when none is (a Result). If a row already exists (existing, from Send's replay
// check, or one that appears in a race) it is replayed when final, taken over when
// its lease has expired, and otherwise reported as ErrInProgress. A claim taken over counts nothing
// new and is not capped again: its rows have held its places since it was written (ADR 0178), and it
// goes only to those of targets it holds a place at (placedTargets).
func (call *claimAttempt) claim(ctx context.Context, s *scoped.Scoped, targets []target) (claimed, *Result, error) {
	existing := call.existing
	if existing == nil {
		n, err := call.claimNew(ctx, s, targets)
		if err != nil {
			return claimed{}, nil, err
		}
		if n.holder == nil {
			return call.decidedNew(ctx, s, n)
		}
		existing = n.holder
	}
	if existing.DeliveryState != deliverystate.Pending {
		r := replayResult(existing)
		return claimed{}, &r, nil
	}
	msg, replay, err := call.adopt(ctx, s, existing)
	if err != nil || replay != nil {
		return claimed{}, replay, err
	}
	placed, err := call.placedTargets(ctx, s, msg, targets)
	return claimed{msg: msg, targets: placed}, nil, err
}

// placedTargets is the targets a claim taken over goes to: for a message that counts, those it
// holds a place at, so a retry never reaches a Destination the cap dropped when the claim was
// written; all of them for one that does not count, or for a claim that holds no place at all
// (written before the count was).
func (call *send) placedTargets(ctx context.Context, s *scoped.Scoped, msg *ent.OutboundMessage, targets []target) ([]target, error) {
	policy := call.req.policy()
	if !policy.Counts {
		return targets, nil
	}
	places, err := call.m.caps.PlacesOf(ctx, s, msg.ID)
	if err != nil || len(places) == 0 {
		return targets, err
	}
	return lo.Filter(targets, func(t target, _ int) bool { return lo.Contains(places, t.dest) }), nil
}

// decidedNew is what claimNew decided once its transaction committed: a send deferred over the cap
// wrote no row, and its Deferral is the Result; for a new row the source's stop is asked first, so a
// stop committed meanwhile finds the row and withdraws it; else the claim goes on to its targets, or
// the Skipped decided under the locks is the Result.
func (call *send) decidedNew(ctx context.Context, s *scoped.Scoped, n newRow) (claimed, *Result, error) {
	if n.stopped != nil {
		return claimed{}, n.stopped, nil
	}
	if !n.until.IsZero() {
		return claimed{}, &Result{Outcome: Deferral, Cause: deferralcause.FrequencyCap, Until: n.until}, nil
	}
	msg, err := s.OutboundMessage().Get(ctx, n.id)
	if err != nil {
		return claimed{}, nil, err
	}
	withdrawn, err := withdrawIfStopped(ctx, s, call.req.Stopped, msg.ID, ownsClaim(msg)...)
	if err != nil || withdrawn {
		return claimed{}, withdrawnResult(withdrawn), err
	}
	return claimed{msg: msg, targets: n.targets}, nil, nil
}

// newRow is the row claimNew wrote under req.Key: a claim to targets, or, with skip, a Skipped
// decided under the locks; or, with holder, none, since holder held the key (insert); or, with
// until, none, since the send waits over the cap until then.
type newRow struct {
	id      int64
	holder  *ent.OutboundMessage
	targets []target
	stopped *Result
	until   time.Time
}

// claimNew writes the new row under req.Key in one transaction with its count (ADR 0178): a
// marketing message is checked against the Frequency cap of the Destination of each of targets, under
// the lock of each of them a cap holds (frequencycap.Module.Within, whose rule decides). A target
// over its cap is dropped, as an ineligible one is; the claim goes to the rest and counts at each of
// them. When none is left, the send is decided there (overCap), Skipped or deferred, so two sends
// cannot both take a Destination's last place; a Deferral writes no row. A message that does not
// count (sendpolicy.Kind.Counts) takes no lock, is not capped and writes no count row. The source's stop
// is asked once the transaction commits (decidedNew), so a stop committed meanwhile finds the row.
func (call *claimAttempt) claimNew(ctx context.Context, s *scoped.Scoped, targets []target) (newRow, error) {
	policy := call.req.policy()
	in := frequencycap.Claim{Channel: call.req.Channel()}
	if policy.Counts {
		in.Destinations = destinationsOf(targets)
	}
	var n newRow
	err := call.m.caps.Within(ctx, s, in, func(l *scoped.DestinationLocked, sts frequencycap.Standings) error {
		if call.req.HoldSource != nil {
			if err := call.req.HoldSource(ctx, l.Scope()); err != nil {
				return err
			}
		}
		room := lo.Filter(targets, func(t target, _ int) bool { return !sts.Over(t.dest) })
		if len(room) == 0 {
			if call.req.BeforePendingOutcome != nil {
				stop, err := call.req.BeforePendingOutcome(ctx, l.Scope())
				if err != nil || stop != nil {
					n.stopped = stop
					return err
				}
			}
			var werr error
			n, werr = call.decideOverCap(ctx, l.Scope(), sts, targets)
			return werr
		}
		count := frequencycap.CountInput{Channel: in.Channel}
		if policy.Counts {
			count.Destinations = destinationsOf(room)
		}
		id, holder, werr := call.writeClaim(ctx, l, count)
		n = newRow{id: id, holder: holder, targets: room}
		return werr
	})
	return n, err
}

// decideOverCap decides, under the locks, a send none of whose targets has a place under its
// Frequency cap (overCap): a Skipped is written under req.Key as a decided row; a Deferral writes
// none, unless another attempt wrote a row under the key since Send's replay check, which is judged
// as one found up front.
func (call *claimAttempt) decideOverCap(ctx context.Context, s *scoped.Scoped, sts frequencycap.Standings, targets []target) (newRow, error) {
	over, err := overCap(call.req, sts, targets, call.m.now())
	if err != nil {
		return newRow{}, err
	}
	if !over.Until.IsZero() {
		holder, err := call.m.find(ctx, s, call.req.Key)
		if err != nil || holder == nil {
			return newRow{until: over.Until}, err
		}
		return newRow{holder: holder}, nil
	}
	id, holder, err := call.m.insert(ctx, s, call.req, call.skippedMessage(s, over.Skip))
	if err != nil || holder != nil {
		return newRow{holder: holder}, err
	}
	result, err := call.m.decidedSkipped(ctx, s, call.req, id, over.Skip)
	return newRow{stopped: &result}, err
}

// overCap decides a send none of whose targets has a place under its Frequency cap, by the kind of
// the message (sendpolicy.OverCap), at now.
func overCap(req Request, sts frequencycap.Standings, targets []target, now time.Time) (sendpolicy.CapOutcome, error) {
	standings := lo.Map(targets, func(t target, _ int) sendpolicy.Standing {
		st := sts[t.dest]
		return sendpolicy.Standing{Period: st.Cap.Period, Release: st.Release}
	})
	return sendpolicy.OverCap(req.Kind(), standings, req.Waited.Since, now)
}

// destinationsOf is the Destination of each of targets.
func destinationsOf(targets []target) []string {
	return lo.Map(targets, func(t target, _ int) string { return t.dest })
}

// writeClaim inserts the claim under req.Key and, when it is new, counts it at in's Destinations, in
// the transaction that holds their locks: it takes the scope that stands for them, so no claim is
// written without them. An insert that loses the key writes no row: holder is judged as one found up
// front.
func (call *claimAttempt) writeClaim(ctx context.Context, l *scoped.DestinationLocked, in frequencycap.CountInput) (int64, *ent.OutboundMessage, error) {
	ls := l.Scope()
	id, holder, err := call.m.insert(ctx, ls, call.req, call.newMessage(ls))
	if err != nil || holder != nil || len(in.Destinations) == 0 {
		return id, holder, err
	}
	in.MessageID = id
	return id, nil, call.m.caps.Count(ctx, l, in)
}

// skipUnclaimed records a send Skipped before any claim (no Destination, Send-eligibility) as a
// decided Outbound message under req.Key, with the rules of a claim: a pending row already under the
// key (existing, or one an insert loses to) is adopted first, or reported in progress, and then
// Skipped; an insert that loses the key to a decided row replays that row; and the source's stop is
// asked once the row is written (Request.Stopped), so a stopped source gains no Skipped row.
func (call *claimAttempt) skipUnclaimed(ctx context.Context, s *scoped.Scoped, reason skipreason.Reason) (Result, error) {
	existing := call.existing
	if existing == nil {
		var holder *ent.OutboundMessage
		res, err := call.m.beforePendingOutcome(ctx, s, call.req, func(ts *scoped.Scoped) (Result, error) {
			id, found, err := call.m.insert(ctx, ts, call.req, call.skippedMessage(ts, reason))
			holder = found
			if err != nil || holder != nil {
				return Result{}, err
			}
			return call.m.decidedSkipped(ctx, ts, call.req, id, reason)
		})
		if err != nil || holder == nil {
			return res, err
		}
		existing = holder
	}
	if existing.DeliveryState != deliverystate.Pending {
		return replayResult(existing), nil
	}
	msg, replay, err := call.adopt(ctx, s, existing)
	if err != nil || replay != nil {
		return lo.FromPtr(replay), err
	}
	return call.m.decideOrRelease(ctx, s, call.req, msg, func(ts *scoped.Scoped) (Result, error) {
		return call.skip(ctx, ts, msg, reason)
	})
}

// decideOrRelease is beforePendingOutcome for a claim this attempt holds: one the source holds or
// has withdrawn is released.
func (m *Module) decideOrRelease(ctx context.Context, s *scoped.Scoped, req Request, msg *ent.OutboundMessage, decide func(*scoped.Scoped) (Result, error)) (Result, error) {
	res, err := m.beforePendingOutcome(ctx, s, req, decide)
	if res.Outcome == Held || res.Outcome == Withdrawn {
		m.release(ctx, s, msg)
	}
	return res, err
}

// beforePendingOutcome fences a pending recipient's decision against its source's Hold.
func (m *Module) beforePendingOutcome(ctx context.Context, s *scoped.Scoped, req Request, decide func(*scoped.Scoped) (Result, error)) (Result, error) {
	var result Result
	err := m.withinOutcome(ctx, s, func(ts *scoped.Scoped) error {
		if req.BeforePendingOutcome != nil {
			stop, err := req.BeforePendingOutcome(ctx, ts)
			if stop != nil || err != nil {
				result = lo.FromPtr(stop)
				return err
			}
		}
		var err error
		result, err = decide(ts)
		return err
	})
	return result, err
}

// decidedSkipped is the Result of a Skipped row written before any claim, once written: the source's
// stop is asked (Request.Stopped), and a stopped source has the row withdrawn.
func (m *Module) decidedSkipped(ctx context.Context, s *scoped.Scoped, req Request, id int64, reason skipreason.Reason) (Result, error) {
	withdrawn, err := withdrawIfStopped(ctx, s, req.Stopped, id, outboundmessage.DeliveryStateEQ(deliverystate.Skipped))
	if err != nil || withdrawn {
		return lo.FromPtr(withdrawnResult(withdrawn)), err
	}
	if err := m.publishOutcome(ctx, s, id, systemevent.MessageSkipped, string(reason), ""); err != nil {
		return Result{}, err
	}
	return Result{Outcome: Skipped, SkippedReason: reason, MessageID: id}, nil
}

// skippedMessage is the new Outbound message of req decided Skipped with reason before any claim.
func (call *claimAttempt) skippedMessage(s *scoped.Scoped, reason skipreason.Reason) *scoped.OutboundMessageScopedCreate {
	return call.newMessage(s).SetDeliveryState(deliverystate.Skipped).SetSkippedReason(reason)
}

// newMessage is the new Outbound message of req under its key, as a claim and a Skipped decided
// before the claim both write it: dest is the Request's own Destination ("" for none), g what the
// holds resolved.
func (call *claimAttempt) newMessage(s *scoped.Scoped) *scoped.OutboundMessageScopedCreate {
	create := s.OutboundMessage().Create().
		SetIdempotencyKey(call.req.Key).
		SetChannel(call.req.Channel()).
		SetDeliveryState(deliverystate.Pending).
		SetClaimedAt(call.m.claimTime()).
		SetLeaseEndsAt(call.m.leaseEnd())
	if call.dest != "" {
		create.SetDestination(call.dest)
	}
	if call.m.tracker != nil {
		create.SetLinkOrigin(call.m.tracker.Origin())
	}
	if call.g.as.sendingDomain != "" {
		create.SetSendingDomain(call.g.as.sendingDomain)
	}
	if contactID := call.req.contactID(); contactID != 0 {
		create.SetContactID(contactID)
	}
	stampRef(create, call.req.Ref)
	call.req.Waited.stamp(create)
	create.SetWindowZones(call.zones)
	return create
}

// insert writes create under req.Key unless a row already holds the key: id is the row written, and
// holder nil; or holder is the row that holds the key (another attempt wrote it between Send's replay
// check and now), which the caller judges exactly like one found up front. A Transactional message
// written latches the Template it references in the same write (referenced).
func (m *Module) insert(ctx context.Context, s *scoped.Scoped, req Request, create *scoped.OutboundMessageScopedCreate) (id int64, holder *ent.OutboundMessage, err error) {
	id, err = create.OnConflictColumns(outboundmessage.FieldWorkspaceID, outboundmessage.FieldIdempotencyKey).DoNothing().ID(ctx)
	inserted, err := db.Inserted(err)
	switch {
	case err != nil:
		return 0, nil, err
	case inserted:
		return id, nil, m.referenced(ctx, s, req)
	}
	holder, err = m.find(ctx, s, req.Key)
	if err != nil {
		return 0, nil, err
	}
	if holder == nil {
		return 0, nil, fmt.Errorf("%w: %q", errKeyVanished, req.Key)
	}
	return 0, holder, nil
}

// referenced latches the Template a Transactional message references (ADR 0132), through the scope
// the message is written in, so in its transaction: an edit of the Template through an Agent connection
// without mcp:send is refused from then on. Any other message references no Template.
func (m *Module) referenced(ctx context.Context, s *scoped.Scoped, req Request) error {
	ref, ok := req.Ref.(TransactionalRef)
	if !ok || ref.TemplateID == 0 {
		return nil
	}
	return m.templates.Referenced(ctx, s, ref.TemplateID)
}

// adopt takes over a pending claim another attempt left (takeOver), unless it was left behind
// after the source stopped (withdrawLeftBehind): that one is withdrawn.
func (call *claimAttempt) adopt(ctx context.Context, s *scoped.Scoped, existing *ent.OutboundMessage) (*ent.OutboundMessage, *Result, error) {
	m, req := call.m, call.req
	withdrawn, err := m.withdrawLeftBehind(ctx, s, req.Stopped, existing)
	if err != nil || withdrawn {
		return nil, withdrawnResult(withdrawn), err
	}
	if existing.HandedOverAt != nil && !m.leaseLive(existing) {
		// A lapsed claim that was handed to the provider is never taken over to be sent again.
		res, err := m.takeUnconfirmed(ctx, s, existing)
		return nil, &res, err
	}
	msg, err := call.takeOver(ctx, s, existing)
	return msg, nil, err
}

// takeUnconfirmed ends a lapsed claim that was handed to the provider Unconfirmed (ADR 0245): the
// attempt that held it is gone or too slow, and nothing tells whether the provider took the message.
// It is final and sends nothing. Of several attempts that find the claim, one records it and the
// others are told it is in progress, as a takeover's losers are.
func (m *Module) takeUnconfirmed(ctx context.Context, s *scoped.Scoped, claim *ent.OutboundMessage) (Result, error) {
	if err := m.unconfirmLapsed(ctx, s, claim); err != nil {
		return Result{}, err
	}
	return Result{Outcome: Unconfirmed, MessageID: claim.ID}, nil
}

// unconfirmLapsed moves a claim whose lease ran out and that was handed to the provider to
// Unconfirmed, fenced by its attempt and its lapsed lease. The message counts from when it was handed
// over.
func (m *Module) unconfirmLapsed(ctx context.Context, s *scoped.Scoped, claim *ent.OutboundMessage) error {
	return m.moveToOutcome(ctx, s, claim, outcomeTransition{state: deliverystate.Unconfirmed, action: systemevent.MessageUnconfirmed, reason: outcomeLeaseExpired}, []predicate.OutboundMessage{
		outboundmessage.Attempt(claim.Attempt),
		outboundmessage.HandedOverAtNotNil(),
		m.lapsed(),
	}, func(u *scoped.OutboundMessageScopedUpdate) {
		u.SetSentAt(lo.FromPtr(claim.HandedOverAt))
	})
}

// handOverResult is the Route a message is handed over through, or the Result that stopped it.
type handOverResult struct {
	route   Route
	stopped *Result
	// spent is what the final gate reserved, committed with the hand-over, on a route that rerouted
	// says is not the one reserved on before it.
	spent    providerlimit.Spent
	rerouted bool
}

// handOver records, in a write of its own that commits before the provider is called, that the
// attempt hands the message over (ADR 0245), with the Integration it goes through, so an Unconfirmed
// message counts against that Integration's Provider limit as a Sent one does. A lost fence means the
// claim was taken over meanwhile.
func (call *send) handOver(ctx context.Context, s *scoped.Scoped, msg *ent.OutboundMessage, finalGate func(*scoped.Scoped) (handOverResult, error)) (handOverResult, error) {
	route := call.g.route
	write := func(ts *scoped.Scoped, routed Route) error {
		return moveOrStale(ctx, ts, msg, triggerHandOver, func(u *scoped.OutboundMessageScopedUpdate) {
			u.SetHandedOverAt(call.m.claimTime())
			u.SetIntegrationID(routed.Integration.ID)
			if content, ok := call.req.Content.(WhatsAppContent); ok {
				u.SetWhatsappTemplateName(content.TemplateName).SetWhatsappTemplateLanguage(content.TemplateLanguage)
			}
		})
	}
	if call.req.BeforePendingOutcome == nil && finalGate == nil {
		return handOverResult{route: route}, write(s, route)
	}
	var stopped *Result
	var spent providerlimit.Spent
	var rerouted bool
	err := call.m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		if call.req.BeforePendingOutcome != nil {
			var err error
			stopped, err = call.req.BeforePendingOutcome(ctx, ts)
			if err != nil || stopped != nil {
				return err
			}
		}
		if finalGate == nil {
			return write(ts, route)
		}
		err := ts.Savepoint(ctx, func() error {
			gated, err := finalGate(ts)
			if err != nil {
				return err
			}
			route, stopped, spent, rerouted = gated.route, gated.stopped, gated.spent, gated.rerouted
			if stopped != nil {
				return errHandOverStopped
			}
			return write(ts, route)
		})
		// Savepoint joins rollback or release errors to the original error.
		// Those failures must abort the outer transaction.
		_, savepointFailed := err.(interface{ Unwrap() []error })
		if savepointFailed || !errors.Is(err, errHandOverStopped) {
			return err
		}
		var decided Result
		switch stopped.Outcome {
		case Skipped:
			decided, err = call.skip(ctx, ts, msg, stopped.SkippedReason)
		case Failed:
			decided, err = call.m.fail(ctx, ts, msg, stopped.Failure, outcomeProviderRefused)
		default:
			return nil
		}
		stopped = &decided
		return err
	})
	if err != nil {
		return handOverResult{}, err
	}
	return handOverResult{route: route, stopped: stopped, spent: spent, rerouted: rerouted}, nil
}

// errHandOverStopped rolls back the reservation when the final gate stops the call.
var errHandOverStopped = errors.New("outbound: hand-over stopped")

// unmark clears the hand-over mark of a claim whose provider call was refused for good: nothing
// reached the provider, so the claim may be dropped or retried. Best effort, as release is: a mark
// left behind ends the claim Unconfirmed when its lease runs out.
func (m *Module) unmark(ctx context.Context, s *scoped.Scoped, msg *ent.OutboundMessage) {
	err := move(ctx, s, msg, claimFence(msg), triggerUnmark, func(u *scoped.OutboundMessageScopedUpdate) { u.ClearHandedOverAt() })
	if err != nil && !errors.Is(err, lifecycle.ErrInvalidTransition) {
		slog.WarnContext(ctx, "outbound: clear the hand-over failed", "message_id", msg.ID, "err", err)
	}
}

// unconfirm records the claimed message Unconfirmed: the provider's answer never came, at, the time
// it was handed over, is when it counts from.
func (m *Module) unconfirm(ctx context.Context, s *scoped.Scoped, msg *ent.OutboundMessage, at time.Time) (Result, error) {
	if err := m.moveToOutcome(ctx, s, msg, outcomeTransition{state: deliverystate.Unconfirmed, action: systemevent.MessageUnconfirmed, reason: outcomeAnswerUnknown}, claimFence(msg),
		func(u *scoped.OutboundMessageScopedUpdate) { u.SetSentAt(at) }); err != nil {
		return Result{}, err
	}
	return Result{Outcome: Unconfirmed, MessageID: msg.ID}, nil
}

// withdrawLeftBehind withdraws a pending claim whose lease has run out when it was written after
// its source stopped (SourceStop): the withdrawal of a claim that raced the stop never finished (the
// attempt died between the claim and the question), and taking it over would send what the stop
// refused. A claim written before the stop goes on, as any claim does. A live claim is left to
// takeOver, which reports it in progress.
func (m *Module) withdrawLeftBehind(ctx context.Context, s *scoped.Scoped, stopped SourceStop, claim *ent.OutboundMessage) (bool, error) {
	if stopped == nil || m.leaseLive(claim) || claim.HandedOverAt != nil {
		// A marked claim was handed to the provider: nothing deletes it, and its lapse ends it
		// Unconfirmed (takeOver).
		return false, nil
	}
	at, err := stopped(ctx, s)
	if err != nil {
		return false, fmt.Errorf("outbound: ask whether the source stopped: %w", err)
	}
	if at == nil || claim.ClaimedAt.Before(*at) {
		return false, nil
	}
	n, err := deleteUnhanded(ctx, s, ownsClaim(claim)...)
	if err != nil {
		return false, fmt.Errorf("outbound: withdraw message %d: %w", claim.ID, err)
	}
	if n == 0 {
		return false, ErrInProgress // another attempt took the claim meanwhile: look again later
	}
	return true, nil
}

// withdrawIfStopped asks a message's source, once the message's row is written (a new claim, or a
// recipient's failure), whether it has stopped (Request.Stopped, Failure.Stopped). A stopped
// source gets the row deleted, matched by fence, and the message reports withdrawn: no row is left behind, so the
// Recipient it was for still reads as never claimed. A nil stop takes every message. The deletion
// must land: a claim left behind would be taken over once its lease runs out, unless
// withdrawLeftBehind catches it.
func withdrawIfStopped(ctx context.Context, s *scoped.Scoped, stopped SourceStop, id int64, fence ...predicate.OutboundMessage) (bool, error) {
	if stopped == nil {
		return false, nil
	}
	at, err := stopped(ctx, s)
	if err == nil && at == nil {
		return false, nil
	}
	if _, derr := deleteUnhanded(ctx, s, append(fence, outboundmessage.ID(id))...); derr != nil {
		return false, errors.Join(err, fmt.Errorf("outbound: withdraw message %d: %w", id, derr))
	}
	if err != nil {
		return false, fmt.Errorf("outbound: ask whether the source stopped: %w", err)
	}
	return true, nil
}

// withdrawnResult is the Result of a withdrawn message, nil for one that was not.
func withdrawnResult(withdrawn bool) *Result {
	if !withdrawn {
		return nil
	}
	return &Result{Outcome: Withdrawn}
}

// takeOver adopts a pending claim, but only when its lease has expired (a crashed
// or abandoned attempt). The update is conditional on the claim being exactly the
// one we read, so of several racing retries exactly one wins; everyone else, and
// any retry that finds a live claim, gets ErrInProgress. The claim takes the wait of req, the
// attempt that now holds it.
func (call *claimAttempt) takeOver(ctx context.Context, s *scoped.Scoped, existing *ent.OutboundMessage) (*ent.OutboundMessage, error) {
	m, req := call.m, call.req
	if m.leaseLive(existing) {
		return nil, ErrInProgress
	}
	// The fence holds in the write itself, not only in what was read: a slow holder may have written
	// its hand-over since, and a claim handed over is never taken over to be sent again.
	fence := append(claimFence(existing),
		outboundmessage.HandedOverAtIsNil(),
		m.lapsed(),
	)
	take := func(ts *scoped.Scoped) error {
		return move(ctx, ts, existing, fence, triggerTakeOver, func(u *scoped.OutboundMessageScopedUpdate) {
			u.AddAttempt(1).SetLeaseEndsAt(m.leaseEnd())
			req.Waited.restamp(u)
			u.SetWindowZones(call.zones)
			restampSource(u, req.Ref)
		})
	}
	var err error
	if req.HoldSource == nil {
		err = take(s)
	} else {
		// The sender is held, and compared with the Topic the attempt was checked under, in the
		// transaction of the takeover as in a new claim's (ErrSourceMoved): a Topic given to the
		// Automation since the attempt read it must not be sent under the source it read.
		err = m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
			if err := req.HoldSource(ctx, ts); err != nil {
				return err
			}
			return take(ts)
		})
	}
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil, ErrInProgress
	}
	if err != nil {
		return nil, err
	}
	return s.OutboundMessage().Get(ctx, existing.ID)
}

// restampSource writes the Sending source of ref on a claim an attempt takes over, as stampRef does
// on a new one: the attempt that holds it now checks the message's eligibility under ref's source and
// signs its link with it, so the row says the same (ADR 0276: a Topic added to the Automation since
// the claim was written). A message of a mode with no source keeps what it has.
func restampSource(u *scoped.OutboundMessageScopedUpdate, ref Ref) {
	src := ref.mode().Source()
	if src.IsZero() {
		return
	}
	u.SetSendingSource(src.Kind())
	if id := src.TopicRef(); id != nil {
		u.SetTopicID(*id)
	} else {
		u.ClearTopicID()
	}
}

// claimTime is the module's "now" at the precision the database stores (microseconds).
func (m *Claims) claimTime() time.Time { return m.now().Truncate(time.Microsecond) }

// leaseEnd is when a lease taken now ends (ADR 0245).
func (m *Claims) leaseEnd() time.Time { return m.claimTime().Add(m.lease) }

// lapsed is the fence of a claim no attempt holds: released, or with its lease run out.
func (m *Claims) lapsed() predicate.OutboundMessage {
	return outboundmessage.Or(outboundmessage.LeaseEndsAtIsNil(), outboundmessage.LeaseEndsAtLTE(m.now()))
}

// ownsClaim is the fence for every write an attempt makes to its own claim: the row must
// still be pending AND still carry the attempt number the attempt holds. An
// attempt that outlived its lease and was taken over matches nothing, so it can never
// record a result, release a claim or delete a row that now belongs to someone else.
func ownsClaim(msg *ent.OutboundMessage) []predicate.OutboundMessage {
	return append([]predicate.OutboundMessage{
		outboundmessage.ID(msg.ID),
		outboundmessage.DeliveryStateEQ(deliverystate.Pending),
	}, claimFence(msg)...)
}

// claimFence is the attempt number alone: the status condition of a move comes from the lifecycle.
func claimFence(msg *ent.OutboundMessage) []predicate.OutboundMessage {
	return []predicate.OutboundMessage{outboundmessage.Attempt(msg.Attempt)}
}

// release hands the claim back after a definite provider failure (the call
// returned), clearing the hand-over mark with the lease, so the next attempt may retry immediately instead of waiting out the
// lease. Best effort: if it fails, the lease expires on its own.
func (m *Module) release(ctx context.Context, s *scoped.Scoped, msg *ent.OutboundMessage) {
	err := move(ctx, s, msg, claimFence(msg), triggerRelease, func(u *scoped.OutboundMessageScopedUpdate) {
		u.ClearLeaseEndsAt().ClearHandedOverAt()
	})
	if err != nil && !errors.Is(err, lifecycle.ErrInvalidTransition) {
		slog.WarnContext(ctx, "outbound: release claim failed", "message_id", msg.ID, "err", err)
	}
}

// releaseAfterProviderRefusal makes the returned recipient visible to the content threshold
// before any worker can hand it over again. The source fence still protects the release when a
// different recipient already put the Broadcast on Hold.
func (m *Module) releaseAfterProviderRefusal(ctx context.Context, s *scoped.Scoped, req Request, msg *ent.OutboundMessage) error {
	if req.BeforePendingOutcome == nil || msg.BroadcastID == nil {
		m.release(ctx, s, msg)
		return nil
	}
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		if _, err := req.BeforePendingOutcome(ctx, ts); err != nil {
			return err
		}
		if err := moveOrStale(ctx, ts, msg, triggerRelease, func(u *scoped.OutboundMessageScopedUpdate) {
			u.ClearLeaseEndsAt().ClearHandedOverAt()
		}); err != nil {
			return err
		}
		return m.bus.PublishIn(ctx, ts, &sendingevents.SmsBroadcastContentChanged{WorkspaceID: s.WorkspaceID(), BroadcastID: *msg.BroadcastID, ObservedAt: m.now()})
	})
}

// deleteUnhanded deletes the messages fence matches, never one with the hand-over mark (ADR 0245),
// and counts them.
func deleteUnhanded(ctx context.Context, s *scoped.Scoped, fence ...predicate.OutboundMessage) (int, error) {
	return s.OutboundMessage().Delete().Where(append(fence, outboundmessage.HandedOverAtIsNil())...).Exec(ctx)
}

// dropClaim deletes the claimed message so the retry of a Held or Deferred send starts clean
// (deleteUnhanded).
// Best effort: if it fails, the claim's lease runs out and the retry takes over.
func (call *send) dropClaim(ctx context.Context, s *scoped.Scoped, msg *ent.OutboundMessage) {
	if _, err := deleteUnhanded(ctx, s, ownsClaim(msg)...); err != nil {
		slog.WarnContext(ctx, "outbound: drop claim failed", "message_id", msg.ID, "err", err)
	}
}

// skip records the claimed message Skipped with its reason.
func (call *send) skip(ctx context.Context, s *scoped.Scoped, msg *ent.OutboundMessage, reason skipreason.Reason) (Result, error) {
	// A lost fence means the claim was taken over while we worked.
	if err := call.m.moveToOutcome(ctx, s, msg, outcomeTransition{state: deliverystate.Skipped, action: systemevent.MessageSkipped, reason: string(reason)}, claimFence(msg),
		func(u *scoped.OutboundMessageScopedUpdate) { u.SetSkippedReason(reason) }); err != nil {
		return Result{}, err
	}
	return Result{Outcome: Skipped, SkippedReason: reason, MessageID: msg.ID}, nil
}

// fail records the claimed message Failed with what it failed with.
func (m *Module) fail(ctx context.Context, s *scoped.Scoped, msg *ent.OutboundMessage, failure, kind string) (Result, error) {
	if err := m.moveToOutcome(ctx, s, msg, outcomeTransition{state: deliverystate.Failed, action: systemevent.MessageFailed, reason: kind}, claimFence(msg),
		func(u *scoped.OutboundMessageScopedUpdate) { u.SetFailure(failure) }); err != nil {
		return Result{}, err
	}
	return Result{Outcome: Failed, Failure: failure, MessageID: msg.ID}, nil
}

// windowZones is how the Sending window judged a send, as its message keeps it (ADR 0134): by no
// window, in no zone, in one, or in several.
func windowZones(j sendpolicy.Judgement) zonejudgment.Judgment {
	switch {
	case !j.Windowed:
		return zonejudgment.Unjudged
	case j.Zones == 0:
		return zonejudgment.NoZone
	case j.Zones == 1:
		return zonejudgment.OneZone
	}
	return zonejudgment.SeveralZones
}
