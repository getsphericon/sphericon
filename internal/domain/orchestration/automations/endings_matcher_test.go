package automations_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The Event actions of the Automations of these tests: AutomationEndingSelfGoal starts and reaches its
// goal on endingSelfDone; AutomationEndingClosing starts on endingClosingPlaced and is ended by the
// endingClosingClosed Events by their status and channel; AutomationEndingRuled reaches its goal on
// endingRuledDone, which RuleEnrollOnEndingRuled fires on.
const (
	endingSelfDone       = "ending_self_done"
	endingClosingPlaced  = "ending_closing_placed"
	endingClosingClosed  = "ending_closing_closed"
	endingRuledDone      = "ending_ruled_done"
	endingTagGoalTrigger = "onboarding"
	endingTagGoalGoal    = "qualified"
)

// collected is a collected Event of the Contact with the action and properties, occurred at.
func collected(contactID int64, action string, at time.Time, properties map[string]any) *events.CollectedEvent {
	return &events.CollectedEvent{WorkspaceID: fixtures.OrScenariosID, ContactID: contactID, Action: action, Properties: properties, OccurredAt: at}
}

// onlyRunOf is the status of the Contact's one Enrollment in the Automation.
func onlyRunOf(t *testing.T, env *testhelper.TestEnv, automationID, contactID int64) automationrun.ProgressState {
	t.Helper()
	run := onlyRun(t, env, automationID, contactID)
	return run.ProgressState
}

// handLast hands the last stored Event of the action to the Automations again, as a redelivered
// trigger job does.
func handLast(t *testing.T, env *testhelper.TestEnv, contactID int64, action string) {
	t.Helper()
	stored := env.StoredEvents(t, action)
	require.NotEmpty(t, stored)
	last := stored[len(stored)-1]
	in := automations.OnEventInput{ContactID: contactID, Event: automations.Event{Action: last.Action, SourceID: *last.SourceID, OccurredAt: last.OccurredAt}}
	// test writes: OnEvent is the operation under test: every caller asserts whether the Event ended the Enrollment
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(t.Context(), env.DB.Scoped(fixtures.OrScenariosID), in))
}

// A Trigger on contact.tagged where tag is onboarding and a goal on contact.tagged where tag is
// qualified: the triggering Event does not end the Enrollment, tagging qualified reaches the goal.
func TestATagGoalOnTheTriggersActionReachesTheGoalOnItsTagOnly(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.OrScenariosID)
	id := int64(fixtures.AutomationEndingTagGoalID)
	c := contactIn(t, s, fixtures.ContactOrScenariosBeaID)

	// test writes: the triggering Event's entry is what the test asserts: it does not end the Enrollment it makes
	handStored(t, env, c.ID, systemevent.ContactTagged, tagged(c.ID, endingTagGoalTrigger))
	afterTheTrigger := onlyRunOf(t, env, id, c.ID)
	// test writes: the arrival of another Tag, which ends nothing, is the operation under test
	handStored(t, env, c.ID, systemevent.ContactTagged, tagged(c.ID, "vip"))
	afterAnotherTag := onlyRunOf(t, env, id, c.ID)
	// test writes: the arrival of the goal's Tag is the operation under test
	handStored(t, env, c.ID, systemevent.ContactTagged, tagged(c.ID, endingTagGoalGoal))
	afterQualified := onlyRunOf(t, env, id, c.ID)

	assert.Equal(t, automationrun.ProgressStateActive, afterTheTrigger)
	assert.Equal(t, automationrun.ProgressStateActive, afterAnotherTag)
	assert.Equal(t, automationrun.ProgressStateGoalReached, afterQualified)
}

// A goal on the Trigger's own matcher means "did it again": the Event that began the Enrollment
// never ends it, as it is made or when it is handled again; the next one reaches the goal.
func TestTheTriggeringEventNeverEndsItsEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.OrScenariosID)
	id := int64(fixtures.AutomationEndingSelfGoalID)
	c := contactIn(t, s, fixtures.ContactOrScenariosBeaID)

	// test writes: the triggering Event's entry is what the test asserts: the Event that began the Enrollment never ends it
	handStored(t, env, c.ID, endingSelfDone, collected(c.ID, endingSelfDone, time.Now().Add(-time.Minute), nil))
	asMade := onlyRunOf(t, env, id, c.ID)
	handLast(t, env, c.ID, endingSelfDone)
	handledAgain := onlyRunOf(t, env, id, c.ID)
	// test writes: the next Event of the goal's action, which reaches the goal, is the operation under test
	handStored(t, env, c.ID, endingSelfDone, collected(c.ID, endingSelfDone, time.Now(), nil))
	again := onlyRunOf(t, env, id, c.ID)

	assert.Equal(t, automationrun.ProgressStateActive, asMade)
	assert.Equal(t, automationrun.ProgressStateActive, handledAgain)
	assert.Equal(t, automationrun.ProgressStateGoalReached, again)
}

