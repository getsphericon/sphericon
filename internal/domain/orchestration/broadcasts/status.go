package broadcasts

import (
	"context"
	"time"

	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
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

// change is one move of a Broadcast. A claim carries the caller's revision, and a delayed job
// carries the schedule that queued it.
type change struct {
	trigger     trigger
	revision    *int64
	scheduledAt *time.Time
}

// matchesSchedule binds a delayed job to the schedule it was enqueued for.
func (c change) matchesSchedule(b *ent.Broadcast) bool {
	return c.scheduledAt == nil || b.ScheduledAt != nil && b.ScheduledAt.Equal(*c.scheduledAt)
}

// table is the Broadcast transition table over b, the row its move reads, written through
// storage's compare-and-swap on the status it read. Plan is legal only before the send (draft,
// scheduled) and, as a convergent re-plan, while sending; from sent or failed it is an invalid
// transition, so a late or retried job cannot regress a finished Broadcast. Resume is the plan of
// a queued job, enqueued after the claim: it is not legal from draft, so an unschedule that lands
// after the job was queued is not undone by it. Cancel ends a sending Broadcast, held or not, in
// cancelled (ADR 0150), final like sent and failed: a plan or a finalize that lands after it is
// refused, so a job queued before it cannot revive the send.
//
// The table names the refusals a Member hears (ADR 0208), in this order: a claim of an archived
// Broadcast (ErrArchived, whatever its status), of one past draft and scheduled (ErrNotSendable,
// whatever revision it names), of one changed since the revision named (ErrRevisionChanged); an
// unschedule of one not scheduled (ErrNotScheduled); a cancel of one not sending (ErrNotSending).
// The worker's moves (plan, resume, finalize, fail) stay bare: a worker skips any refusal.
func table(b *ent.Broadcast, c change, storage lifecycle.Storage[broadcast.Status]) *stateless.StateMachine {
	m, _ := lifecycle.Loaded(b.Status, storage.Write)
	refuse := lifecycle.Refusing(m)
	archived := refuse.Unless(b.ArchivedAt != nil, ErrArchived)
	stale := refuse.Unless(c.revision != nil && *c.revision != b.Revision, ErrRevisionChanged)
	notSendable := refuse.Refuse(ErrNotSendable)
	notScheduled := refuse.Refuse(ErrNotScheduled)
	notSending := refuse.Refuse(ErrNotSending)
	m.Configure(broadcast.StatusDraft).
		Permit(triggerSchedule, broadcast.StatusScheduled, archived, stale).
		Permit(triggerSend, broadcast.StatusSending, archived, stale).
		Permit(triggerPlan, broadcast.StatusSending).
		Ignore(triggerUnschedule, notScheduled).
		Ignore(triggerCancel, notSending)
	m.Configure(broadcast.StatusScheduled).
		PermitReentry(triggerSchedule, archived, stale).
		Permit(triggerSend, broadcast.StatusSending, archived, stale).
		Permit(triggerUnschedule, broadcast.StatusDraft).
		Permit(triggerPlan, broadcast.StatusSending).
		Permit(triggerResume, broadcast.StatusSending).
		Ignore(triggerCancel, notSending)
	m.Configure(broadcast.StatusSending).
		Ignore(triggerSchedule, archived, notSendable).
		Ignore(triggerSend, archived, notSendable).
		Ignore(triggerUnschedule, notScheduled).
		PermitReentry(triggerPlan).
		PermitReentry(triggerResume).
		Permit(triggerFinalize, broadcast.StatusSent).
		Permit(triggerFail, broadcast.StatusFailed).
		Permit(triggerCancel, broadcast.StatusCancelled)
	for _, ended := range []broadcast.Status{broadcast.StatusSent, broadcast.StatusFailed, broadcast.StatusCancelled} {
		m.Configure(ended).
			Ignore(triggerSchedule, archived, notSendable).
			Ignore(triggerSend, archived, notSendable).
			Ignore(triggerUnschedule, notScheduled).
			Ignore(triggerCancel, notSending)
	}
	return m
}

// copyCondition writes the copy of the Segment's Condition that a move needs (ADR 0065): leaving
// draft arms the Broadcast and takes the copy, returning to draft drops it, and every other move
// (a reschedule included) keeps it. A draft with no Segment chosen does not leave draft
// (ErrAudienceNotChosen, ADR 0202). An archived
// Segment takes no part in new work (ADR 0100), so arming a draft that still names one is
// ErrSegmentArchived, naming it.
func copyCondition(ctx context.Context, s *ent.Scoped, b *ent.Broadcast, from, to broadcast.Status, u *ent.BroadcastScopedUpdate) error {
	if to == broadcast.StatusDraft {
		u.ClearCondition()
		return nil
	}
	if from != broadcast.StatusDraft {
		return nil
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

// fire makes one move of the Broadcast id, read here, writing set with the status: a
// compare-and-swap on the status it read. A refusal the table names is it (wrapped with
// lifecycle.ErrInvalidTransition); any other unpermitted move, or one that lost the race, is a bare
// lifecycle.ErrInvalidTransition; an unknown Broadcast is ErrNotFound. Entering sending records
// the activity in the transaction that won the move.
func fire(ctx context.Context, s *ent.Scoped, bus *events.Bus, id int64, c change, at time.Time, set update) error {
	q := s.Broadcast().QueryWithArchived().Where(broadcast.ID(id))
	if c.revision != nil {
		// A claim holds the row from its read to its write: an edit waits for it, so the revision
		// the table decides on is the one the write is fenced on, and a stale claim is named
		// (ErrRevisionChanged), never lost as a race.
		q = q.ForUpdate()
	}
	b, err := q.Only(ctx)
	if err != nil {
		return db.NotFoundAs(err, ErrNotFound)
	}
	if !c.matchesSchedule(b) {
		return lifecycle.ErrInvalidTransition
	}
	return table(b, c, lifecycle.Storage[broadcast.Status]{
		Write: func(ctx context.Context, from, to broadcast.Status) (bool, error) {
			u := s.Broadcast().Update().
				Where(broadcast.ID(id), broadcast.StatusEQ(from)).
				SetStatus(to)
			startsSending := to == broadcast.StatusSending && from != to
			if startsSending {
				u.SetSendingStartedAt(at)
			}
			if c.scheduledAt != nil {
				// A reschedule keeps the same status, so the status check alone cannot fence it.
				u.Where(broadcast.ScheduledAtEQ(*c.scheduledAt))
			}
			if set != nil {
				set(u)
			}
			if err := copyCondition(ctx, s, b, from, to, u); err != nil {
				return false, err
			}
			n, err := u.Save(ctx)
			if err != nil || n == 0 || !startsSending {
				return n > 0, err
			}
			return true, bus.RecordActivityIn(ctx, s, events.Activity{
				Kind: events.InstanceActivityBroadcastSendingStarted, OccurredAt: at,
				WorkspaceID: b.WorkspaceID, ObjectID: b.ID,
			}.WithActor(s.Actor()))
		},
	}).FireCtx(ctx, c.trigger)
}

// load reads the Broadcast id a move starts from: ErrNotFound when the Workspace has none.
func load(ctx context.Context, s *ent.Scoped, id int64) (*ent.Broadcast, error) {
	b, err := s.Broadcast().Get(ctx, id)
	return b, db.NotFoundAs(err, ErrNotFound)
}

// begin moves a Broadcast to sending for its plan (triggerPlan for a direct
// caller, triggerResume for a queued job). A claimable Broadcast is claimed; one already
// sending stays (a re-plan converges on the same recipient rows). A sent or failed one, and a
// draft for triggerResume, is lifecycle.ErrInvalidTransition and keeps its status.
func (d *Delivery) begin(ctx context.Context, s *ent.Scoped, id int64, c change) error {
	at := d.out.Now()
	return d.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return fire(ctx, ts, d.bus, id, c, at, nil)
	})
}

// canBegin is begin's verdict on the Broadcast read by the plan, without a write (ADR 0208).
func canBegin(ctx context.Context, b *ent.Broadcast, c change) error {
	if !c.matchesSchedule(b) {
		return lifecycle.ErrInvalidTransition
	}
	_, err := lifecycle.Decide(ctx, func(write lifecycle.Write[broadcast.Status]) *stateless.StateMachine {
		return table(b, c, lifecycle.Storage[broadcast.Status]{Write: write})
	}, c.trigger)
	return err
}

// failBroadcast moves a sending Broadcast to failed, stamping when it failed.
func (d *Delivery) failBroadcast(ctx context.Context, s *ent.Scoped, id int64, at time.Time) error {
	return fire(ctx, s, d.bus, id, change{trigger: triggerFail}, at, func(u *ent.BroadcastScopedUpdate) {
		u.SetFailedAt(at)
	})
}
