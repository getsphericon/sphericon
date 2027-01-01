package automations_test

import (
	"context"
	"sync"
	"testing"
	"time"

	entgo "entgo.io/ent"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// ended is how an Enrollment ended, and when it was last written.
type ended struct {
	ID        int64
	State     runstate.ProgressState
	EndedAt   *time.Time
	UpdatedAt time.Time
}

func endOf(run *ent.AutomationRun) ended {
	return ended{ID: run.ID, State: run.ProgressState, EndedAt: run.EndedAt, UpdatedAt: run.UpdatedAt}
}

// Deactivate ends the Enrollments in flight (ADR 0212): every active one is exited, ended now, and
// the answer says how many; the finished ones are left as they ended.
func TestDeactivateEndsEveryActiveEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	waiting := []int64{fixtures.AutomationRunWelcomeWaitingID, fixtures.AutomationRunWelcomeWaitingLaterID, fixtures.AutomationRunFenceWelcomeAliceID}
	finished := []int64{fixtures.AutomationRunWelcomeCompletedID, fixtures.AutomationRunWelcomeExitedID}
	before := lo.Map(env.Unscoped.AutomationRun.Query().Where(automationrun.IDIn(finished...)).Order(ent.Asc(automationrun.FieldID)).AllX(ctx), func(r *ent.AutomationRun, _ int) ended { return endOf(r) })
	earliest := time.Now().Add(-time.Second)

	off, err := m.Deactivate(ctx, s, fixtures.AutomationWelcomeSeriesID)

	require.NoError(t, err)
	assert.Equal(t, definitionstate.ActivityStateInactive, off.Automation.ActivityState)
	assert.Equal(t, 3, off.Ended, "the three Enrollments the fixtures hold active")
	for _, id := range waiting {
		run := env.Unscoped.AutomationRun.GetX(ctx, id)
		assert.Equal(t, runstate.ProgressStateExited, run.ProgressState)
		require.NotNil(t, run.EndedAt)
		assert.WithinRange(t, *run.EndedAt, earliest, time.Now().Add(time.Second))
		assert.Nil(t, run.ResumeAt, "no resume is pending")
	}
	after := lo.Map(env.Unscoped.AutomationRun.Query().Where(automationrun.IDIn(finished...)).Order(ent.Asc(automationrun.FieldID)).AllX(ctx), func(r *ent.AutomationRun, _ int) ended { return endOf(r) })
	assert.Equal(t, before, after, "a finished Enrollment is untouched")
	exits := testhelper.Queued[*orchestrationevents.EnrollmentChange](t, env, systemevent.AutomationExited)
	exited := lo.Map(exits, func(e *orchestrationevents.EnrollmentChange, _ int) int64 { return e.ContactID })
	assert.Equal(t, []int64{fixtures.ContactBouncedID, fixtures.ContactTelegramErasableID, fixtures.ContactAliceID}, exited, "each end is recorded as an automation.exited event, as an exit is, in the order of the Enrollments' ids")
}

// A goal reached Enrollment, like a completed one, is not an Enrollment in flight.
func TestDeactivateLeavesAGoalReachedEnrollmentAlone(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	runID, contactID := recoveryRun(t, env)
	handEvent(t, env, contactID, recoveryGoal, time.Now())
	reached := env.Unscoped.AutomationRun.GetX(ctx, runID)
	require.Equal(t, runstate.ProgressStateGoalReached, reached.ProgressState)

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
	s := scoped.New(env.DB, fixtures.AcmeID)
	_, err := m.Deactivate(ctx, s, fixtures.AutomationWelcomeSeriesID)
	require.NoError(t, err)

	again, err := m.Deactivate(ctx, s, fixtures.AutomationWelcomeSeriesID)

	require.NoError(t, err)
	assert.Equal(t, 0, again.Ended)
}

// The report counts the Enrollments Deactivate ended as exited, on the day of the deactivation: the
// fixtures hold three active ones in Welcome series and no exit in the period.
func TestTheReportCountsDeactivatedEnrollmentsAsExitedToday(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	read := func() automations.Results {
		report, err := testhelper.Module[*automations.Reports](env).ReportOf(ctx, s, fixtures.AutomationWelcomeSeriesID, automations.ReportInput{Period: reportday.Last(7)})
		require.NoError(t, err)
		return report.Results
	}
	before := read()

	off, err := m.Deactivate(ctx, s, fixtures.AutomationWelcomeSeriesID)
	require.NoError(t, err)
	after := read()

	assert.Equal(t, 3, off.Ended)
	assert.Equal(t, 0, before.Current.Exited, "no fixture Enrollment exited in the period")
	assert.Equal(t, 3, after.Current.Exited, "the three Deactivate ended")
	assert.Equal(t, 0, before.Series[len(before.Series)-1].Exited, "on the last day of the period, today, the fixtures hold none")
	assert.Equal(t, 3, after.Series[len(after.Series)-1].Exited, "on the last day of the period, today")
}

