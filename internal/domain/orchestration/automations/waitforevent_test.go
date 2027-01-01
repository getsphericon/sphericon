package automations_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// waitTimeout is how long the Wait for event of these tests waits.
const waitTimeout = time.Hour

// waitsKeyedPaid is the Event the Automation AutomationWaitsKeyed awaits, and waitsAgainCancelled the
// one that exits AutomationWaitsAgain.
const (
	waitsKeyedPaid      = "waits_keyed_paid"
	waitsAgainCancelled = "waits_again_cancelled"
	waitsAgainStarted   = "waits_again_started"
)

// waiting is a live Automation of the fixtures, on an env whose clock the test moves, whose first Step is a
// Wait for event that tags `buyer` on arrived and `reminded` on timed out, both paths rejoining on an
// hour's wait: the ids of the Automation, the Wait for event and the first Step of each path, and the
// action its Trigger starts on. Made by waitOn it holds the fixture Enrollment (runID, of contact) that
// stands on the Wait for event, the clock at the moment it reached it.
type waiting struct {
	env                     *testhelper.TestEnv
	clock                   *testhelper.Clock
	automationID            int64
	trigger                 string
	wait, arrived, timedOut automationstep.ID
	runID                   int64
	contact                 *ent.Contact
}

// waitOnAutomation stands the fixture Automation, which waits an hour for the Events its definition names, on
// an env whose clock the test moves, with no Enrollment: a test of its entry enrolls its own, and one of its
// report reads the finished ones the fixtures hold.
func waitOnAutomation(t *testing.T, automationID int64) waiting {
	t.Helper()
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	version := liveVersionOf(t, env, automationID)
	stored := version.Steps.Steps[0]
	held := stored.Payload.(automationstep.WaitForEvent)
	return waiting{
		env: env, clock: clock, automationID: automationID, trigger: version.TriggerAction,
		wait: stored.ID, arrived: held.Arrived.Steps[0].ID, timedOut: held.TimedOut.Steps[0].ID,
	}
}

// waitOn stands the fixture Enrollment runID, which stands on its Automation's Wait for event, on an env
// whose clock the test moves, set to the moment the Enrollment reached the Wait.
func waitOn(t *testing.T, runID int64) waiting {
	t.Helper()
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	run, _ := standingOn(t, env, clock, runID)
	version := liveVersionOf(t, env, run.AutomationID)
	stored := version.Steps.Steps[0]
	held := stored.Payload.(automationstep.WaitForEvent)
	contact, err := env.Unscoped.Contact.Get(t.Context(), run.ContactID)
	require.NoError(t, err)
	return waiting{
		env: env, clock: clock, automationID: run.AutomationID, trigger: version.TriggerAction,
		wait: stored.ID, arrived: held.Arrived.Steps[0].ID, timedOut: held.TimedOut.Steps[0].ID,
		runID: runID, contact: contact,
	}
}

// enrollContact enrolls the Contact on the Trigger's Event, occurred now, and returns it and its
// Enrollment, standing on the Wait for event: a test uses it only where the entry is what it asserts.
func (w waiting) enrollContact(t *testing.T, c *ent.Contact) (contact *ent.Contact, runID int64) {
	t.Helper()
	// test writes: the Trigger's Event is the operation under test: its entry makes the Enrollment
	handStored(t, w.env, c.ID, w.trigger, collected(c.ID, w.trigger, w.clock.Now(), nil))
	run := onlyRun(t, w.env, w.automationID, c.ID)
	return c, run.ID
}

// handSendLocked stores ev as a write through an Agent connection without mcp:send stores it, with the
// send lock's mark (ADR 0132), and hands it to the Automations as its trigger job does.
func handSendLocked(t *testing.T, env *testhelper.TestEnv, contactID int64, action string, ev events.DomainEvent) {
	t.Helper()
	require.NoError(t, env.Bus.Publish(events.SendLocked(t.Context()), ev))
	stored := env.StoredEvents(t, action)
	require.NotEmpty(t, stored)
	last := stored[len(stored)-1]
	require.True(t, last.SendLocked)
	in := automations.OnEventInput{ContactID: contactID, Event: automations.Event{Action: last.Action, SourceID: *last.SourceID, OccurredAt: last.OccurredAt, SendLocked: true}}
	// test writes: OnEvent is the operation under test: the caller asserts the send-locked Event is not collected
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(t.Context(), scoped.New(env.DB, fixtures.OrScenariosID), in))
}

