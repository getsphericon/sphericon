package automations_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The Payment recovery fixture's live version: trigger payment_failed, exit events account_closed,
// plan_downgraded and message.clicked, goal event payment_succeeded (#751).
const (
	recoveryExit = "account_closed"
	recoveryGoal = "payment_succeeded"
)

// statusOf is the status an Enrollment is in now.
func statusOf(t *testing.T, env *testhelper.TestEnv, runID int64) automationrun.ProgressState {
	t.Helper()
	run, err := env.Unscoped.AutomationRun.Get(t.Context(), runID)
	require.NoError(t, err)
	return run.ProgressState
}

// handEvent hands an Event of the Contact with the action, occurred at, to the Automations, as its
// trigger job does: it ends what the Event ends and enrolls into what it starts.
func handEvent(t *testing.T, env *testhelper.TestEnv, contactID int64, action string, at time.Time) {
	t.Helper()
	in := automations.OnEventInput{ContactID: contactID, Event: automations.Event{Action: action, OccurredAt: at}}
	// test writes: OnEvent is the operation under test: every caller asserts whether the Event ended the Enrollment
	occurrence := testhelper.PublishedAutomationOccurrence(t.Context(), t, env, fixtures.AcmeID, in)
	// test writes: apply the occurrence whose effect on Enrollment is asserted below.
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(t.Context(), env.DB.Scoped(fixtures.AcmeID), occurrence))
}

// onlyRun is the Contact's one Enrollment in the Automation: the test fails unless exactly one is
// stored.
func onlyRun(t *testing.T, env *testhelper.TestEnv, automationID, contactID int64) *ent.AutomationRun {
	t.Helper()
	run, err := env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(automationID), automationrun.ContactID(contactID)).
		Only(t.Context())
	require.NoError(t, err, "one Enrollment of the Contact in the Automation")
	return run
}

// runsOf is the Contact's Enrollments in the Automation, oldest first.
func runsOf(t *testing.T, env *testhelper.TestEnv, automationID, contactID int64) []*ent.AutomationRun {
	t.Helper()
	runs, err := env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(automationID), automationrun.ContactID(contactID)).
		Order(ent.Asc(automationrun.FieldID)).
		All(t.Context())
	require.NoError(t, err)
	return runs
}

// triggerRecovery hands the Contact's payment_failed, occurred at, to the Automations and returns
// the one Enrollment in Payment recovery it made.
func triggerRecovery(t *testing.T, env *testhelper.TestEnv, contactID int64, at time.Time) int64 {
	t.Helper()
	handEvent(t, env, contactID, "payment_failed", at)
	run := onlyRun(t, env, fixtures.AutomationPaymentRecoveryID, contactID)
	return run.ID
}

// recoveryRun is the active Enrollment in Payment recovery the fixtures hold, begun a day ago, and
// its Contact.
func recoveryRun(t *testing.T, env *testhelper.TestEnv) (runID, contactID int64) {
	t.Helper()
	run, err := env.Unscoped.AutomationRun.Get(t.Context(), fixtures.AutomationRunRecoveryActiveID)
	require.NoError(t, err)
	return run.ID, run.ContactID
}

func TestTheGoalEventEndsTheEnrollmentAsGoalReached(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	runID, contactID := recoveryRun(t, env)

	handEvent(t, env, contactID, recoveryGoal, time.Now())
	ended, err := s.AutomationRun().Get(ctx, runID)
	require.NoError(t, err)
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).Step(ctx, s, runID, lo.FromPtr(ended.CurrentStepID)))

	status := statusOf(t, env, runID)
	assert.Equal(t, automationrun.ProgressStateGoalReached, status)
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued, "no later step runs")
}