// An Enrollment Deactivate ends is left exactly as the ordinary exit of one leaves it: the state,
// when it ended, the Step and the Events it kept, and the System event that records the end.
func TestDeactivateEndsAnEnrollmentAsAnExitDoes(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	exitedByExit, endedByDeactivate := int64(fixtures.AutomationRunWelcomeWaitingID), int64(fixtures.AutomationRunWelcomeWaitingLaterID)
	contact := env.Unscoped.AutomationRun.GetX(ctx, exitedByExit).ContactID
	require.NoError(t, env.Bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		did, err := m.Exit(ctx, ts, fixtures.AutomationWelcomeSeriesID, contact)
		assert.True(t, did)
		return err
	}))

	_, err := m.Deactivate(ctx, s, fixtures.AutomationWelcomeSeriesID)
	require.NoError(t, err)

	shape := func(id int64) map[string]any {
		run := env.Unscoped.AutomationRun.GetX(ctx, id)
		records := env.Unscoped.AutomationStepRecord.Query().Where(automationsteprecord.RunID(id)).AllX(ctx)
		return map[string]any{
			"state": run.ProgressState, "ended": run.EndedAt != nil, "resume": run.ResumeAt,
			"deferredSince": run.DeferredSince, "deferralCause": run.DeferralCause,
			"records": lo.Map(records, func(r *ent.AutomationStepRecord, _ int) bool {
				return r.LeftAt != nil && r.AwaitedEventID == nil && r.HTTPStatus == nil
			}),
		}
	}
	assert.Equal(t, shape(exitedByExit), shape(endedByDeactivate))
	changes := testhelper.Queued[*orchestrationevents.EnrollmentChange](t, env, systemevent.AutomationExited)
	byContact := lo.GroupBy(changes, func(c *orchestrationevents.EnrollmentChange) int64 { return c.ContactID })
	exit := byContact[contact][0]
	other := byContact[env.Unscoped.AutomationRun.GetX(ctx, endedByDeactivate).ContactID][0]
	assert.Equal(t, "direct", exit.Reason)
	assert.Equal(t, "deactivated", other.Reason)
	assert.Equal(t, exit.AutomationID, other.AutomationID)
	assert.NotEqual(t, exit.EnrollmentID, other.EnrollmentID)
}

// An Enrollment erased with its Contact between the moment Deactivate reads it and its turn is
// skipped and not counted: the others end and the Automation is deactivated.
func TestDeactivateSkipsAnEnrollmentErasedMeanwhile(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	var once sync.Once
	erased := int64(fixtures.AutomationRunWelcomeWaitingLaterID)
	env.DB.Use(func(next entgo.Mutator) entgo.Mutator {
		return entgo.MutateFunc(func(ctx context.Context, mut entgo.Mutation) (entgo.Value, error) {
			if run, ok := mut.(*ent.AutomationRunMutation); ok && mut.Op().Is(entgo.OpUpdate|entgo.OpUpdateOne) {
				var err error
				// test writes: the erasure of the Enrollment's Contact, which removes the Enrollment, lands between the read of the Enrollments and the write of their end
				once.Do(func() { err = testhelper.UnscopedOf(run.Client()).AutomationRun.DeleteOneID(erased).Exec(ctx) })
				if err != nil {
					return nil, err
				}
			}
			return next.Mutate(ctx, mut)
		})
	})

	off, err := m.Deactivate(ctx, scoped.New(env.DB, fixtures.AcmeID), fixtures.AutomationWelcomeSeriesID)

	require.NoError(t, err)
	assert.Equal(t, 2, off.Ended, "the Enrollment erased meanwhile is not counted")
	assert.Equal(t, definitionstate.ActivityStateInactive, off.Automation.ActivityState)
	exits := testhelper.Queued[*orchestrationevents.EnrollmentChange](t, env, systemevent.AutomationExited)
	exited := lo.Map(exits, func(e *orchestrationevents.EnrollmentChange, _ int) int64 { return e.ContactID })
	assert.Equal(t, []int64{fixtures.ContactBouncedID, fixtures.ContactAliceID}, exited, "the two that remained")
}
