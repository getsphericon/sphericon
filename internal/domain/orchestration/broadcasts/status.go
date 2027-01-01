package broadcasts

import (
	"context"
	"time"

	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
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
type update func(*scoped.BroadcastScopedUpdate)

// change is one move of a Broadcast. A claim carries the caller's revision, a delayed job the
// schedule that queued it, and the send of a series' issue the Segment version the series pinned.
type change struct {
	trigger        trigger
	revision       *int64
	scheduledAt    *time.Time
	segmentVersion *int64
}

// scheduleHolds binds a delayed job to the schedule it was enqueued for: the guard of the resume
// moves. A mismatch is no named refusal, so the move is a bare lifecycle.ErrInvalidTransition.
func scheduleHolds(b *ent.Broadcast, c change) stateless.GuardFunc {
	return func(context.Context, ...any) bool {
		return c.scheduledAt == nil || b.ScheduledAt != nil && b.ScheduledAt.Equal(*c.scheduledAt)
	}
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
//
// A resume carries the schedule of the job that queued it, and is legal only while the Broadcast
// still has it (scheduleHolds). Entering sending from another state runs started, the entry action
// of that state, after the write that won the move; a re-plan or a re-run of sending is an internal
// transition that writes but enters nothing. A nil started is no effect: a decision without a write.
func table(b *ent.Broadcast, c change, storage lifecycle.Storage[sendstate.State], started stateless.ActionFunc) *stateless.StateMachine {
	m, rewrite := lifecycle.Loaded(b.SendState, storage.Write)
	bound := scheduleHolds(b, c)
	refuse := lifecycle.Refusing(m)
	archived := refuse.Unless(b.ArchivedAt != nil, ErrArchived)
	stale := refuse.Unless(c.revision != nil && *c.revision != b.Revision, ErrRevisionChanged)
	notSendable := refuse.Refuse(ErrNotSendable)
	notScheduled := refuse.Refuse(ErrNotScheduled)
	notSending := refuse.Refuse(ErrNotSending)
	m.Configure(sendstate.Draft).
		Permit(triggerSchedule, sendstate.Scheduled, archived, stale).
		Permit(triggerSend, sendstate.Sending, archived, stale).
		Permit(triggerPlan, sendstate.Sending).
		Ignore(triggerUnschedule, notScheduled).
		Ignore(triggerCancel, notSending)
	m.Configure(sendstate.Scheduled).
		PermitReentry(triggerSchedule, archived, stale).
		Permit(triggerSend, sendstate.Sending, archived, stale).
		Permit(triggerUnschedule, sendstate.Draft).
		Permit(triggerPlan, sendstate.Sending).
		Permit(triggerResume, sendstate.Sending, bound).
		Ignore(triggerCancel, notSending)
	sending := m.Configure(sendstate.Sending).
		Ignore(triggerSchedule, archived, notSendable).
		Ignore(triggerSend, archived, notSendable).
		Ignore(triggerUnschedule, notScheduled).
		InternalTransition(triggerPlan, rewrite).
		InternalTransition(triggerResume, rewrite, bound).
		Permit(triggerFinalize, sendstate.Sent).
		Permit(triggerFail, sendstate.Failed).
		Permit(triggerCancel, sendstate.Cancelled)
	if started != nil {
		sending.OnEntry(started)
	}
	for _, ended := range []sendstate.State{sendstate.Sent, sendstate.Failed, sendstate.Cancelled} {
		m.Configure(ended).
			Ignore(triggerSchedule, archived, notSendable).
			Ignore(triggerSend, archived, notSendable).
			Ignore(triggerUnschedule, notScheduled).
			Ignore(triggerCancel, notSending)
	}
	return m
}

type versionPin struct {
	segments  *segments.Module
	broadcast *ent.Broadcast
	change    change
}

// pinVersion writes the pin of the Segment's version that a move needs (ADR 0316): leaving draft
// arms the Broadcast and pins the Segment's latest version, returning to draft drops the pin, a
// Schedule or a Send of a scheduled Broadcast adopts the Segment's then latest version (story 13),
// and every other move (the plan and the resume of a job) keeps the pin. A draft with no Segment chosen does not leave draft
// (ErrAudienceNotChosen, ADR 0149). An archived
// Segment takes no part in new work (ADR 0100), so arming a draft that still names one is
// ErrSegmentArchived, naming it. An issue of a series inherits the version the series' Publish pinned
// (ADR 0135), whatever became of the Segment since.
func (p versionPin) pinVersion(ctx context.Context, s *scoped.Scoped, from, to sendstate.State, u *scoped.BroadcastScopedUpdate) error {
	if to == sendstate.Draft {
		u.ClearSegmentVersion()
		return nil
	}
	adopts := from == sendstate.Scheduled && (p.change.trigger == triggerSchedule || p.change.trigger == triggerSend)
	if from != sendstate.Draft && !adopts {
		return nil
	}
	if p.change.segmentVersion != nil {
		u.SetSegmentVersion(*p.change.segmentVersion)
		return nil
	}
	// The write also matches the Segment read here, so a draft re-targeted meanwhile loses the race
	// instead of pinning one Segment's version under another's id.
	seg, err := keptAudience(ctx, p.segments, s, p.broadcast)
	if err != nil {
		return err
	}
	u.Where(broadcast.SegmentID(*p.broadcast.SegmentID)).SetSegmentVersion(seg.Version)
	return nil
}

// tableOf builds the table of the Broadcast b the move c reads, over storage, with what entering
// sending does at the time at in the scope s. tableOn makes the one that does it for real.
type tableOf struct {
	build func(b *ent.Broadcast, c change, storage lifecycle.Storage[sendstate.State], s *scoped.Scoped, at time.Time) *stateless.StateMachine
	// segments is the owner of the Segment a move out of draft pins the version of (pinVersion).
	segments *segments.Module
}

// tableOn is the table of the Broadcast lifecycle whose entry into sending stamps when the send
// started and tells bus of it (orchestrationevents.BroadcastSendingStarted), in the transaction of the move.
func tableOn(bus *events.Bus, segs *segments.Module) tableOf {
	build := func(b *ent.Broadcast, c change, storage lifecycle.Storage[sendstate.State], s *scoped.Scoped, at time.Time) *stateless.StateMachine {
		return table(b, c, storage, func(ctx context.Context, _ ...any) error {
			if _, err := s.Broadcast().Update().Where(broadcast.ID(b.ID)).SetSendingStartedAt(at).Save(ctx); err != nil {
				return err
			}
			userID, err := events.UserOf(s.Actor())
			if err != nil {
				return err
			}
			return bus.PublishIn(ctx, s, &orchestrationevents.BroadcastSendingStarted{
				WorkspaceID: b.WorkspaceID, BroadcastID: b.ID, UserID: userID, OccurredAt: at,
			})
		})
	}
	return tableOf{build: build, segments: segs}
}

// fire makes one move of the Broadcast id, read here, writing set with the status: a
// compare-and-swap on the status it read. A refusal the table names is it (wrapped with
// lifecycle.ErrInvalidTransition); any other unpermitted move, or one that lost the race, is a bare
// lifecycle.ErrInvalidTransition; an unknown Broadcast is ErrNotFound. The table decides which
// moves record activity and which schedule a move needs; fire names no state.
func (newTable tableOf) fire(ctx context.Context, s *scoped.Scoped, id int64, c change, at time.Time, set update) error {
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
	return newTable.build(b, c, lifecycle.Storage[sendstate.State]{
		Write: func(ctx context.Context, from, to sendstate.State) (bool, error) {
			u := s.Broadcast().Update().
				Where(broadcast.ID(id), broadcast.SendStateEQ(from)).
				SetSendState(to)
			if c.scheduledAt != nil {
				// A reschedule keeps the same status, so the status check alone cannot fence it.
				u.Where(broadcast.ScheduledAtEQ(*c.scheduledAt))
			}
			if to == sendstate.Sent {
				u.Where(windowKnown())
			}
			if set != nil {
				set(u)
			}
			pin := versionPin{segments: newTable.segments, broadcast: b, change: c}
			if err := pin.pinVersion(ctx, s, from, to, u); err != nil {
				return false, err
			}
			n, err := u.Save(ctx)
			return n > 0, err
		},
	}, s, at).FireCtx(ctx, c.trigger)
}

// load reads the Broadcast id a move starts from: ErrNotFound when the Workspace has none.
func load(ctx context.Context, s *scoped.Scoped, id int64) (*ent.Broadcast, error) {
	b, err := getWithVariants(ctx, s, id)
	return b, db.NotFoundAs(err, ErrNotFound)
}

// begin moves a Broadcast to sending for its plan (triggerPlan for a direct
// caller, triggerResume for a queued job). A claimable Broadcast is claimed; one already
// sending stays (a re-plan converges on the same recipient rows). A sent or failed one, and a
// draft for triggerResume, is lifecycle.ErrInvalidTransition and keeps its status.
func (d *Delivery) begin(ctx context.Context, s *scoped.Scoped, id int64, c change) error {
	at := d.now()
	return d.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		return tableOn(d.bus, d.segments).fire(ctx, ts, id, c, at, nil)
	})
}

// canTransition asks the same table as a write, without a write (ADR 0208).
func canTransition(ctx context.Context, b *ent.Broadcast, c change) error {
	_, err := lifecycle.Decide(ctx, func(write lifecycle.Write[sendstate.State]) *stateless.StateMachine {
		return table(b, c, lifecycle.Storage[sendstate.State]{Write: write}, nil)
	}, c.trigger)
	return err
}

// failBroadcast moves a sending Broadcast to failed, stamping when it failed.
func (d *Delivery) failBroadcast(ctx context.Context, s *scoped.Scoped, id int64, at time.Time) error {
	return tableOn(d.bus, d.segments).fire(ctx, s, id, change{trigger: triggerFail}, at, func(u *scoped.BroadcastScopedUpdate) {
		u.SetFailedAt(at)
	})
}