func TestConcurrentGoalDeliveryEndsTheEnrollmentOnceUnderSendLock(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	runID, contactID := recoveryRun(t, env)
	ctx := t.Context()
	scope := env.DB.Scoped(fixtures.AcmeID)
	evaluator := testhelper.Module[*automations.StepExecution](env)
	occurrence := testhelper.PublishedAutomationOccurrence(ctx, t, env, fixtures.AcmeID, automations.OnEventInput{
		ContactID: contactID,
		Event:     automations.Event{Action: recoveryGoal, OccurredAt: time.Now(), SendLocked: true},
	})

	var evaluations errgroup.Group
	for range 2 {
		evaluations.Go(func() error { return evaluator.OnEvent(ctx, scope, occurrence) })
	}
	require.NoError(t, evaluations.Wait())
	require.NoError(t, evaluator.OnEvent(ctx, scope, occurrence))

	state := statusOf(t, env, runID)
	endings := env.QueuedEnvelopes(t, systemevent.AutomationGoalReached)
	lockedEnds := lo.Map(endings, func(e events.Envelope, _ int) bool { return e.SendLocked })
	assert.Equal(t, []bool{true}, lockedEnds)
	assert.Equal(t, automationrun.ProgressStateGoalReached, state)
}

func TestAnExitEventEndsTheEnrollmentAsExited(t *testing.T) {
	env := testhelper.Setup(t)
	runID, contactID := recoveryRun(t, env)

	handEvent(t, env, contactID, recoveryExit, time.Now())
	exited := statusOf(t, env, runID)
	handEvent(t, env, contactID, recoveryGoal, time.Now())
	afterTheGoal := statusOf(t, env, runID)

	assert.Equal(t, automationrun.ProgressStateExited, exited)
	assert.Equal(t, automationrun.ProgressStateExited, afterTheGoal, "an ended Enrollment stays as it ended")
}

// An Enrollment that ends on a Step through an exit or its goal leaves that Step when it ends, in
// the same move (ADR 0124): its record keeps no outcome, the Enrollment's end says why.
func TestAnEnrollmentEndedByAnEventLeavesTheStepItStoodOn(t *testing.T) {
	for _, action := range []string{recoveryExit, recoveryGoal} {
		t.Run(action, func(t *testing.T) {
			env := testhelper.Setup(t)
			runID, contactID := recoveryRun(t, env)
			standing, err := env.Unscoped.AutomationRun.Get(t.Context(), runID)
			require.NoError(t, err)
			at := time.Now().Add(-time.Minute).Truncate(time.Microsecond)

			handEvent(t, env, contactID, action, at)

			ended, err := testhelper.Module[*automations.Module](env).Enrollment(t.Context(), env.DB.Scoped(fixtures.AcmeID), fixtures.AutomationPaymentRecoveryID, runID)
			require.NoError(t, err)
			records := ended.Edges.StepRecords
			recordedSteps := lo.Map(records, func(r *ent.AutomationStepRecord, _ int) automationstep.ID { return r.StepID })
			require.Equal(t, []automationstep.ID{lo.FromPtr(standing.CurrentStepID)}, recordedSteps)
			require.NotNil(t, records[0].LeftAt, "the Step it stood on is left")
			assert.WithinDuration(t, at, *records[0].LeftAt, 0, "when the Event that ended it occurred")
			assert.Nil(t, records[0].Outcome, "the Enrollment's end says why")
		})
	}
}

// An Enrollment begins when its triggering Event occurred: history from before then, loaded or
// sent late, does not end it.
func TestAnEventThatOccurredBeforeTheEnrollmentBeganEndsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	c := contactIn(t, s, fixtures.ContactDanielSqlID)
	triggered := time.Now().Add(-time.Hour)
	runID := triggerRecovery(t, env, c.ID, triggered)

	handEvent(t, env, c.ID, recoveryGoal, triggered.Add(-time.Second))
	handEvent(t, env, c.ID, recoveryExit, triggered.Add(-time.Second))

	status := statusOf(t, env, runID)
	assert.Equal(t, automationrun.ProgressStateActive, status)
}

// The goal Event occurred after the trigger but before the Enrollment was made (its job ran
// late): it still ends the Enrollment, which began when the trigger occurred, not when the run
// was written.
func TestAnEventAfterTheTriggerEndsAnEnrollmentMadeAfterIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	c := contactIn(t, s, fixtures.ContactDanielSqlID)
	triggered := time.Now().Add(-2 * time.Minute)
	paid := triggered.Add(time.Minute)
	runID := triggerRecovery(t, env, c.ID, triggered)
	run, err := env.Unscoped.AutomationRun.Get(ctx, runID)
	require.NoError(t, err)
	require.Equal(t, automationrun.ProgressStateActive, run.ProgressState)
	paidBeforeWritten := paid.Before(run.CreatedAt)
	require.True(t, paidBeforeWritten, "the payment occurred before the run was written")

	handEvent(t, env, c.ID, recoveryGoal, paid)

	status := statusOf(t, env, runID)
	assert.Equal(t, automationrun.ProgressStateGoalReached, status)
}