// timeout runs the Wait for event's job, as it runs at the clock's moment.
func (w waiting) timeout(t *testing.T, runID int64) {
	t.Helper()
	// test writes: Step is the operation under test: every caller asserts what the wait's timeout does
	require.NoError(t, testhelper.Module[*automations.StepExecution](w.env).Step(t.Context(), scoped.New(w.env.DB, fixtures.OrScenariosID), runID, w.wait))
}

// standsOn is the Step the Enrollment stands on.
func (w waiting) standsOn(t *testing.T, runID int64) automationstep.ID {
	t.Helper()
	run, err := w.env.Unscoped.AutomationRun.Get(t.Context(), runID)
	require.NoError(t, err)
	return lo.FromPtr(run.CurrentStepID)
}

// waitRecords are the Enrollment's records of the Wait for event.
func (w waiting) waitRecords(t *testing.T, runID int64) []*ent.AutomationStepRecord {
	t.Helper()
	run, err := testhelper.Module[*automations.Module](w.env).Enrollment(t.Context(), scoped.New(w.env.DB, fixtures.OrScenariosID), runID)
	require.NoError(t, err)
	return lo.Filter(run.Edges.StepRecords, func(r *ent.AutomationStepRecord, _ int) bool { return r.StepID == w.wait })
}

// waitRecord is the Enrollment's one record of the Wait for event: the test fails unless exactly
// one is stored.
func (w waiting) waitRecord(t *testing.T, runID int64) *ent.AutomationStepRecord {
	t.Helper()
	record, err := w.env.Unscoped.AutomationStepRecord.Query().
		Where(automationsteprecord.RunID(runID), automationsteprecord.StepID(w.wait)).
		Only(t.Context())
	require.NoError(t, err, "one record of the Wait for event")
	return record
}

// pathTaken is the path the Enrollment's one record of the Wait for event says it took.
func (w waiting) pathTaken(t *testing.T, runID int64) automationstep.ID {
	t.Helper()
	record := w.waitRecord(t, runID)
	return lo.FromPtr(record.PathID)
}

// heldPath is the id of the Wait for event's path the first Step of which is first.
func (w waiting) pathOf(t *testing.T, first automationstep.ID) automationstep.ID {
	t.Helper()
	live, err := testhelper.Module[*automations.Module](w.env).Get(t.Context(), scoped.New(w.env.DB, fixtures.OrScenariosID), w.automationID)
	require.NoError(t, err)
	version, _ := versioneddefinition.LiveAndDraft(live)
	held := version.Steps.Steps[0].Payload.(automationstep.WaitForEvent)
	return lo.Ternary(held.Arrived.Steps[0].ID == first, held.Arrived.ID, held.TimedOut.ID)
}

// outcome names the path the Enrollment's one record of the Wait for event says it took: "arrived"
// or "timed out".
func (w waiting) outcome(t *testing.T, runID int64) string {
	t.Helper()
	names := map[automationstep.ID]string{w.pathOf(t, w.arrived): "arrived", w.pathOf(t, w.timedOut): "timed out"}
	return names[w.pathTaken(t, runID)]
}

// Reaching a Wait for event records its deadline, the reached moment plus the timeout, on the
// Enrollment and in its Step record, and parks it there.
func TestReachingAWaitForEventRecordsItsDeadline(t *testing.T) {
	w := waitOnAutomation(t, fixtures.AutomationWaitsForOrderID)
	reached := w.clock.Now()
	bea, err := w.env.Unscoped.Contact.Get(t.Context(), fixtures.ContactOrScenariosBeaID)
	require.NoError(t, err)

	_, runID := w.enrollContact(t, bea)

	run, err := w.env.Unscoped.AutomationRun.Get(t.Context(), runID)
	require.NoError(t, err)
	record := w.waitRecord(t, runID)
	require.NotNil(t, run.ResumeAt)
	assert.Equal(t, w.wait, lo.FromPtr(run.CurrentStepID))
	assert.WithinDuration(t, reached.Add(waitTimeout), *run.ResumeAt, 0)
	assert.Equal(t, run.ResumeAt, record.DueAt, "the Step record keeps the deadline")
	assert.Nil(t, record.LeftAt)
}

