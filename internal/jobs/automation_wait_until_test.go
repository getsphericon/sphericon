package jobs_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The fixture Automation AutomationJobsWaitUntil waits until the next weekday at 09:00 in the
// Contact's zone, then sends an email (ADR 0126). Its moments are read on 15 January 2027, a
// Friday, away from any daylight-saving change.

// harnessClock is an Instance clock a test moves: the env reads it, and so does the Step execution
// the test builds on it.
type harnessClock struct{ now time.Time }

func (c *harnessClock) read() time.Time { return c.now }

// waitUntilEnv is the env on a clock at the moment given, and that clock.
func waitUntilEnv(t *testing.T, at time.Time) (*testhelper.TestEnv, *harnessClock) {
	t.Helper()
	clock := &harnessClock{now: at}
	return testhelper.Setup(t, testhelper.WithClock(clock.read)), clock
}

// enrollInWaitUntil enrolls the Contact in AutomationJobsWaitUntil on its Trigger, the Event
// occurring at the clock's moment, and returns its one Enrollment.
func enrollInWaitUntil(t *testing.T, env *testhelper.TestEnv, clock *harnessClock, contactID int64) int64 {
	t.Helper()
	err := testhelper.Module[*automations.StepExecution](env).OnEvent(t.Context(), env.DB.Scoped(fixtures.AcmeID), automations.OnEventInput{
		ContactID: contactID,
		Event:     automations.Event{Action: triggerOf(t, env, fixtures.AutomationJobsWaitUntilID), OccurredAt: clock.now},
	})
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
	fs := &fakeSender{}
	stepper := stepperAt(env, newMod(env, resolvingTo(fs), clock.read), clock.read)
	runID := enrollInWaitUntil(t, env, clock, fixtures.ContactLiamID)

	reached := env.DB.AutomationRun.GetX(ctx, runID)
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

	clock.now = time.Date(2027, time.January, 16, 12, 0, 0, 0, newYork) // a restart on Saturday
	ran := env.RunNextStep(t, stepper)
	require.True(t, ran)

	restarted := env.DB.AutomationRun.GetX(ctx, runID)
	assert.Empty(t, fs.sent, "the email after the Wait until is not sent early")
	assert.Equal(t, waitStep, lo.FromPtr(restarted.CurrentStepID), "the Enrollment stays on the Wait until")
	assert.Equal(t, reached.ResumeAt, restarted.ResumeAt, "the due moment is not computed again")
	requeued := queuedSteps(t, env)
	assert.Equal(t, []map[string]any{waitJob}, requeued, "the job is queued once")

	clock.now = monday
	env.RunQueuedSteps(t, stepper)

	ended := env.DB.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, []string{fixtures.ContactLiamEmail}, fs.recipients(), "at the due moment the next Step sends")
	assert.Equal(t, automationrun.StatusCompleted, ended.Status)
}

// A Contact with no time zone waits for 9:00 in the Workspace time zone.
func TestAWaitUntilOfAContactWithNoZoneReadsTheWorkspaceTimeZone(t *testing.T) {
	berlin := zoneOf(t, "Europe/Berlin")
	env, clock := waitUntilEnv(t, time.Date(2027, time.January, 15, 18, 0, 0, 0, berlin))
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	ws, err := acme.Workspace(ctx)
	require.NoError(t, err)
	_, err = testhelper.Module[*workspaces.Module](env).SetTimezone(ctx, acme, ws.Revision, "Europe/Berlin")
	require.NoError(t, err)

	runID := enrollInWaitUntil(t, env, clock, fixtures.ContactAliceID)

	run := env.DB.AutomationRun.GetX(ctx, runID)
	require.NotNil(t, run.ResumeAt)
	assert.WithinDuration(t, time.Date(2027, time.January, 18, 9, 0, 0, 0, berlin), *run.ResumeAt, 0, "Monday at 9:00 in Berlin")
}

// The due moment is computed once: a Contact's time zone changed during the wait does not move it,
// and the Enrollment goes on at the moment it was due in the zone it had.
func TestAContactsTimeZoneChangedDuringAWaitUntilDoesNotMoveIt(t *testing.T) {
	newYork := zoneOf(t, "America/New_York")
	env, clock := waitUntilEnv(t, time.Date(2027, time.January, 15, 18, 0, 0, 0, newYork))
	ctx := t.Context()
	fs := &fakeSender{}
	stepper := stepperAt(env, newMod(env, resolvingTo(fs), clock.read), clock.read)
	runID := enrollInWaitUntil(t, env, clock, fixtures.ContactLiamID)
	due := env.DB.AutomationRun.GetX(ctx, runID).ResumeAt

	updateContact(t, env, fixtures.ContactLiamID, contacts.UpdateInput{TimeZone: patch.Set("Asia/Tokyo")})
	clock.now = time.Date(2027, time.January, 18, 9, 0, 0, 0, newYork)
	env.RunQueuedSteps(t, stepper)

	records := stepRecordsOf(t, env, runID)
	require.NotEmpty(t, records)
	assert.Equal(t, due, records[0].DueAt, "the due moment stayed as it was computed")
	assert.Equal(t, []string{fixtures.ContactLiamEmail}, fs.recipients(), "the Enrollment went on at Monday 9:00 in New York")
}

// An exit Event recorded during a Wait until ends the Enrollment there, as anywhere else.
func TestAnExitEventDuringAWaitUntilEndsTheEnrollmentThere(t *testing.T) {
	newYork := zoneOf(t, "America/New_York")
	env, clock := waitUntilEnv(t, time.Date(2027, time.January, 15, 18, 0, 0, 0, newYork))
	ctx := t.Context()
	runID := enrollInWaitUntil(t, env, clock, fixtures.ContactLiamID)
	clock.now = time.Date(2027, time.January, 16, 10, 0, 0, 0, newYork)

	err := testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, env.DB.Scoped(fixtures.AcmeID), automations.OnEventInput{
		ContactID: fixtures.ContactLiamID,
		Event:     automations.Event{Action: "job_wait_until_left", OccurredAt: clock.now},
	})
	require.NoError(t, err)

	run := env.DB.AutomationRun.GetX(ctx, runID)
	records := stepRecordsOf(t, env, runID)
	waitStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, automationrun.StatusExited, run.Status)
	assert.Equal(t, waitStep, lo.FromPtr(run.CurrentStepID), "it ended on the Wait until")
	require.Equal(t, []automationstep.ID{waitStep}, recordStepIDs(records))
	assert.NotNil(t, records[0].LeftAt, "the Wait until was left as the Enrollment ended")
}

// Erasing the Contact during a Wait until removes its queued job with it.
func TestErasingTheContactDuringAWaitUntilRemovesTheQueuedJob(t *testing.T) {
	newYork := zoneOf(t, "America/New_York")
	env, clock := waitUntilEnv(t, time.Date(2027, time.January, 15, 18, 0, 0, 0, newYork))
	runID := enrollInWaitUntil(t, env, clock, fixtures.ContactLiamID)
	waitJob := stepJob(t, env, runID, 0)
	queued := queuedSteps(t, env)
	require.Equal(t, []map[string]any{waitJob}, queued)

	err := env.ExternalScoped(t, apitokens.ScopeContactsErase).ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ID: externalapi.EntityId(fixtures.ContactLiamID)})
	require.NoError(t, err)

	left := queuedSteps(t, env)
	assert.Empty(t, left, "the Wait until's job went with the Contact")
}
