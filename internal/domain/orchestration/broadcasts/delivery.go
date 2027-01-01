package broadcasts

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/broadcastvariant"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/sendingplaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// HeldError reports that Outbound send put the source on hold, for Reason.
// Nothing was consumed: the caller defers the same work.
type HeldError struct{ Reason holdreason.Reason }

func (e *HeldError) Error() string { return "send held: " + string(e.Reason) }

// DeferredError reports that Outbound send found a send limit spent (outboundmessages.Deferral): the
// Integration's Provider limit, the Workspace's Send cap or the provider's own. Nothing was
// consumed: the caller retries the same work after Delay.
type DeferredError struct {
	// Delay is the wait the Outbound retry policy chose for this deferral (it was recorded on
	// the recipient so the backlog of later recipients can tell it is asleep).
	Delay time.Duration
	// Cause is the limit the deferral waits for.
	Cause deferralcause.Cause
	// Released says the recipient was given back to the backlog, to be queued again when the Delay
	// is over: its job is done (ADR 0398).
	Released bool
}

func (e *DeferredError) Error() string { return "send deferred: " + string(e.Cause) + " spent" }

// Delivery is the send side of the Broadcast lifecycle: one recipient at a time through
// Outbound send, the hold reason and the final settling of the Broadcast. A recipient has no
// delivery state of its own: how its send ended is its Outbound message's (ADR 0015), and it is
// pending until then. It holds no client: every call receives the Workspace-scoped client.
type Delivery struct {
	now       func() time.Time
	bus       *events.Bus
	out       *outboundmessages.Module
	audiences audiences
	segments  *segments.Module
	places    *sendingplaces.Places
}

// NewDelivery builds the delivery over the bus that records a Broadcast's start, the Outbound
// send module, the conditions module that
// resolves its audience (ADR 0347: it reads the Event and Order tests from the sets it was made to)
// and the Segments an audience is kept on.
func NewDelivery(bus *events.Bus, out *outboundmessages.Module, conditions *condition.Module, segs *segments.Module, now func() time.Time) *Delivery {
	return &Delivery{now: now, bus: bus, out: out, audiences: newAudiences(bus, out, conditions), segments: segs, places: sendingplaces.New(bus, recipientPlaces, now)}
}

// SendRecipient hands one recipient's email to Outbound send, then settles the Broadcast if
// that was its last pending recipient. It is idempotent: a recipient already decided is left
// alone (a stale job is just that), and the Outbound idempotency key makes a retry after a
// committed send replay the recorded result. A recipient of a cancelled Broadcast that has no
// message gets none (ADR 0150): the job is done, and a claim that raced Cancel is withdrawn.
//
// A returned error is for the job to retry (DeliverRecipient reads it): *HeldError (the source is on hold),
// *DeferredError (a send limit is spent), outboundmessages.ErrInProgress (a live claim) or a
// fault; none consumed the recipient.
func (d *Delivery) SendRecipient(ctx context.Context, s *scoped.Scoped, recipientID int64) error {
	rec, err := s.BroadcastRecipient().Get(ctx, recipientID)
	if ent.IsNotFound(err) {
		return nil // closed unsent by another run of its job (closeUnsent): nothing to send
	}
	if err != nil {
		return fmt.Errorf("load recipient %d: %w", recipientID, err)
	}
	pending, err := s.BroadcastRecipient().Query().
		Where(broadcastrecipient.ID(rec.ID), Pending()).Exist(ctx)
	if err != nil {
		return fmt.Errorf("read recipient %d: %w", recipientID, err)
	}
	if pending {
		if err := d.deliver(ctx, s, rec); err != nil {
			return err
		}
	}
	return finalize(ctx, s, d.bus, d.segments, rec.BroadcastID, d.now())
}