// An awaited Event recorded during the wait takes `arrived` at once, and the deadline later
// changes nothing: the timeout's job finds the Enrollment moved on.
func TestAnAwaitedEventDuringTheWaitTakesArrivedAtOnce(t *testing.T) {
	w := waitOn(t, fixtures.AutomationRunWaitsForEitherID)
	c, runID := w.contact, w.runID

	w.clock.Advance(10 * time.Minute)
	// test writes: the awaited order's arrival is the operation under test: it takes `arrived` at once
	handStored(t, w.env, c.ID, "order.created", collected(c.ID, "order.created", w.clock.Now(), nil))
	onArrival := w.standsOn(t, runID)
	w.clock.Advance(waitTimeout)
	w.timeout(t, runID)

	assert.Equal(t, w.arrived, onArrival, "the arrived path's first Step")
	standsOn := w.standsOn(t, runID)
	assert.Equal(t, w.arrived, standsOn, "the deadline moved nothing")
	arrivedPath := w.pathOf(t, w.arrived)
	taken := w.pathTaken(t, runID)
	assert.Equal(t, arrivedPath, taken)
	records := w.waitRecords(t, runID)
	assert.Equal(t, automationstep.OutcomePath, lo.FromPtr(records[0].Outcome))
	assert.WithinDuration(t, w.clock.Now().Add(-waitTimeout), lo.FromPtr(records[0].LeftAt), 0, "it left when the Event arrived")
}

// With no awaited Event the Enrollment takes `timed_out` at the deadline. A restart that runs the
// job before then neither moves the Enrollment nor computes its deadline again.
func TestWithNoEventTheWaitTimesOutAtTheDeadlineAndNotBefore(t *testing.T) {
	w := waitOn(t, fixtures.AutomationRunWaitsForOrderID)
	runID := w.runID
	deadline := w.clock.Now().Add(waitTimeout)

	w.clock.Advance(waitTimeout / 2)
	w.timeout(t, runID)
	early, err := w.env.Unscoped.AutomationRun.Get(t.Context(), runID)
	require.NoError(t, err)
	w.clock.Set(deadline)
	w.timeout(t, runID)

	assert.Equal(t, w.wait, lo.FromPtr(early.CurrentStepID), "a restart before the deadline moves nothing")
	assert.WithinDuration(t, deadline, lo.FromPtr(early.ResumeAt), 0, "nor waits twice")
	standsOn := w.standsOn(t, runID)
	assert.Equal(t, w.timedOut, standsOn)
	timedOutPath := w.pathOf(t, w.timedOut)
	taken := w.pathTaken(t, runID)
	assert.Equal(t, timedOutPath, taken)
}

