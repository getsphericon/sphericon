package automations

import (
	"context"
	"fmt"
	"slices"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/arrival"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A Wait for event on an open or a click (ADR 0124) waits for the first human open, or click, of
// the message the send Step it names sent to the Enrollment, with the meaning of a Branch's test of
// that message (ADR 0122). The move that reaches it decides, in its transaction, what it already
// knows (arrival.ReachedPath), and the job queued with it takes that path at once; one that does not know
// yet waits for its deadline, its job queued then (deadlinePath). An open or a click recorded
// meanwhile wakes the Enrollment (wakeOnMessage). Both move it off the Step by the compare-and-set
// on its cursor (advanceRun), so the first to commit wins. When the app cannot know whether the
// message was opened or clicked, the Step takes its unknown path, never `timed_out`: people who
// refused tracking never get the "you did not open it" resend. It keeps no copy of what arrived.

// engagementActions are the Events of an open or a click of a message: an email's open, or a
// click on any Channel that tracks them.
func engagementActions(e conditiontree.Engagement, channel channels.Channel) []string {
	var action string
	switch e {
	case conditiontree.MessageOpened:
		action = systemevent.EmailOpened
	case conditiontree.MessageClicked:
		action = systemevent.MessageClicked
	}
	capability, known := systemevent.ForAction(action)
	if !known || !capability.Allows(systemevent.UseWait, []channels.Channel{channel}) {
		return nil
	}
	return []string{action}
}

// runHeard is heardOf the message the Enrollment runID was sent, read in the transaction of the move
// that reaches the wait (arrive) with the message's row locked against a hit on it to its end. A
// hit locks the row FOR SHARE while it records its open or click (engagement.Recorder), which a
// lock FOR NO KEY UPDATE conflicts with and FOR SHARE would not: a hit that took the row first
// commits before this read, which sees its Event; one that comes after waits for the move to commit,
// and the wake of its Event then finds the Enrollment on the wait. An open in the seconds between
// the send and the Step is never left to the deadline (ADR 0124).
func runHeard(ctx context.Context, s *scoped.Scoped, runID int64, a automationstep.AwaitedMessage) (arrival.Heard, error) {
	run, err := s.AutomationRun().Get(ctx, runID)
	if err != nil {
		return arrival.Heard{}, err
	}
	_, err = s.OutboundMessage().Query().
		Where(outboundmessage.AutomationRunID(runID), outboundmessage.AutomationStepID(a.Step)).
		ForUpdate(func(o *sql.LockOptions) { o.Strength = sql.LockNoKeyUpdate }).
		IDs(ctx)
	if err != nil {
		return arrival.Heard{}, fmt.Errorf("lock the message the wait for event awaits: %w", err)
	}
	h, _, err := heardOf(ctx, s, run, a)
	return h, err
}

// awaitedBy binds the message the Wait for event st awaits to read, the fact arrival.Facts takes: a
// Step that awaits none is never asked for it.
func awaitedBy(st *automationstep.Step, read func(automationstep.AwaitedMessage) (arrival.Heard, error)) func() (arrival.Heard, error) {
	w, _ := st.Payload.(automationstep.WaitForEvent)
	awaited, _ := w.Message()
	return func() (arrival.Heard, error) { return read(awaited) }
}

// heardOf reads the message the send Step a names sent to the Enrollment run. It is engaged when
// the open or click is stamped on it or recorded as an Event of a person: the stamp is written by a
// job of its own that may not have run yet, so the recorded Event is read too, and a machine's open
// or click, or loaded history, never counts (ADR 0053). The first such Event comes with it, nil for
// none.
func heardOf(ctx context.Context, s *scoped.Scoped, run *ent.AutomationRun, a automationstep.AwaitedMessage) (arrival.Heard, *ent.Event, error) {
	msg, err := s.OutboundMessage().Query().
		Where(outboundmessage.AutomationRunID(run.ID), outboundmessage.AutomationStepID(a.Step)).
		First(ctx)
	if ent.IsNotFound(err) {
		return arrival.Heard{}, nil, nil
	}
	if err != nil {
		return arrival.Heard{}, nil, fmt.Errorf("read the message the wait for event awaits: %w", err)
	}
	h := arrival.Heard{Tracked: sentMessageOf(msg).Tracked}
	if !h.Tracked {
		return h, nil, nil // an untracked message's opens and clicks are not to be known
	}
	engaged, err := firstSatisfying(ctx, s, []predicate.Event{
		event.ContactID(run.ContactID),
		event.ActionIn(engagementActions(a.Engagement, msg.Channel)...),
		events.NamesMessageIn([]int64{msg.ID}),
		startingOccurrence(),
	})
	if err != nil {
		return arrival.Heard{}, nil, fmt.Errorf("read the engagement the wait for event awaits: %w", err)
	}
	h.Engaged = engaged != nil
	return h, engaged, nil
}

// awaitMessage runs the job of a Wait for event on an open or a click. Queued at once with the path
// the move that reached it decided, it takes that path, whatever happened since. Queued for the
// deadline its Step record keeps, it takes the path deadlinePath decides by the message as it is
// then; run early (a restart), it queues itself again for the deadline. An open or click that the
// goal or an exit matches ends the Enrollment instead (endOnArrival, ADR 0133). The move is the
// compare-and-set on the cursor, so a wake that committed first leaves this job nothing to move.
func (m *StepExecution) awaitMessage(ctx context.Context, s *scoped.Scoped, run *ent.AutomationRun, at place, w automationstep.WaitForEvent, a automationstep.AwaitedMessage) error {
	rec, err := openRecord(ctx, s, run.ID, at.step)
	if err != nil || rec == nil {
		return err
	}
	decided := rec.DecidedPathID
	if decided == nil && rec.DueAt == nil {
		return fmt.Errorf("wait for event step %s of run %d has neither a decided path nor a deadline", at.step, run.ID)
	}
	if decided == nil && rec.DueAt.After(m.now()) {
		return m.requeue(ctx, s, run.ID, automationstep.Step{ID: at.step, Payload: w}, *rec.DueAt)
	}
	h, engaged, err := heardOf(ctx, s, run, a)
	if err != nil {
		return err
	}
	if engaged != nil {
		ended, err := m.endOnArrival(ctx, s, run, engaged)
		if err != nil || ended {
			return err
		}
	}
	if decided == nil {
		decided = new(arrival.DeadlinePath(w, h))
	}
	return m.advance(ctx, s, run.ID, at, stepMove{path: &pathTaken{id: *decided}})
}

// wakeOnMessage moves down `arrived` the Enrollment standing on a Wait for event that waits for the
// open or click the Event of the Contact is, of the message the Step it names sent that Enrollment,
// while the message still counts as tracked. An Event of a machine, loaded history or any other
// Event wakes nothing, nor does one of a message no wait awaits; an Enrollment that left the Step,
// or that the deadline moved first, is left as it is.
func (m *StepExecution) wakeOnMessage(ctx context.Context, s *scoped.Scoped, contactID int64, ev Event) error {
	if ev.SourceID == "" || !events.IsEngagement(ev.Action) {
		return nil
	}
	stored, err := s.Event().Query().
		Where(event.ContactID(contactID), event.SourceID(ev.SourceID), startingOccurrence()).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	messageID, ok := events.ClickedMessageID(stored)
	if !ok {
		messageID, ok = events.OutboundMessageID(stored)
	}
	if !ok {
		return nil
	}
	msg, err := s.OutboundMessage().Query().
		Where(outboundmessage.ID(messageID), outboundmessage.AutomationRunIDNotNil(), outboundmessage.AutomationStepIDNotNil()).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !sentMessageOf(msg).Tracked {
		return nil
	}
	run, err := s.AutomationRun().Query().
		Where(automationrun.ID(*msg.AutomationRunID), automationrun.ContactID(contactID), automationrun.ProgressStateEQ(runstate.ProgressStateActive), automationrun.CurrentStepIDNotNil()).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	version, err := m.trees.loadByID(ctx, s, run.VersionID)
	if err != nil {
		return err
	}
	index := version.index
	st, ok := index.Step(*run.CurrentStepID)
	if !ok {
		return nil
	}
	w, waits := st.Payload.(automationstep.WaitForEvent)
	if !waits {
		return nil
	}
	a, onMessage := w.Message()
	if !onMessage || a.Step != *msg.AutomationStepID || !slices.Contains(engagementActions(a.Engagement, msg.Channel), stored.Action) {
		return nil
	}
	return m.advance(ctx, s, run.ID, place{index: index, step: st.ID}, stepMove{path: &pathTaken{id: w.Arrived.ID}})
}