// An Enrollment an exit or goal Event ends, ends when that Event occurred, on the clock its
// beginning was read on, not when the Event was handled (#753).
func TestAnEnrollmentEndsWhenItsEndingEventOccurred(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	c := contactIn(t, s, fixtures.ContactDanielSqlID)
	triggered := time.Now().Add(-2 * time.Hour)
	paid := triggered.Add(time.Hour)
	runID := triggerRecovery(t, env, c.ID, triggered)

	handEvent(t, env, c.ID, recoveryGoal, paid)

	run, err := env.Unscoped.AutomationRun.Get(ctx, runID)
	require.NoError(t, err)
	require.NotNil(t, run.EndedAt)
	assert.WithinDuration(t, paid, *run.EndedAt, time.Microsecond)
}

// An Enrollment made already ended ends when the first exit or goal Event since its trigger
// occurred (fixture: account_closed 5 days ago for ContactPaidBeforeEnrolled).
func TestAnEnrollmentMadeEndedEndsWhenThatEventOccurred(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	closed, err := env.Unscoped.Event.Query().
		Where(event.ContactID(fixtures.ContactPaidBeforeEnrolledID), event.Action(recoveryExit)).
		Only(ctx)
	require.NoError(t, err)

	runID := triggerRecovery(t, env, fixtures.ContactPaidBeforeEnrolledID, time.Now().Add(-6*24*time.Hour))

	run, err := env.Unscoped.AutomationRun.Get(ctx, runID)
	require.NoError(t, err)
	assert.Equal(t, automationrun.ProgressStateExited, run.ProgressState)
	assert.Equal(t, &closed.OccurredAt, run.EndedAt)
}

// A step ends an Enrollment at the moment the Step execution's clock gives.
func TestAStepEndsAnEnrollmentAtTheStepExecutionsClock(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	at := time.Date(2026, 3, 12, 9, 30, 0, 0, time.UTC)
	steps := automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil, noFence, env.Cipher, nil, func() time.Time { return at })

	// The Enrollment walks its two tag steps and completes.
	firstStep := env.StepIDAt(t, fixtures.AutomationRunTagOnEngagementAliceID, 0)
	require.NoError(t, steps.Step(ctx, s, fixtures.AutomationRunTagOnEngagementAliceID, firstStep))
	env.RunQueuedSteps(t, steps)

	run, err := env.Unscoped.AutomationRun.Get(ctx, fixtures.AutomationRunTagOnEngagementAliceID)
	require.NoError(t, err)
	require.NotNil(t, run.EndedAt)
	assert.True(t, at.Equal(*run.EndedAt), "ended at %s", run.EndedAt)
}

// The exit or goal Event was handled before the Enrollment was made, with nothing to end: the
// Enrollment is made already ended by the first such Event recorded since the trigger, and no step
// is to run. A machine click and a backfilled Event end nothing (ADR 0053). The Contact's Events
// (fixture): account_closed 5 days ago, payment_succeeded 3 days ago, a machine message.clicked and a
// backfilled plan_downgraded a day ago.
func TestAnEnrollmentIsMadeEndedByAnExitOrGoalEventRecordedSinceTheTrigger(t *testing.T) {
	day := 24 * time.Hour
	cases := []struct {
		name       string
		triggered  time.Duration
		wantStatus automationrun.ProgressState
		wantStep   bool     // whether the job of a first step is queued
		wantEvents []string // the System events the Enrollment records (#897)
	}{
		{"the first since the trigger is an exit", 6 * day, automationrun.ProgressStateExited, false,
			[]string{systemevent.AutomationEnrolled, systemevent.AutomationExited}},
		{"the first since the trigger is the goal", 4 * day, automationrun.ProgressStateGoalReached, false,
			[]string{systemevent.AutomationEnrolled, systemevent.AutomationGoalReached}},
		{"only a machine click and loaded history since", 2 * day, automationrun.ProgressStateActive, true,
			[]string{systemevent.AutomationEnrolled}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)

			runID := triggerRecovery(t, env, fixtures.ContactPaidBeforeEnrolledID, time.Now().Add(-tc.triggered))
			status := statusOf(t, env, runID)
			handEvent(t, env, fixtures.ContactPaidBeforeEnrolledID, "payment_failed", time.Now())
			runs := runsOf(t, env, fixtures.AutomationPaymentRecoveryID, fixtures.ContactPaidBeforeEnrolledID)
			queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
			queuedRuns := lo.Map(queued, func(args map[string]any, _ int) any { return args["run_id"] })
			runIDs := lo.Map(runs, func(r *ent.AutomationRun, _ int) int64 { return r.ID })

			assert.Equal(t, lo.Ternary(tc.wantStep, []any{float64(runID)}, []any{}), queuedRuns, "a step is to run")
			assert.Equal(t, tc.wantStatus, status)
			assert.Equal(t, []int64{runID}, runIDs, "enrolled once ever: no second Enrollment is made")
			recorded := lo.Map(env.QueuedEnvelopes(t,
				systemevent.AutomationEnrolled, systemevent.AutomationExited, systemevent.AutomationGoalReached),
				func(e events.Envelope, _ int) string { return e.Name })
			assert.Equal(t, tc.wantEvents, recorded, "entered, and left at once when made ended")
		})
	}
}