// An Event that occurred before the Enrollment reached the Step, the Enrollment's own triggering
// Event, a machine open, loaded history and an Event written through an Agent connection without mcp:send
// (ADR 0132) each leave the Enrollment waiting, and it times out.
func TestEventsThatDoNotCountLeaveTheEnrollmentWaiting(t *testing.T) {
	for name, c := range map[string]struct {
		run    int64
		record func(t *testing.T, w waiting, contact *ent.Contact)
	}{
		"occurred before it reached the step": {fixtures.AutomationRunWaitsForOrderID, func(t *testing.T, w waiting, contact *ent.Contact) {
			t.Helper()
			// It reached the Step a minute ago.
			// test writes: the Event arriving after the Enrollment reached the Step, occurred before it, is the operation under test
			handStored(t, w.env, contact.ID, "order.created", collected(contact.ID, "order.created", w.clock.Now().Add(-2*time.Minute), nil))
		}},
		"its own triggering event": {fixtures.AutomationRunWaitsForItsOwnTriggerID, func(t *testing.T, w waiting, contact *ent.Contact) {
			t.Helper()
			// test writes: the stored triggering Event handed to the Automations again is the operation under test
			handLast(t, w.env, contact.ID, "waits_self_created")
		}},
		"a machine open": {fixtures.AutomationRunWaitsForOpenID, func(t *testing.T, w waiting, contact *ent.Contact) {
			t.Helper()
			// test writes: the machine open's arrival is the operation under test
			handStored(t, w.env, contact.ID, systemevent.EmailOpened, &sendingevents.EmailEngagement{
				Action: systemevent.EmailOpened, WorkspaceID: fixtures.OrScenariosID, ContactID: contact.ID, Email: lo.FromPtr(contact.Email).String(),
				OutboundMessageID: fixtures.OutboundMessageOrScenariosAdaID, Machine: true,
			})
		}},
		"loaded history": {fixtures.AutomationRunWaitsForOrderID, func(t *testing.T, w waiting, contact *ent.Contact) {
			t.Helper()
			// test writes: the Event loaded as history is the operation under test
			handStoredAs(t, w.env, contact.ID, "order.created", events.Backfill(), collected(contact.ID, "order.created", w.clock.Now(), nil))
		}},
		"brought by an import": {fixtures.AutomationRunWaitsForOrderID, func(t *testing.T, w waiting, contact *ent.Contact) {
			t.Helper()
			// test writes: the Event an import brings is the operation under test
			handStoredAs(t, w.env, contact.ID, "order.created", events.Import(7), collected(contact.ID, "order.created", w.clock.Now(), nil))
		}},
		"written through an agent connection without mcp:send": {fixtures.AutomationRunWaitsForOrderID, func(t *testing.T, w waiting, contact *ent.Contact) {
			t.Helper()
			// test writes: the Event written through the Agent connection is the operation under test
			handSendLocked(t, w.env, contact.ID, "order.created", collected(contact.ID, "order.created", w.clock.Now(), nil))
		}},
	} {
		t.Run(name, func(t *testing.T) {
			w := waitOn(t, c.run)
			contact, runID := w.contact, w.runID

			w.clock.Advance(time.Minute)
			c.record(t, w, contact)
			afterTheEvent := w.standsOn(t, runID)
			w.clock.Advance(waitTimeout)
			w.timeout(t, runID)

			assert.Equal(t, w.wait, afterTheEvent, "still waiting")
			timedOutPath := w.pathOf(t, w.timedOut)
			taken := w.pathTaken(t, runID)
			assert.Equal(t, timedOutPath, taken, "the timeout does not count it either")
		})
	}
}

// An Event that occurred within the window but was recorded after the deadline, before the
// timeout's job ran, is found by that job, which takes `arrived`. One that occurred after the
// deadline is not.
func TestTheTimeoutFindsAnEventThatOccurredInTheWindowButWasRecordedLate(t *testing.T) {
	for name, c := range map[string]struct {
		occurredBeforeDeadline time.Duration
		takes                  func(w waiting) automationstep.ID
	}{
		"within the window":  {time.Minute, func(w waiting) automationstep.ID { return w.arrived }},
		"after the deadline": {-time.Minute, func(w waiting) automationstep.ID { return w.timedOut }},
	} {
		t.Run(name, func(t *testing.T) {
			w := waitOn(t, fixtures.AutomationRunWaitsForOrderID)
			contact, runID := w.contact, w.runID
			deadline := w.clock.Now().Add(waitTimeout)

			w.clock.Set(deadline.Add(5 * time.Minute))
			// Recorded, its trigger job not yet run.
			// test writes: the Event recorded late, which the timeout's job finds, is the operation under test
			require.NoError(t, w.env.Bus.Publish(t.Context(), collected(contact.ID, "order.created", deadline.Add(-c.occurredBeforeDeadline), nil)))
			w.timeout(t, runID)

			standsOn := w.standsOn(t, runID)
			assert.Equal(t, c.takes(w), standsOn)
		})
	}
}