func (d *Delivery) deliver(ctx context.Context, s *scoped.Scoped, rec *ent.BroadcastRecipient) error {
	b, err := s.Broadcast().Get(ctx, rec.BroadcastID)
	if err != nil {
		return fmt.Errorf("load broadcast %d: %w", rec.BroadcastID, err)
	}
	if stopped, err := stopBeforeClaim(ctx, s, b, rec); stopped || err != nil {
		return err
	}
	c, err := s.Contact().Get(ctx, rec.ContactID)
	if ent.IsNotFound(err) {
		return d.closeUnsent(ctx, s, b, rec)
	}
	if err != nil {
		return fmt.Errorf("load contact %d: %w", rec.ContactID, err)
	}
	v, err := variantSent(ctx, s, rec)
	if err != nil {
		return fmt.Errorf("load the variant of recipient %d: %w", rec.ID, err)
	}
	// A Contact that lost its address (or its last Binding) since the plan is Outbound send's
	// to decide: it is Skipped no_destination, on every Channel alike.
	req, err := recipientRequest(b, v, rec, c)
	if err != nil {
		return err
	}
	req.Stopped = cancelledAt(b.ID)
	req.BeforePendingOutcome = reviewHoldBeforeDecision(b)
	switch b.Channel {
	case channels.SMS, channels.WhatsApp, channels.Telegram:
	case channels.Email:
		req.HoldSource = func(ctx context.Context, ts *scoped.Scoped) error {
			current, err := lockForReview(ctx, ts, b.ID)
			if err != nil {
				return err
			}
			if heldForBounces(current) {
				return &HeldError{Reason: holdreason.HighBounces}
			}
			return nil
		}
	}
	res, err := d.out.Send(ctx, s, req)
	if err != nil {
		return err
	}
	d.places.Observe(ctx, s, routeOf(b), res)
	if res.SkippedReason == skipreason.ContactErased {
		return d.closeUnsent(ctx, s, b, rec) // erased since it was read above
	}
	if retry := res.Retry(0, d.now()); retry.Wanted {
		return d.retryLater(ctx, s, b, rec, res)
	}
	return d.settle(ctx, s, rec, res)
}

// variantSent is the Variant recipient rec is sent (ADR 0152), else the Broadcast's one.
func variantSent(ctx context.Context, s *scoped.Scoped, rec *ent.BroadcastRecipient) (*ent.BroadcastVariant, error) {
	if rec.VariantID != nil {
		return s.BroadcastVariant().Get(ctx, *rec.VariantID)
	}
	return s.BroadcastVariant().Query().Where(broadcastvariant.BroadcastID(rec.BroadcastID)).Only(ctx)
}

// stopBeforeClaim applies the same cancellation and review rules to a send and its last attempt.
func stopBeforeClaim(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast, rec *ent.BroadcastRecipient) (bool, error) {
	if stopped, err := cancelledBefore(ctx, s, b, rec); stopped || err != nil {
		return stopped, err
	}
	if !heldForReview(b) {
		return false, nil
	}
	pending, err := s.BroadcastRecipient().Query().Where(broadcastrecipient.ID(rec.ID), notHandedOver()).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("read recipient %d: %w", rec.ID, err)
	}
	if pending {
		return true, &HeldError{Reason: *b.HoldReason}
	}
	return false, nil
}

// cancelledBefore reports whether the recipient's Broadcast b was cancelled before anything was
// claimed for it (ADR 0150): no message is created for it, sent or failed. A claim written before
// Cancel goes on (unless it waits for its slot, ADR 0409), so a recipient that has one is not stopped here. It reads b as loaded: a Cancel
// that lands after it is caught at the claim (Request.Stopped).
func cancelledBefore(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast, rec *ent.BroadcastRecipient) (bool, error) {
	if b.SendState != sendstate.Cancelled {
		return false, nil
	}
	none, err := s.BroadcastRecipient().Query().Where(broadcastrecipient.ID(rec.ID), unclaimed()).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("read recipient %d: %w", rec.ID, err)
	}
	return none, nil
}

// cancelledAt is the question a recipient's message asks of Broadcast id once its row is written
// (Request.Stopped, outboundmessages.Failure.Stopped): when it was cancelled, nil while it is not,
// so a write that raced Cancel loses.
func cancelledAt(id int64) outboundmessages.SourceStop {
	return func(ctx context.Context, s *scoped.Scoped) (*time.Time, error) {
		b, err := s.Broadcast().Query().Where(broadcast.ID(id)).Select(broadcast.FieldSendState, broadcast.FieldCancelledAt).Only(ctx)
		if err != nil {
			return nil, fmt.Errorf("read broadcast %d: %w", id, err)
		}
		if b.SendState != sendstate.Cancelled {
			return nil, nil
		}
		return b.CancelledAt, nil
	}
}

// stillSending reports whether Broadcast id still sends: the question the plan asks once its rows
// are written, so a plan that Cancel overtook schedules nothing.
func stillSending(ctx context.Context, s *scoped.Scoped, id int64) (bool, error) {
	return s.Broadcast().Query().Where(broadcast.ID(id), broadcast.SendStateEQ(sendstate.Sending)).Exist(ctx)
}