// An exit and the goal on one action with different filters each end the Enrollment as their own
// outcome; an Event that matches neither ends nothing, and one that matches both reaches the goal.
func TestAnExitAndTheGoalOnOneActionEndByTheirFilters(t *testing.T) {
	cases := []struct {
		name       string
		properties map[string]any
		want       automationrun.ProgressState
	}{
		{"cancelled exits", map[string]any{"status": "cancelled"}, automationrun.ProgressStateExited},
		{"paid reaches the goal", map[string]any{"status": "paid"}, automationrun.ProgressStateGoalReached},
		{"pending ends nothing", map[string]any{"status": "pending"}, automationrun.ProgressStateActive},
		{"paid by phone matches both and reaches the goal", map[string]any{"status": "paid", "channel": "phone"}, automationrun.ProgressStateGoalReached},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			id := int64(fixtures.AutomationEndingClosingID)
			// The fixture Enrollment of the Contact stands on the Automation's wait.
			run := env.Unscoped.AutomationRun.GetX(t.Context(), fixtures.AutomationRunEndingClosingID)
			c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), run.ContactID)

			// test writes: the closing Event's arrival, which exits or reaches the goal, is the operation under test
			handStored(t, env, c.ID, endingClosingClosed, collected(c.ID, endingClosingClosed, time.Now(), tc.properties))

			status := onlyRunOf(t, env, id, c.ID)
			assert.Equal(t, tc.want, status)
		})
	}
}

// An exit or goal Event recorded after the triggering Event occurred, but before the Enrollment was
// made, ends it as it is made, its filters applied: the first matching one says how.
func TestAnEnrollmentIsMadeEndedByTheFirstMatchingEventSinceItsTrigger(t *testing.T) {
	// The fixtures hold, for each case, a Contact with the triggering Event and the order.closed Events recorded since it, in order.
	cases := []struct {
		name      string
		contact   int64
		triggered int64
		want      automationrun.ProgressState
	}{
		{"none matches (a pending order)", fixtures.ContactOrScenariosSinceNoneID, fixtures.EventSinceNonePlacedID, automationrun.ProgressStateActive},
		{"a pending order, then a paid one", fixtures.ContactOrScenariosSincePendingThenPaidID, fixtures.EventSincePendingThenPaidPlacedID, automationrun.ProgressStateGoalReached},
		{"a cancelled order, then a paid one", fixtures.ContactOrScenariosSinceCancelledThenPaidID, fixtures.EventSinceCancelledThenPaidPlacedID, automationrun.ProgressStateExited},
		{"one matching both (paid by phone)", fixtures.ContactOrScenariosSincePaidByPhoneID, fixtures.EventSincePaidByPhonePlacedID, automationrun.ProgressStateGoalReached},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			id := int64(fixtures.AutomationEndingClosingID)

			// test writes: the triggering Event handed to the Automations, whose entry is made ended by what was recorded since, is the operation under test
			handFixtureEvent(t, env, tc.triggered)

			status := onlyRunOf(t, env, id, tc.contact)
			assert.Equal(t, tc.want, status)
		})
	}
}

// handFixtureEvent hands the Event of the fixtures to the Automations as its trigger job does.
func handFixtureEvent(t *testing.T, env *testhelper.TestEnv, eventID int64) {
	t.Helper()
	stored := env.Unscoped.Event.GetX(t.Context(), eventID)
	in := automations.OnEventInput{ContactID: *stored.ContactID, Event: automations.Event{Action: stored.Action, SourceID: *stored.SourceID, OccurredAt: stored.OccurredAt}}
	// test writes: OnEvent is the operation under test: the caller asserts whether each Event ended the Enrollment
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(t.Context(), env.DB.Scoped(fixtures.OrScenariosID), in))
}

// A Rule's Enroll Action that fired on an Event is begun by that Event as a Trigger's Enrollment is
// by its own: an Automation whose goal is the Event's action is not made ended by it, nor ended
// when the Event is handled again; the next such Event reaches the goal.
func TestTheEventARuleFiredOnNeverEndsTheEnrollmentItMade(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.OrScenariosID)
	id := int64(fixtures.AutomationEndingRuledID)
	// The fixtures hold the Event ending_ruled_done of the Contact and the Firing of RuleEnrollOnEndingRuled on it.
	c := contactIn(t, s, fixtures.ContactOrScenariosRuledDoneID)
	firing := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringRuledDoneID)

	// test writes: the Enroll Action's entry on the Event the Rule fired on is what the test asserts: the Event never ends the Enrollment it made
	_, err := testhelper.Module[*automations.StepExecution](env).EnrollOnRule(t.Context(), s,
		automations.EnrollOnRuleInput{AutomationID: id, ContactID: c.ID, FiringID: firing.ID, SourceID: firing.SourceID})
	require.NoError(t, err)
	asMade := onlyRunOf(t, env, id, c.ID)
	handLast(t, env, c.ID, endingRuledDone)
	handledAgain := onlyRunOf(t, env, id, c.ID)
	// test writes: the next Event of the goal's action, which reaches the goal, is the operation under test
	handStored(t, env, c.ID, endingRuledDone, collected(c.ID, endingRuledDone, time.Now(), nil))
	again := onlyRunOf(t, env, id, c.ID)

	assert.Equal(t, automationrun.ProgressStateActive, asMade)
	assert.Equal(t, automationrun.ProgressStateActive, handledAgain)
	assert.Equal(t, automationrun.ProgressStateGoalReached, again)
}
