package broadcasts

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// trigger is a move of the Broadcast lifecycle (ADR 0046).
type trigger string

const (
	triggerSchedule   trigger = "schedule"   // draft or scheduled -> scheduled, at a time
	triggerUnschedule trigger = "unschedule" // scheduled -> draft
	triggerSend       trigger = "send"       // draft or scheduled -> sending (the claim)
	triggerPlan       trigger = "plan"       // draft or scheduled -> sending; a re-plan of sending converges
	triggerResume     trigger = "resume"     // scheduled -> sending; a re-run of sending converges (a queued job)
	triggerFinalize   trigger = "finalize"   // sending -> sent
	triggerFail       trigger = "fail"       // sending -> failed
	triggerCancel     trigger = "cancel"     // sending -> cancelled (ADR 0150)
)

// update is the extra columns a move writes together with the status.
type update func(*ent.BroadcastScopedUpdate)

// machine is the Broadcast transition table: every status write of a Broadcast goes through
// it and is a compare-and-swap on the status it read. Plan is legal only before the send
// (draft, scheduled) and, as a convergent re-plan, while sending; from sent or failed it is
// an invalid transition, so a late or retried job cannot regress a finished Broadcast. Resume
// is the plan of a queued job, enqueued after the claim: it is not legal from draft, so an
// unschedule that lands after the job was queued is not undone by it. Cancel ends a sending
// Broadcast, held or not, in cancelled (ADR 0150), final like sent and failed: a plan or a
// finalize that lands after it is refused, so a job queued before it cannot revive the send.
func machine(s *ent.Scoped, id int64, at time.Time, set update) *stateless.StateMachine {
	m := lifecycle.New(lifecycle.Storage[broadcast.Status]{
		Read: func(ctx context.Context) (broadcast.Status, error) {
			b, err := s.Broadcast().Get(ctx, id)
			if err != nil {
				return "", db.NotFoundAs(err, ErrNotFound)
			}
			return b.Status, nil
		},
		Write: func(ctx context.Context, from, to broadcast.Status) (bool, error) {
			u := s.Broadcast().Update().
				Where(broadcast.ID(id), broadcast.StatusEQ(from)).
				SetStatus(to)
			if to == broadcast.StatusSending && from != to {
				u.SetSendingStartedAt(at)
			}
			if set != nil {
				set(u)
			}
			if err := copyCondition(ctx, s, id, from, to, u); err != nil {
				return false, err
			}
			n, err := u.Save(ctx)
			return n > 0, err
		},
	})
	m.Configure(broadcast.StatusDraft).
		Permit(triggerSchedule, broadcast.StatusScheduled).
		Permit(triggerSend, broadcast.StatusSending).
		Permit(triggerPlan, broadcast.StatusSending)
	m.Configure(broadcast.StatusScheduled).
		PermitReentry(triggerSchedule).
		Permit(triggerUnschedule, broadcast.StatusDraft).
		Permit(triggerSend, broadcast.StatusSending).
		Permit(triggerPlan, broadcast.StatusSending).
		Permit(triggerResume, broadcast.StatusSending)
	m.Configure(broadcast.StatusSending).
		PermitReentry(triggerPlan).
		PermitReentry(triggerResume).
		Permit(triggerFinalize, broadcast.StatusSent).
		Permit(triggerFail, broadcast.StatusFailed).
		Permit(triggerCancel, broadcast.StatusCancelled)
	m.Configure(broadcast.StatusSent)
	m.Configure(broadcast.StatusFailed)
	m.Configure(broadcast.StatusCancelled)
	return m
}

// copyCondition writes the copy of the Segment's Condition that a move needs (ADR 0065): leaving
// draft arms the Broadcast and takes the copy, returning to draft drops it, and every other move
// (a reschedule included) keeps it. A draft with no Segment chosen does not leave draft
// (ErrAudienceNotChosen, ADR 0202). An archived
// Segment takes no part in new work (ADR 0100), so arming a draft that still names one is
// ErrSegmentArchived, naming it.
func copyCondition(ctx context.Context, s *ent.Scoped, id int64, from, to broadcast.Status, u *ent.BroadcastScopedUpdate) error {
	if to == broadcast.StatusDraft {
		u.ClearCondition()
		return nil
	}
	if from != broadcast.StatusDraft {
		return nil
	}
	b, err := s.Broadcast().Get(ctx, id)
	if err != nil {
		return err
	}
	// The write also matches the Segment read here, so a draft re-targeted meanwhile loses the race
	// instead of pairing one Segment's copy with another as provenance.
	if b.SegmentID == nil {
		return ErrAudienceNotChosen
	}
	seg, err := keptSegment(ctx, s, *b.SegmentID)
	if err != nil {
		return err
	}
	u.Where(broadcast.SegmentID(*b.SegmentID)).SetCondition(&seg.Condition)
	return nil
}

// fire makes one move of the Broadcast, writing set with the status. An unpermitted move, or
// one that lost the race, is lifecycle.ErrInvalidTransition; an unknown Broadcast is ErrNotFound.
func fire(ctx context.Context, s *ent.Scoped, id int64, t trigger, at time.Time, set update) error {
	return machine(s, id, at, set).FireCtx(ctx, t)
}

// begin moves a Broadcast to sending for its plan, by trigger t (triggerPlan for a direct
// caller, triggerResume for a queued job). A claimable Broadcast is claimed; one already
// sending stays (a re-plan converges on the same recipient rows). A sent or failed one, and a
// draft for triggerResume, is lifecycle.ErrInvalidTransition and keeps its status.
func begin(ctx context.Context, s *ent.Scoped, id int64, t trigger, at time.Time) error {
	return fire(ctx, s, id, t, at, nil)
}

// canBegin reports begin's verdict without writing: nil, ErrNotFound, or
// lifecycle.ErrInvalidTransition.
func canBegin(ctx context.Context, s *ent.Scoped, id int64, t trigger) error {
	m := machine(s, id, time.Time{}, nil)
	ok, err := m.CanFireCtx(ctx, t)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: %s is not permitted from the Broadcast's status", lifecycle.ErrInvalidTransition, t)
	}
	return nil
}

// fail moves a sending Broadcast to failed, stamping when it failed.
func fail(ctx context.Context, s *ent.Scoped, id int64, at time.Time) error {
	return fire(ctx, s, id, triggerFail, at, func(u *ent.BroadcastScopedUpdate) {
		u.SetFailedAt(at)
	})
}

// notSendable maps a refused claim to the API's 409 sentinel, keeping the lifecycle error in the chain.
func notSendable(err error) error {
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return fmt.Errorf("%w: %w", ErrNotSendable, err)
	}
	return err
}