// Arrival and the timeout race, and the first to commit wins: in either order the Enrollment ends
// on one path, with one record of the Wait for event, and the other changes nothing. An Event
// recorded after the Enrollment left changes nothing either.
func TestArrivalAndTheTimeoutMoveTheEnrollmentOnce(t *testing.T) {
	t.Run("arrival first", func(t *testing.T) {
		w := waitOn(t, fixtures.AutomationRunWaitsForOrderID)
		contact, runID := w.contact, w.runID

		w.clock.Advance(waitTimeout)
		// test writes: the arrival racing the timeout is the operation under test
		handStored(t, w.env, contact.ID, "order.created", collected(contact.ID, "order.created", w.clock.Now(), nil))
		w.timeout(t, runID)

		standsOn := w.standsOn(t, runID)
		assert.Equal(t, w.arrived, standsOn)
		arrivedPath := w.pathOf(t, w.arrived)
		taken := w.pathTaken(t, runID)
		assert.Equal(t, arrivedPath, taken)
	})
	t.Run("timeout first", func(t *testing.T) {
		w := waitOn(t, fixtures.AutomationRunWaitsForOrderID)
		contact, runID := w.contact, w.runID

		w.clock.Advance(waitTimeout)
		w.timeout(t, runID)
		// test writes: the Event arriving after the timeout moved the Enrollment is the operation under test
		handStored(t, w.env, contact.ID, "order.created", collected(contact.ID, "order.created", w.clock.Now(), nil))
		handLast(t, w.env, contact.ID, "order.created")

		standsOn := w.standsOn(t, runID)
		assert.Equal(t, w.timedOut, standsOn)
		timedOutPath := w.pathOf(t, w.timedOut)
		taken := w.pathTaken(t, runID)
		assert.Equal(t, timedOutPath, taken)
	})
}

// An Event that matches both a filtered goal and the wait ends the Enrollment as goal_reached: the
// declared outcome wins wherever the Contact stands. One its filter misses takes `arrived`.
func TestAnEventMatchingAFilteredGoalAndTheWaitReachesTheGoal(t *testing.T) {
	for name, c := range map[string]struct {
		status string
		ends   runstate.ProgressState
	}{
		"paid":    {"paid", runstate.ProgressStateGoalReached},
		"pending": {"pending", runstate.ProgressStateActive},
	} {
		t.Run(name, func(t *testing.T) {
			w := waitOn(t, fixtures.AutomationRunWaitsWithGoalID)
			contact, runID := w.contact, w.runID

			w.clock.Advance(time.Minute)
			// test writes: the order's arrival, which matches the goal and the wait, is the operation under test
			handStored(t, w.env, contact.ID, "order.created", collected(contact.ID, "order.created", w.clock.Now(), map[string]any{"status": c.status}))

			status := statusOf(t, w.env, runID)
			assert.Equal(t, c.ends, status)
		})
	}
}

// With an Enrollment key (ADR 0165), an awaited Event carrying another value wakes nothing and the
// timeout does not count it; one carrying an Enrollment's value wakes that Enrollment only; one
// without the property wakes every Enrollment of the Contact.
func TestAnAwaitedEventWakesTheEnrollmentOfItsKeyOnly(t *testing.T) {
	for name, c := range map[string]struct {
		paid map[string]any
		want map[string]string
	}{
		"another value":   {keyed("C"), map[string]string{"A": "timed out", "B": "timed out"}},
		"order A's value": {keyed("A"), map[string]string{"A": "arrived", "B": "timed out"}},
		"no order":        {map[string]any{"total": 30}, map[string]string{"A": "arrived", "B": "arrived"}},
	} {
		t.Run(name, func(t *testing.T) {
			// The fixtures hold the Contact's two Enrollments in the Automation, of the keys A and B.
			w := waitOn(t, fixtures.AutomationRunWaitsKeyedAID)
			contact := w.contact
			runByKey := map[string]int64{"A": fixtures.AutomationRunWaitsKeyedAID, "B": fixtures.AutomationRunWaitsKeyedBID}

			w.clock.Advance(time.Minute)
			// test writes: the awaited order's arrival carrying (or lacking) a key is the operation under test
			order(t, w.env, contact.ID, waitsKeyedPaid, w.clock.Now(), c.paid)
			w.clock.Advance(waitTimeout)
			w.timeout(t, runByKey["A"])
			w.timeout(t, runByKey["B"])

			outcomes := map[string]string{"A": w.outcome(t, runByKey["A"]), "B": w.outcome(t, runByKey["B"])}
			assert.Equal(t, c.want, outcomes)
		})
	}
}