// Matching is by Contact and by the actions the version lists, nothing else.
func TestAnUnlistedEventOrAnotherContactsEventEndsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	runID, contactID := recoveryRun(t, env)
	other := int64(fixtures.ContactBobID)

	handEvent(t, env, contactID, "payment_failed", time.Now())
	handEvent(t, env, other, recoveryGoal, time.Now())

	status := statusOf(t, env, runID)
	assert.Equal(t, automationrun.ProgressStateActive, status)
}

// An Enrollment reads its exit and goal events from the version it stands on: a later Publish
// that changes them does not change what ends it.
func TestAnEnrollmentEndsByTheEventsOfTheVersionItStandsOn(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	runID, contactID := recoveryRun(t, env)

	_, err := m.Update(ctx, s, fixtures.AutomationPaymentRecoveryID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationPaymentRecoveryID)),
		ExitEvents: &[]eventmatcher.Matcher{{Action: "card_removed"}}, GoalEvent: patch.Clear[eventmatcher.Matcher](),
	})
	require.NoError(t, err)
	_, err = m.Publish(ctx, s, fixtures.AutomationPaymentRecoveryID, testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationPaymentRecoveryID))
	require.NoError(t, err)

	handEvent(t, env, contactID, "card_removed", time.Now())
	afterTheNewExit := statusOf(t, env, runID)
	handEvent(t, env, contactID, recoveryGoal, time.Now())
	afterItsGoal := statusOf(t, env, runID)

	assert.Equal(t, automationrun.ProgressStateActive, afterTheNewExit, "the newer version's exit is not this Enrollment's")
	assert.Equal(t, automationrun.ProgressStateGoalReached, afterItsGoal)
}

// The Event a Rule fired on is no longer stored (an Erasure removed it): the Enrollment begins
// now, so the Contact's older history does not end it.
func TestARuleEnrollmentWithoutItsStoredEventBeginsNow(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	earliest := time.Now().Add(-time.Microsecond) // began_at is kept to the microsecond

	made, err := testhelper.Module[*automations.StepExecution](env).EnrollOnRule(ctx, s, automations.EnrollOnRuleInput{
		AutomationID: fixtures.AutomationPaymentRecoveryID, ContactID: fixtures.ContactPaidBeforeEnrolledID, SourceID: "evt-not-stored",
	})
	require.NoError(t, err)
	latest := time.Now()
	run := onlyRun(t, env, fixtures.AutomationPaymentRecoveryID, fixtures.ContactPaidBeforeEnrolledID)

	assert.True(t, made.Enrolled)
	assert.Equal(t, automationrun.ProgressStateActive, run.ProgressState)
	assert.WithinRange(t, run.BeganAt, earliest, latest)
}

