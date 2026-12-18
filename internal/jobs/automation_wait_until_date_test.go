package jobs_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// The fixture Automation AutomationJeNewYorkWaitUntilDate waits until 3 days before the Contact's
// trial_ends_at at 10:00, and AutomationJeNewYorkWaitUntilBirthday until its next birthday at 10:00,
// each in the Contact's zone, then sends an email (ADR 0126). The Contacts of JeNewYork live in New
// York, each holding one state of the date; the Enrollments arrive on Friday 15 January 2027 at noon
// there.

// enrollOnItsTrigger enrolls the Contact of JeNewYork in the fixture Automation on its Trigger, the
// Event occurring at the clock's moment, and returns its one Enrollment. The entry is what its callers
// assert: the Wait until computes its due moment as the Enrollment reaches it.
func enrollOnItsTrigger(t *testing.T, env *testhelper.TestEnv, clock *testhelper.Clock, automationID, contactID int64) int64 {
	t.Helper()
	// test writes: the trigger Event at the clock's moment is the entry its callers assert: the Wait until computes its due moment as the Enrollment reaches it
	err := testhelper.Module[*automations.StepExecution](env).OnEvent(t.Context(), env.DB.Scoped(fixtures.JeNewYorkID), testhelper.PublishedAutomationOccurrence(t.Context(), t, env, fixtures.JeNewYorkID, automations.OnEventInput{
		ContactID: contactID,
		Event:     automations.Event{Action: triggerOf(t, env, automationID), OccurredAt: clock.Now()},
	}))
	require.NoError(t, err)
	return enrollmentOf(t, env, automationID, contactID)
}

// "3 days before trial_ends_at at 10:00" with the field ahead stands on the Step until that moment
// in the Contact's zone, then sends.
func TestAWaitUntilADateAheadStandsOnItUntilItsMoment(t *testing.T) {
	newYork := zoneOf(t, "America/New_York")
	env, clock := waitUntilEnv(t, time.Date(2027, time.January, 15, 12, 0, 0, 0, newYork))
	ctx := t.Context()
	fs := &fakeSender{}
	stepper := stepperAt(env, newMod(env, resolvingTo(fs)), clock.Now)
	sunday := time.Date(2027, time.January, 17, 10, 0, 0, 0, newYork)

	// test writes: the entry is the operation under test: the Wait until computes its due moment as the Enrollment reaches it.
	runID := enrollOnItsTrigger(t, env, clock, fixtures.AutomationJeNewYorkWaitUntilDateID, fixtures.ContactJeNewYorkTrialAheadID)

	waiting := env.Unscoped.AutomationRun.GetX(ctx, runID)
	records := stepRecordsOf(t, env, runID)
	waitStep := env.StepIDAt(t, runID, 0)
	require.NotNil(t, waiting.ResumeAt)
	require.Equal(t, []automationstep.ID{waitStep}, recordStepIDs(records))
	assert.Equal(t, waitStep, lo.FromPtr(waiting.CurrentStepID), "the Enrollment stands on the Wait until")
	assert.WithinDuration(t, sunday, *waiting.ResumeAt, 0, "due 3 days before the trial ends, at 10:00 in New York")
	assert.Nil(t, records[0].WentOn)
	assert.Empty(t, fs.sent)

	clock.Set(sunday)
	env.RunQueuedSteps(t, stepper)

	ended := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, automationrun.ProgressStateCompleted, ended.ProgressState)
	assert.Equal(t, []string{fixtures.ContactJeNewYorkTrialAheadEmail}, fs.recipients(), "at its moment the email after the Wait until is sent")
}

// With no moment ahead within 366 days the Enrollment goes on at once: the email after the Wait
// until is sent on arrival, and the Step record keeps why, with no due moment.
func TestAWaitUntilADateItCannotReachGoesOnAtOnceWithItsReason(t *testing.T) {
	for _, tc := range []struct {
		name    string
		contact int64
		email   string
		want    automationstep.WentOn
	}{
		{"the field in the past", fixtures.ContactJeNewYorkTrialPastID, fixtures.ContactJeNewYorkTrialPastEmail, automationstep.WentOnPast},
		{"no field", fixtures.ContactJeNewYorkNoFieldID, fixtures.ContactJeNewYorkNoFieldEmail, automationstep.WentOnNoDate},
		{"a field that holds no date", fixtures.ContactJeNewYorkNotADateID, fixtures.ContactJeNewYorkNotADateEmail, automationstep.WentOnNoDate},
		{"the field two years ahead", fixtures.ContactJeNewYorkTrialBeyondID, fixtures.ContactJeNewYorkTrialBeyondEmail, automationstep.WentOnBeyondBound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			newYork := zoneOf(t, "America/New_York")
			env, clock := waitUntilEnv(t, time.Date(2027, time.January, 15, 12, 0, 0, 0, newYork))
			ctx := t.Context()
			fs := &fakeSender{}
			stepper := stepperAt(env, newMod(env, resolvingTo(fs)), clock.Now)
			// test writes: the entry is the operation under test: the Wait until computes its due moment, or the reason it has none, as the Enrollment reaches it.
			runID := enrollOnItsTrigger(t, env, clock, fixtures.AutomationJeNewYorkWaitUntilDateID, tc.contact)

			env.RunQueuedSteps(t, stepper)

			ended := env.Unscoped.AutomationRun.GetX(ctx, runID)
			records := stepRecordsOf(t, env, runID)
			steps := []automationstep.ID{env.StepIDAt(t, runID, 0), env.StepIDAt(t, runID, 1)}
			require.Equal(t, steps, recordStepIDs(records))
			assert.Equal(t, automationrun.ProgressStateCompleted, ended.ProgressState)
			assert.Equal(t, []string{tc.email}, fs.recipients(), "the email after the Wait until is sent at once")
			assert.Equal(t, &tc.want, records[0].WentOn)
			assert.Nil(t, records[0].DueAt, "no moment to wait for")
			assert.Equal(t, new(automationsteprecord.OutcomeDone), records[0].Outcome)
			assert.Equal(t, records[0].ReachedAt, *records[0].LeftAt, "left as it was reached")
		})
	}
}

// "Until the next birthday at 10:00" waits for this year's birthday when it is ahead, and for next
// year's when it has passed.
func TestAWaitUntilTheNextBirthdayWaitsForThisYearsOrNextYears(t *testing.T) {
	newYork := zoneOf(t, "America/New_York")
	for _, tc := range []struct {
		name    string
		contact int64
		want    time.Time
	}{
		{"this year's, ahead", fixtures.ContactJeNewYorkBirthdayAheadID, time.Date(2027, time.March, 1, 10, 0, 0, 0, newYork)},
		{"next year's, this year's passed", fixtures.ContactJeNewYorkBirthdayPassedID, time.Date(2028, time.January, 10, 10, 0, 0, 0, newYork)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env, clock := waitUntilEnv(t, time.Date(2027, time.January, 15, 12, 0, 0, 0, newYork))
			ctx := t.Context()
			// test writes: the entry is the operation under test: the Wait until computes the next birthday as the Enrollment reaches it.
			runID := enrollOnItsTrigger(t, env, clock, fixtures.AutomationJeNewYorkWaitUntilBirthdayID, tc.contact)

			run := env.Unscoped.AutomationRun.GetX(ctx, runID)
			require.NotNil(t, run.ResumeAt)
			assert.WithinDuration(t, tc.want, *run.ResumeAt, 0)
		})
	}
}
