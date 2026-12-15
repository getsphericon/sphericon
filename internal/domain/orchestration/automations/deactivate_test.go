package automations_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// ended is how an Enrollment ended, and when it was last written.
type ended struct {
	State     automationrun.ProgressState
	EndedAt   *time.Time
	UpdatedAt time.Time
}

func endOf(run *ent.AutomationRun) ended {
	return ended{State: run.ProgressState, EndedAt: run.EndedAt, UpdatedAt: run.UpdatedAt}
}

// Deactivate ends the Enrollments in flight (ADR 0212): every active one is exited, ended now, and
// the answer says how many; the finished ones are left as they ended.
func TestDeactivateEndsEveryActiveEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	waiting := []int64{fixtures.AutomationRunWelcomeWaitingID, fixtures.AutomationRunWelcomeWaitingLaterID, fixtures.AutomationRunFenceWelcomeAliceID}
	finished := []int64{fixtures.AutomationRunWelcomeCompletedID, fixtures.AutomationRunWelcomeExitedID}
	before := lo.Map(env.Unscoped.AutomationRun.Query().Where(automationrun.IDIn(finished...)).AllX(ctx), func(r *ent.AutomationRun, _ int) ended { return endOf(r) })
	earliest := time.Now().Add(-time.Second)

	off, err := m.Deactivate(ctx, s, fixtures.AutomationWelcomeSeriesID)

	require.NoError(t, err)
	assert.Equal(t, automation.ActivityStateInactive, off.Automation.ActivityState)
	assert.Equal(t, 3, off.Ended, "the three Enrollments the fixtures hold active")
	for _, id := range waiting {
		run := env.Unscoped.AutomationRun.GetX(ctx, id)
		assert.Equal(t, automationrun.ProgressStateExited, run.ProgressState)
		require.NotNil(t, run.EndedAt)
		assert.WithinRange(t, *run.EndedAt, earliest, time.Now().Add(time.Second))
		assert.Nil(t, run.ResumeAt, "no resume is pending")
	}
	after := lo.Map(env.Unscoped.AutomationRun.Query().Where(automationrun.IDIn(finished...)).AllX(ctx), func(r *ent.AutomationRun, _ int) ended { return endOf(r) })
	assert.Equal(t, before, after, "a finished Enrollment is untouched")
	exits := testhelper.Queued[*orchestrationevents.EnrollmentChange](t, env, systemevent.AutomationExited)
	exited := lo.Map(exits, func(e *orchestrationevents.EnrollmentChange, _ int) int64 { return e.ContactID })
	waitingContacts := lo.Map(waiting, func(id int64, _ int) int64 { return env.Unscoped.AutomationRun.GetX(ctx, id).ContactID })
	assert.ElementsMatch(t, waitingContacts, exited, "each end is recorded as an automation.exited event, as an exit is")
}

// A goal reached Enrollment, like a completed one, is not an Enrollment in flight.
func TestDeactivateLeavesAGoalReachedEnrollmentAlone(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	runID, contactID := recoveryRun(t, env)
	handEvent(t, env, contactID, recoveryGoal, time.Now())
	reached := env.Unscoped.AutomationRun.GetX(ctx, runID)
	require.Equal(t, automationrun.ProgressStateGoalReached, reached.ProgressState)

	off, err := m.Deactivate(ctx, s, fixtures.AutomationPaymentRecoveryID)

	require.NoError(t, err)
	assert.Equal(t, 0, off.Ended)
	assert.Equal(t, endOf(reached), endOf(env.Unscoped.AutomationRun.GetX(ctx, runID)))
}

// Deactivating an inactive Automation ends nothing and answers none.
func TestDeactivatingAnInactiveAutomationEndsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	_, err := m.Deactivate(ctx, s, fixtures.AutomationWelcomeSeriesID)
	require.NoError(t, err)

	again, err := m.Deactivate(ctx, s, fixtures.AutomationWelcomeSeriesID)

	require.NoError(t, err)
	assert.Equal(t, 0, again.Ended)
}

// The report counts the ended Enrollments as exited, on the day of the deactivation.
func TestTheReportCountsDeactivatedEnrollmentsAsExitedToday(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	read := func() automations.Results {
		report, err := m.ReportOf(ctx, s, fixtures.AutomationWelcomeSeriesID, automations.ReportInput{Period: automations.ReportPeriod7Days})
		require.NoError(t, err)
		return report.Results
	}
	before := read()

	off, err := m.Deactivate(ctx, s, fixtures.AutomationWelcomeSeriesID)
	require.NoError(t, err)
	after := read()

	assert.Equal(t, before.Current.Exited+off.Ended, after.Current.Exited)
	last := after.Series[len(after.Series)-1]
	assert.Equal(t, before.Series[len(before.Series)-1].Exited+off.Ended, last.Exited, "on the last day of the period, today")
}