func TestCreateKeepsExitAndGoalEventsInTheDraft(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	paid := propertyEq(t, "status", "paid")

	// test writes: the Create under test: it keeps the exit and goal events in the draft, trimmed and without repeats
	created, err := m.Create(t.Context(), env.DB.Scoped(fixtures.AcmeID), automations.CreateInput{
		Name: "Upsell", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "plan_limit_reached"}},
		ExitEvents: []eventmatcher.Matcher{
			{Action: "account_closed"}, {Action: " account_closed"}, {Action: "account_closed", Filter: paid}, {Action: systemevent.EmailUnsubscribed},
		},
		GoalEvent: &eventmatcher.Matcher{Action: " subscription_expanded "},
	})
	require.NoError(t, err)

	_, draft := versioneddefinition.LiveAndDraft(created)
	require.NotNil(t, draft)
	want, err := json.Marshal([]eventmatcher.Matcher{{Action: "account_closed"}, {Action: "account_closed", Filter: paid}, {Action: systemevent.EmailUnsubscribed}})
	require.NoError(t, err)
	exits, err := json.Marshal(draft.Exits)
	require.NoError(t, err)
	assert.JSONEq(t, string(want), string(exits), "trimmed, a repeat kept once, the same action with a filter kept")
	assert.Equal(t, &eventmatcher.Matcher{Action: "subscription_expanded"}, draft.Goal)
}

func TestCreateRefusesAnExitOrGoalEventThatCannotEndAnEnrollment(t *testing.T) {
	trigger := eventmatcher.Matcher{Action: "payment_failed"}
	cases := []struct {
		name string
		in   automations.CreateInput
		want error
	}{
		{"an empty exit", automations.CreateInput{Trigger: automations.EventTrigger{Matcher: trigger}, ExitEvents: []eventmatcher.Matcher{{Action: " "}}}, automations.ErrInvalidExitEvent},
		{"an infrastructure exit", automations.CreateInput{Trigger: automations.EventTrigger{Matcher: trigger}, ExitEvents: []eventmatcher.Matcher{{Action: systemevent.MessageSent}}}, automations.ErrInvalidExitEvent},
		{"an infrastructure goal", automations.CreateInput{Trigger: automations.EventTrigger{Matcher: trigger}, GoalEvent: &eventmatcher.Matcher{Action: systemevent.MessageDelivered}}, automations.ErrInvalidGoalEvent},
		{"a carried opt-outs exit", automations.CreateInput{Trigger: automations.EventTrigger{Matcher: trigger}, ExitEvents: []eventmatcher.Matcher{{Action: systemevent.ContactOptOutsCarried}}}, automations.ErrInvalidExitEvent},
		{"a carried opt-outs goal", automations.CreateInput{Trigger: automations.EventTrigger{Matcher: trigger}, GoalEvent: &eventmatcher.Matcher{Action: systemevent.ContactOptOutsCarried}}, automations.ErrInvalidGoalEvent},
		{"a carried opt-outs trigger", automations.CreateInput{Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: systemevent.ContactOptOutsCarried}}}, automations.ErrInvalidTrigger},
		{"an exit naming a Tag the Workspace lacks", automations.CreateInput{Trigger: automations.EventTrigger{Matcher: trigger},
			ExitEvents: []eventmatcher.Matcher{{Action: systemevent.ContactTagged, Filter: propertyEq(t, "tag", "no-such-tag")}}}, automations.ErrInvalidExitEvent},
		{"a goal naming a Custom field the Workspace lacks", automations.CreateInput{Trigger: automations.EventTrigger{Matcher: trigger},
			GoalEvent: &eventmatcher.Matcher{Action: systemevent.ContactFieldChanged, Filter: propertyEq(t, "customFieldKey", "no_such_field")}}, automations.ErrInvalidGoalEvent},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			m := testhelper.Module[*automations.Module](env)
			tc.in.Name = "Refused"

			// test writes: the Create under test: it refuses an exit or goal event that cannot end an Enrollment
			_, err := m.Create(t.Context(), env.DB.Scoped(fixtures.AcmeID), tc.in)

			require.ErrorIs(t, err, tc.want)
		})
	}
}

