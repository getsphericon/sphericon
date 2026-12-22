package jobs_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// The fixture Automation AutomationJobsWaitUntil waits until the next weekday at 09:00 in the
// Contact's zone, then sends an email (ADR 0126). Its moments are read on 15 January 2027, a
// Friday, away from any daylight-saving change.

// waitUntilEnv is the env on a clock at the moment given, and that clock.
func waitUntilEnv(t *testing.T, at time.Time) (*testhelper.TestEnv, *testhelper.Clock) {
	t.Helper()
	clock := testhelper.NewClock(at)
	return testhelper.Setup(t, testhelper.WithClock(clock.Now)), clock
}

// enrollInWaitUntil enrolls the Contact in AutomationJobsWaitUntil on its Trigger, the Event
// occurring at the clock's moment, and returns its one Enrollment. Only the test whose subject is
// the entry into the Wait until uses it; the others start from AutomationRunJlWaitUntilLiam.
func enrollInWaitUntil(t *testing.T, env *testhelper.TestEnv, clock *testhelper.Clock, contactID int64) int64 {
	t.Helper()
	// test writes: the trigger Event at the clock's moment is the entry into the Wait until that its one test asserts
	err := testhelper.Module[*automations.StepExecution](env).OnEvent(t.Context(), env.DB.Scoped(fixtures.AcmeID), testhelper.PublishedAutomationOccurrence(t.Context(), t, env, fixtures.AcmeID, automations.OnEventInput{
		ContactID: contactID,
		Event:     automations.Event{Action: triggerOf(t, env, fixtures.AutomationJobsWaitUntilID), OccurredAt: clock.Now()},
	}))
	require.NoError(t, err)
	return enrollmentOf(t, env, fixtures.AutomationJobsWaitUntilID, contactID)
}

func zoneOf(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	require.NoError(t, err)
	return loc
}

// Wait until "the next weekday at 9:00", reached on Friday at 18:00 in the Contact's New York,
// stands on the Step until Monday at 9:00 there: its due moment is on the Enrollment and in the
// Step record, and its one job is queued for then. A restart that runs the job before then neither
// moves the Enrollment nor queues the job twice; at that moment the next Step runs.
func TestAWaitUntilTheNextWeekdayStandsOnItUntilMondayInTheContactsZone(t *testing.T) {
	newYork := zoneOf(t, "America/New_York")
	env, clock := waitUntilEnv(t, time.Date(2027, time.January, 15, 18, 0, 0, 0, newYork))
	ctx := t.Context()
	monday := time.Date(2027, time.January, 18, 9, 0, 0, 0, newYork)
	fs := newMailbox()
	stepper := stepperAt(env, newMod(env, resolvingTo(fs.sender)), clock.Now)
	// test writes: the entry is the operation under test: the Wait until computes its due moment, records it and queues its job as the Enrollment reaches it.
	runID := enrollInWaitUntil(t, env, clock, fixtures.ContactLiamID)

	reached := env.Unscoped.AutomationRun.GetX(ctx, runID)
	records := stepRecordsOf(t, env, runID)
	waitStep := env.StepIDAt(t, runID, 0)
	waitJob := stepJob(t, env, runID, 0)
	require.NotNil(t, reached.ResumeAt)
	require.Equal(t, []automationstep.ID{waitStep}, recordStepIDs(records))
	assert.Equal(t, waitStep, lo.FromPtr(reached.CurrentStepID), "the Enrollment stands on the Wait until")
	assert.WithinDuration(t, monday, *reached.ResumeAt, 0, "due on Monday at 9:00 in New York")
	assert.Equal(t, reached.ResumeAt, records[0].DueAt, "the Step record keeps the due moment")
	queued := queuedSteps(t, env)
	assert.Equal(t, []map[string]any{waitJob}, queued, "its own job is queued, and nothing else")
	schedules := env.JobSchedules(t, automations.RunStepArgs{}.Kind())
	require.NotEmpty(t, schedules)
	assert.WithinDuration(t, monday, schedules[0], time.Millisecond, "for the due moment")

	clock.Set(time.Date(2027, time.January, 16, 12, 0, 0, 0, newYork)) // a restart on Saturday
	ran := env.RunNextStep(t, stepper)
	require.True(t, ran)

	restarted := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Empty(t, fs.sent(), "the email after the Wait until is not sent early")
	assert.Equal(t, waitStep, lo.FromPtr(restarted.CurrentStepID), "the Enrollment stays on the Wait until")
	assert.Equal(t, reached.ResumeAt, restarted.ResumeAt, "the due moment is not computed again")
	requeued := queuedSteps(t, env)
	assert.Equal(t, []map[string]any{waitJob}, requeued, "the job is queued once")

	clock.Set(monday)
	env.RunQueuedSteps(t, stepper)

	ended := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, []string{fixtures.ContactLiamEmail}, fs.recipients(), "at the due moment the next Step sends")
	assert.Equal(t, runstate.ProgressStateCompleted, ended.ProgressState)
}