// fail ends a recipient's send of Broadcast b as Failed with cause: Outbound send records the one
// message, on b's Channel (a send that already went out stays sent). outboundmessages.ErrInProgress
// is a live claim: the caller waits and asks again.
func (d *Delivery) fail(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast, rec *ent.BroadcastRecipient, cause error) error {
	failure := recipientFailure(b, rec, cause)
	failure.Stopped = cancelledAt(rec.BroadcastID)
	failure.BeforePendingOutcome = reviewHoldBeforeDecision(b)
	res, err := d.out.FailRecipient(ctx, s, failure)
	if err != nil {
		return err
	}
	if res.Outcome == outboundmessages.Held {
		return &HeldError{Reason: res.Hold}
	}
	return d.settle(ctx, s, rec, res)
}

// settle takes what a decided Outbound outcome means for the Broadcast. The message already
// holds the recipient's outcome and its wait, so the recipient waits no more: its Deferral, if it
// had one, is cleared (ADR 0178). A send that went through lifts the Broadcast's hold, if any.
func (d *Delivery) settle(ctx context.Context, s *scoped.Scoped, rec *ent.BroadcastRecipient, res outboundmessages.Result) error {
	if rec.DeferredUntil != nil || rec.DeferralCause != nil || rec.DeferredSince != nil {
		err := s.BroadcastRecipient().UpdateOneID(rec.ID).ClearDeferredUntil().ClearDeferralCause().ClearDeferredSince().Exec(ctx)
		if err != nil {
			return fmt.Errorf("clear the deferral of recipient %d: %w", rec.ID, err)
		}
	}
	if res.Outcome != outboundmessages.Sent {
		return nil
	}
	return clearHold(ctx, s, rec.BroadcastID)
}

// retryLater is the recipient's turn when Outbound send wants a retry (a Hold or a
// Deferral): nothing was consumed, so the recipient stays pending.
func (d *Delivery) retryLater(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast, rec *ent.BroadcastRecipient, res outboundmessages.Result) error {
	if res.Outcome == outboundmessages.Held {
		// Best effort: the hold is enforced by the send path and the caller retries on the
		// HeldError either way, so a failed write only leaves the reason unrecorded.
		if !holdreason.IsReview(res.Hold) {
			if herr := setHold(ctx, s, b.ID, res.Hold); herr != nil {
				slog.WarnContext(ctx, "broadcast hold reason not recorded", "error", herr, "broadcast_id", b.ID)
			}
		}
		return &HeldError{Reason: res.Hold}
	}
	// A send limit is spent, nothing is blocked: the Broadcast stays sending with no hold
	// reason and this recipient stays pending, retried after the wait. The wait is measured on
	// the Instance clock, so the time it is due is too.
	now := d.now()
	var ahead int
	var err error
	if bound := res.Backlog(); bound > 0 {
		// Counted no further than the retry tells apart: a long backlog would cost a count of
		// every pending recipient per deferred one.
		query := s.BroadcastRecipient().Query().
			// The rest of a Split test waiting for its Winner has no job either.
			Where(notWaiting(b)...).
			Where(
				broadcastrecipient.BroadcastID(rec.BroadcastID),
				Pending(),
				broadcastrecipient.IDLT(rec.ID),
				// Only the queued ones: the backlog asks for a token when it gets a job.
				broadcastrecipient.QueueAtIsNil(),
				// Only the awake ones queue for a token; a recipient asleep on its own
				// Deferral is not ahead of this one yet.
				broadcastrecipient.Or(
					broadcastrecipient.DeferredUntilIsNil(),
					broadcastrecipient.DeferredUntilLTE(now),
				),
				// Nor is one not yet due under a Local-time schedule (ADR 0157): its job has not run.
				broadcastrecipient.Or(
					broadcastrecipient.DueAtIsNil(),
					broadcastrecipient.DueAtLTE(now),
				),
			)
		ids, cerr := query.Limit(bound).IDs(ctx)
		if cerr == nil { // the estimate only spreads retries; never fail the send over it
			ahead = len(ids)
		}
	}
	retry := res.Retry(ahead, now)
	// Best effort, like the count: it sharpens later recipients' backlog and says since when, why
	// and until when the recipient waits (ADR 0178), which the send itself does not need. Since when
	// is its first Deferral's moment, kept across the later ones.
	wait := s.BroadcastRecipient().UpdateOneID(rec.ID).SetDeferredUntil(now.Add(retry.After)).SetDeferralCause(res.Cause)
	if rec.DeferredSince == nil {
		wait.SetDeferredSince(now)
	}
	// A wait of the recipient's own may last for hours, so it goes back to the backlog and keeps no
	// job (ADR 0398). One with a message keeps its job, so that a Cancel does not leave the claim
	// with nothing to settle it.
	released := false
	if !res.Until.IsZero() {
		if released, err = s.BroadcastRecipient().Query().Where(broadcastrecipient.ID(rec.ID), unclaimed()).Exist(ctx); err != nil {
			return fmt.Errorf("read recipient %d: %w", rec.ID, err)
		}
	}
	if released {
		wait.SetQueueAt(now.Add(retry.After))
	}
	if uerr := wait.Exec(ctx); uerr != nil {
		slog.WarnContext(ctx, "broadcast recipient deferral not recorded", "error", uerr, "recipient_id", rec.ID)
		released = false // its job stays the one to send it
	}
	return &DeferredError{Delay: retry.After, Cause: res.Cause, Released: released}
}