// An exit or goal event may share the Trigger's action, and the goal an exit's (ADR 0133): the
// Enrollment's own triggering Event never ends it, and an Event matching both reaches the goal.
func TestASaveAcceptsExitAndGoalEventsSharingAnAction(t *testing.T) {
	trigger := eventmatcher.Matcher{Action: "payment_failed"}
	cases := []struct {
		name string
		in   automations.CreateInput
	}{
		{"an exit on the trigger's action", automations.CreateInput{Trigger: automations.EventTrigger{Matcher: trigger}, ExitEvents: []eventmatcher.Matcher{trigger}}},
		{"a goal on the trigger's action", automations.CreateInput{Trigger: automations.EventTrigger{Matcher: trigger}, GoalEvent: &trigger}},
		{"a goal on an exit's action", automations.CreateInput{Trigger: automations.EventTrigger{Matcher: trigger},
			ExitEvents: []eventmatcher.Matcher{{Action: "paid"}}, GoalEvent: &eventmatcher.Matcher{Action: "paid"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			m := testhelper.Module[*automations.Module](env)
			tc.in.Name = "Accepted"

			// test writes: the Create under test: it accepts exit and goal events that share an action
			_, err := m.Create(t.Context(), env.DB.Scoped(fixtures.AcmeID), tc.in)

			require.NoError(t, err)
		})
	}
}

// The edit is checked against the definition it makes: a new Trigger on a stored exit event's
// action is accepted, though the edit names no exit event.
func TestUpdateAcceptsATriggerOnAStoredExitEventsAction(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)

	_, err := m.Update(t.Context(), env.DB.Scoped(fixtures.AcmeID), fixtures.AutomationPaymentRecoveryID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(t.Context(), t, env.DB.Scoped(fixtures.AcmeID), fixtures.AutomationPaymentRecoveryID)),
		Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: recoveryExit}},
	})

	require.NoError(t, err)
}

// Exit and goal events are the definition (ADR 0065): editing them writes the draft and leaves the
// live version as it was.
func TestEditingExitAndGoalEventsWritesTheDraft(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)

	updated, err := m.Update(ctx, s, fixtures.AutomationPaymentRecoveryID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationPaymentRecoveryID)),
		ExitEvents: &[]eventmatcher.Matcher{}, GoalEvent: patch.Set(eventmatcher.Matcher{Action: "invoice_paid"}),
	})
	require.NoError(t, err)

	live, draft := versioneddefinition.LiveAndDraft(updated)
	require.NotNil(t, draft)
	assert.Empty(t, draft.Exits)
	assert.Equal(t, &eventmatcher.Matcher{Action: "invoice_paid"}, draft.Goal)
	assert.Equal(t, []eventmatcher.Matcher{{Action: recoveryExit}, {Action: "plan_downgraded"}, {Action: systemevent.MessageClicked}}, live.Exits)
	assert.Equal(t, &eventmatcher.Matcher{Action: recoveryGoal}, live.Goal)

	cleared, err := m.Update(ctx, s, fixtures.AutomationPaymentRecoveryID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationPaymentRecoveryID)), GoalEvent: patch.Clear[eventmatcher.Matcher]()})
	require.NoError(t, err)
	_, draft = versioneddefinition.LiveAndDraft(cleared)
	assert.Nil(t, draft.Goal)
}

// Saving the live exit and goal events again, filters included, creates no draft: matchers compare
// by value, as Postgres hands back a filter with its keys in its own order (ADR 0169).
func TestSavingUnchangedExitAndGoalEventsStoresNothing(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	exits := []eventmatcher.Matcher{{Action: recoveryExit}, {Action: "order.closed", Filter: propertyEq(t, "status", "cancelled")}}
	goal := patch.Set(eventmatcher.Matcher{Action: "order.closed", Filter: propertyEq(t, "status", "paid")})
	_, err := m.Update(ctx, s, fixtures.AutomationPaymentRecoveryID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationPaymentRecoveryID)),
		ExitEvents: &exits, GoalEvent: goal})
	require.NoError(t, err)
	_, err = m.Publish(ctx, s, fixtures.AutomationPaymentRecoveryID, testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationPaymentRecoveryID))
	require.NoError(t, err)
	published := versionsOf(t, env, fixtures.AutomationPaymentRecoveryID)

	resaved, err := m.Update(ctx, s, fixtures.AutomationPaymentRecoveryID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationPaymentRecoveryID)),
		ExitEvents: &exits, GoalEvent: goal})
	require.NoError(t, err)

	_, draft := versioneddefinition.LiveAndDraft(resaved)
	assert.Nil(t, draft)
	versions := versionsOf(t, env, fixtures.AutomationPaymentRecoveryID)
	assert.Equal(t, published, versions)
}