// A Contact with no time zone waits for 9:00 in the Workspace time zone (Bea of JeBerlin, a Workspace in Berlin).
func TestAWaitUntilOfAContactWithNoZoneReadsTheWorkspaceTimeZone(t *testing.T) {
	berlin := zoneOf(t, "Europe/Berlin")
	env, clock := waitUntilEnv(t, time.Date(2027, time.January, 15, 18, 0, 0, 0, berlin))
	ctx := t.Context()
	// test writes: the entry is the operation under test: the Wait until computes its due moment in the zone of the Workspace as the Enrollment reaches it.
	err := testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, env.DB.Scoped(fixtures.JeBerlinID), testhelper.PublishedAutomationOccurrence(t.Context(), t, env, fixtures.JeBerlinID, automations.OnEventInput{
		ContactID: fixtures.ContactJeBerlinBeaID,
		Event:     automations.Event{Action: triggerOf(t, env, fixtures.AutomationJeBerlinWaitUntilID), OccurredAt: clock.Now()},
	}))
	require.NoError(t, err)
	runID := enrollmentOf(t, env, fixtures.AutomationJeBerlinWaitUntilID, fixtures.ContactJeBerlinBeaID)

	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	require.NotNil(t, run.ResumeAt)
	assert.WithinDuration(t, time.Date(2027, time.January, 18, 9, 0, 0, 0, berlin), *run.ResumeAt, 0, "Monday at 9:00 in Berlin")
}

// The due moment is computed once: a Contact's time zone changed during the wait does not move it,
// and the Enrollment goes on at the moment it was due in the zone it had. Liam of JlWaitUntil stands on
// the Wait until since Friday 18:00 in New York, due Monday 09:00 there (AutomationRunJlWaitUntilLiam).
func TestAContactsTimeZoneChangedDuringAWaitUntilDoesNotMoveIt(t *testing.T) {
	newYork := zoneOf(t, "America/New_York")
	env, clock := waitUntilEnv(t, time.Date(2027, time.January, 15, 18, 0, 0, 0, newYork))
	ctx := t.Context()
	fs := newMailbox()
	stepper := stepperAt(env, newMod(env, resolvingTo(fs.sender)), clock.Now)
	monday := time.Date(2027, time.January, 18, 9, 0, 0, 0, newYork)
	runID := standingOn(t, env, fixtures.AutomationJlWaitUntilID, fixtures.ContactJlWaitUntilLiamID)

	held := env.Unscoped.Contact.GetX(ctx, fixtures.ContactJlWaitUntilLiamID)
	// test writes: the change of the Contact's time zone during the wait is the operation under test: it must not move the due moment.
	_, err := testhelper.Module[*contacts.Module](env).Update(ctx, env.DB.Scoped(fixtures.JlWaitUntilID), held.ID, contacts.UpdateInput{Origin: contactsource.Manual, Revision: new(held.Revision), TimeZone: patch.Set("Asia/Tokyo")})
	require.NoError(t, err)
	clock.Set(monday)
	env.RunQueuedSteps(t, stepper)

	records := stepRecordsOf(t, env, runID)
	require.NotEmpty(t, records)
	assert.WithinDuration(t, monday, *records[0].DueAt, 0, "the due moment stayed as it was computed")
	assert.Equal(t, []string{fixtures.ContactJlWaitUntilLiamEmail}, fs.recipients(), "the Enrollment went on at Monday 9:00 in New York")
}

// An exit Event recorded during a Wait until ends the Enrollment there, as anywhere else.
func TestAnExitEventDuringAWaitUntilEndsTheEnrollmentThere(t *testing.T) {
	newYork := zoneOf(t, "America/New_York")
	env, clock := waitUntilEnv(t, time.Date(2027, time.January, 15, 18, 0, 0, 0, newYork))
	ctx := t.Context()
	runID := standingOn(t, env, fixtures.AutomationJlWaitUntilID, fixtures.ContactJlWaitUntilLiamID)
	clock.Set(time.Date(2027, time.January, 16, 10, 0, 0, 0, newYork))

	// test writes: the exit Event during the wait is the operation under test: it ends the Enrollment on the Wait until.
	err := testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, env.DB.Scoped(fixtures.JlWaitUntilID), testhelper.PublishedAutomationOccurrence(ctx, t, env, fixtures.JlWaitUntilID, automations.OnEventInput{
		ContactID: fixtures.ContactJlWaitUntilLiamID,
		Event:     automations.Event{Action: "job_wait_until_left", OccurredAt: clock.Now()},
	}))
	require.NoError(t, err)

	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	records := stepRecordsOf(t, env, runID)
	waitStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, runstate.ProgressStateExited, run.ProgressState)
	assert.Equal(t, waitStep, lo.FromPtr(run.CurrentStepID), "it ended on the Wait until")
	require.Equal(t, []automationstep.ID{waitStep}, recordStepIDs(records))
	assert.NotNil(t, records[0].LeftAt, "the Wait until was left as the Enrollment ended")
}

// Erasing the Contact during a Wait until leaves its queued job to the worker (ADR 0021), which
// finds the Enrollment gone with the Contact and ends the job.
func TestTheQueuedJobOfAWaitUntilEndsAfterTheContactIsErased(t *testing.T) {
	newYork := zoneOf(t, "America/New_York")
	env, _ := waitUntilEnv(t, time.Date(2027, time.January, 15, 18, 0, 0, 0, newYork))
	runID := standingOn(t, env, fixtures.AutomationJlWaitUntilID, fixtures.ContactJlWaitUntilLiamID)
	waitJob := stepJob(t, env, runID, 0)
	queued := queuedSteps(t, env)
	require.Equal(t, []map[string]any{waitJob}, queued)

	// test writes: the Erasure during the wait is the operation under test: it leaves the Wait until's queued job to its worker.
	err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.JlWaitUntilID, apitokens.ScopeContactsErase)).ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactJlWaitUntilLiamID)})
	require.NoError(t, err)

	runSteps(t, env)

	left := queuedSteps(t, env)
	assert.Empty(t, left, "the Wait until's job ended with the Enrollment gone")
}