// closeUnsent closes a recipient whose Contact is gone, erased after the plan (ADR 0021), whose
// foreign key cleared the recipient's Contact: it is never sent to, and its row goes, so it no longer
// counts as pending and the Broadcast settles without it (SendRecipient finalizes). The Erasure leaves
// the recipient to this job, queued or held: a held Broadcast's recipient is closed when the hold is
// released and its send runs again.
//
// A recipient an earlier attempt left a message for keeps its row: the message is failed instead, which
// ends the recipient's send, and the Broadcast counts it Failed.
func (d *Delivery) closeUnsent(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast, rec *ent.BroadcastRecipient) error {
	left, err := s.OutboundMessage().Query().Where(outboundmessage.BroadcastRecipientID(rec.ID)).Exist(ctx)
	if err != nil {
		return fmt.Errorf("read the message of recipient %d: %w", rec.ID, err)
	}
	if left {
		return d.fail(ctx, s, b, rec, outboundmessages.ErrContactErased)
	}
	if err := s.BroadcastRecipient().DeleteOneID(rec.ID).Exec(ctx); err != nil && !ent.IsNotFound(err) {
		return fmt.Errorf("close recipient %d: %w", rec.ID, err)
	}
	return nil
}

// giveUp records the terminal failure of a recipient whose last attempt failed with cause:
// Outbound send ends its message as Failed with the cause as its reason (a send that already
// reached the provider stays sent), and the Broadcast settles if none is left pending. A
// recipient already decided keeps its outcome.
//
// outboundmessages.ErrInProgress means another attempt still holds a live claim and may yet reach the
// provider: nothing is failed, and the job waits out the lease and gives up again.
func (d *Delivery) giveUp(ctx context.Context, s *scoped.Scoped, recipientID int64, cause error) error {
	rec, err := s.BroadcastRecipient().Get(ctx, recipientID)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	b, err := s.Broadcast().Get(ctx, rec.BroadcastID)
	if err != nil {
		return fmt.Errorf("load broadcast %d: %w", rec.BroadcastID, err)
	}
	if stopped, err := stopBeforeClaim(ctx, s, b, rec); stopped || err != nil {
		return err
	}
	if err := d.fail(ctx, s, b, rec, cause); err != nil {
		return err
	}
	return finalize(ctx, s, d.bus, d.segments, rec.BroadcastID, d.now())
}

// setHold records why a Broadcast is held: the reason Outbound send held it for, a
// Workspace-level one (holds.Reason*) or one of its source's own (outboundmessages.Hold*). The update
// refuses a reason the column does not declare. A cancelled Broadcast is held by nothing: a job
// that saw the hold before Cancel writes no reason after it. With clearHold it is the only writer
// of a transient Hold reason. A Broadcast already held for the reason is not written: each attempt of
// a held Broadcast ends here, and a write would move its revision (ADR 0119) under the person who is
// lifting the hold.
func setHold(ctx context.Context, s *scoped.Scoped, broadcastID int64, reason holdreason.Reason) error {
	_, err := s.Broadcast().Update().
		Where(broadcast.ID(broadcastID), broadcast.SendStateNEQ(sendstate.Cancelled), noReviewHold(),
			broadcast.Or(broadcast.HoldReasonIsNil(), broadcast.HoldReasonNEQ(reason))).
		SetHoldReason(reason).
		Save(ctx)
	return err
}

// noReviewHold fences the automatic Hold writes off a Broadcast waiting for review.
func noReviewHold() predicate.Broadcast {
	return broadcast.Or(broadcast.HoldReasonIsNil(), broadcast.HoldReasonNotIn(holdreason.Review()...))
}

// clearHold records that a Broadcast is no longer held. It writes only a Broadcast that holds a
// reason: every sent recipient calls it, and an unconditional write would lock and rewrite the
// Broadcast row once per recipient.
func clearHold(ctx context.Context, s *scoped.Scoped, broadcastID int64) error {
	return s.Broadcast().Update().
		Where(broadcast.ID(broadcastID), broadcast.HoldReasonNotNil(), noReviewHold()).
		ClearHoldReason().
		Exec(ctx)
}