// A Contact enrolled again waits on their own new Enrollment only: the purchase that moved the
// first Enrollment down `arrived` does not count for the second, which times out, and a purchase
// during the second's wait moves the second alone.
func TestAContactEnrolledAgainWaitsOnTheNewEnrollmentOnly(t *testing.T) {
	for name, c := range map[string]struct {
		inTheSecondWait func(t *testing.T, w waiting, contactID int64)
		want            string
	}{
		"no purchase in the second wait": {func(*testing.T, waiting, int64) {}, "timed out"},
		"a purchase in the second wait": {func(t *testing.T, w waiting, contactID int64) {
			t.Helper()
			// test writes: the purchase during the second wait is the operation under test
			handStored(t, w.env, contactID, "order.created", collected(contactID, "order.created", w.clock.Now(), nil))
		}, "arrived"},
	} {
		t.Run(name, func(t *testing.T) {
			// The fixtures hold the Contact's first Enrollment, which took `arrived` on an order three hours ago and
			// was exited by waits_again_cancelled, and its second, which reached the Wait for event now.
			w := waitOn(t, fixtures.AutomationRunWaitsAgainSecondID)
			contact, first := w.contact, int64(fixtures.AutomationRunWaitsAgainFirstID)
			second := w.runID
			firstTook := w.outcome(t, first)

			w.clock.Advance(time.Minute)
			c.inTheSecondWait(t, w, contact.ID)
			w.clock.Advance(waitTimeout)
			w.timeout(t, second)

			secondTook := w.outcome(t, second)
			assert.Equal(t, c.want, secondTook)
			assert.Equal(t, "arrived", firstTook)
			firstNow := w.outcome(t, first)
			assert.Equal(t, "arrived", firstNow, "the first Enrollment's wait is as it was")
			firstStatus := statusOf(t, w.env, first)
			assert.Equal(t, runstate.ProgressStateExited, firstStatus)
		})
	}
}

// A save is refused, naming the Step, when a Wait for event's timeout is below the contract's bound
// of one second: the owner checks it, whatever surface wrote it.
func TestAWaitForEventWithoutATimeoutIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	steps := automationstep.Root(automationstep.Step{ID: purchaseID, Payload: automationstep.WaitForEvent{
		Name: "purchase", TimeoutSeconds: 0, Awaits: automationstep.AwaitedEvent{Matchers: []eventmatcher.Matcher{{Action: awaitedAction}}},
		Arrived: automationstep.Root(), TimedOut: automationstep.Root(),
	}})

	err := saveVersion(t, env, steps)

	require.ErrorIs(t, err, automations.ErrInvalidStep)
	require.ErrorContains(t, err, "step "+purchaseID.String()+" (wait_for_event): the timeout is 0 seconds, and a wait for event waits at least 1")
}

func TestTimeoutHonorsFilteredGoalBeforeArrival(t *testing.T) {
	w := waitOn(t, fixtures.AutomationRunWaitsWithGoalID)
	w.clock.Advance(time.Minute)
	order := collected(w.contact.ID, "order.created", w.clock.Now(), map[string]any{"status": "paid"})
	// test writes: the timeout handles the recorded order before its consumer runs.
	require.NoError(t, w.env.Bus.Publish(t.Context(), order))
	w.clock.Advance(waitTimeout)
	w.timeout(t, w.runID)
	state := statusOf(t, w.env, w.runID)
	assert.Equal(t, runstate.ProgressStateGoalReached, state)
}
