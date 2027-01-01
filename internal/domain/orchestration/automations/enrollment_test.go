package automations_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// contactIn is the fixture Contact of the Workspace with the id.
func contactIn(t *testing.T, s *scoped.Scoped, id int64) *ent.Contact {
	t.Helper()
	c, err := s.Contact().Get(t.Context(), id)
	require.NoError(t, err)
	return c
}

// enrollNow enrolls the Contact in the Automation as a Rule whose Event is no longer stored does:
// the Enrollment begins now and no Event began it. It reports whether one was made.
func enrollNow(t *testing.T, env *testhelper.TestEnv, s *scoped.Scoped, automationID, contactID int64) (bool, error) {
	t.Helper()
	// test writes: EnrollOnRule is the operation under test: every caller asserts whether it enrolled
	made, err := testhelper.Module[*automations.StepExecution](env).EnrollOnRule(t.Context(), s, automations.EnrollOnRuleInput{AutomationID: automationID, ContactID: contactID})
	return made.Enrolled, err
}

// runOf is the Contact's one Enrollment in the Automation.
func runOf(t *testing.T, env *testhelper.TestEnv, automationID, contactID int64) int64 {
	t.Helper()
	run := onlyRun(t, env, automationID, contactID)
	return run.ID
}

func TestEnrollIsOnceEverPerContactAndAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	c := contactIn(t, s, fixtures.ContactDanielSqlID)

	enrolled, err := enrollNow(t, env, s, fixtures.AutomationWelcomeSeriesID, c.ID)
	require.NoError(t, err)
	require.True(t, enrolled)
	run, err := s.AutomationRun().Get(ctx, runOf(t, env, fixtures.AutomationWelcomeSeriesID, c.ID))
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateActive, run.ProgressState)

	again, err := enrollNow(t, env, s, fixtures.AutomationWelcomeSeriesID, c.ID)
	require.NoError(t, err)
	assert.False(t, again, "a replayed trigger enrolls nothing")

	other, err := enrollNow(t, env, s, fixtures.AutomationHoldDemoID, c.ID)
	require.NoError(t, err)
	assert.True(t, other, "another Automation is a separate Enrollment")
}

func TestExitEndsOnlyAnActiveEnrollmentAndEnrollmentStaysOnceEver(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	runID := int64(fixtures.AutomationRunWelcomeWaitingID) // active, waiting in the Welcome series
	c := contactIn(t, s, env.Unscoped.AutomationRun.GetX(ctx, runID).ContactID)

	// test writes: the exit is the operation under test: it ends only an active enrollment
	exited, err := env.ExitEnrollment(ctx, s, fixtures.AutomationWelcomeSeriesID, c.ID)
	require.NoError(t, err)
	assert.True(t, exited)
	run, err := s.AutomationRun().Get(ctx, runID)
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateExited, run.ProgressState)
	assert.Nil(t, run.ResumeAt)

	// test writes: the second exit is the operation under test: an ended enrollment stays ended
	again, err := env.ExitEnrollment(ctx, s, fixtures.AutomationWelcomeSeriesID, c.ID)
	require.NoError(t, err)
	assert.False(t, again, "nothing active is left to exit")

	reenrolled, err := enrollNow(t, env, s, fixtures.AutomationWelcomeSeriesID, c.ID)
	require.NoError(t, err)
	assert.False(t, reenrolled, "an exited Contact is not enrolled again")
}

func TestExitEndsOneEnrollmentOfTheAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	waiting, err := s.AutomationRun().Get(ctx, fixtures.AutomationRunWelcomeWaitingID)
	require.NoError(t, err)

	// test writes: the exit is the operation under test: it ends one enrollment of the Automation
	exited, err := env.ExitEnrollment(ctx, s, fixtures.AutomationWelcomeSeriesID, waiting.ContactID)
	require.NoError(t, err)

	assert.True(t, exited)
	run, err := s.AutomationRun().Get(ctx, fixtures.AutomationRunWelcomeWaitingID)
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateExited, run.ProgressState)
	other, err := s.AutomationRun().Get(ctx, fixtures.AutomationRunWelcomeWaitingLaterID)
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateActive, other.ProgressState, "another Enrollment of the Automation goes on")
}

// A step job for an Enrollment that has left `active` neither completes nor fails it, and queues
// nothing: the lifecycle table decides that it can no longer move.
func TestAStepOfAnExitedEnrollmentLeavesItExited(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	runID := int64(fixtures.AutomationRunWelcomeExitedID)
	waiting, err := s.AutomationRun().Get(ctx, runID)
	require.NoError(t, err)

	require.NoError(t, testhelper.Module[*automations.StepExecution](env).Step(ctx, s, runID, lo.FromPtr(waiting.CurrentStepID)))
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).Step(ctx, s, runID, automationstep.ID{}))

	run, err := s.AutomationRun().Get(ctx, runID)
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateExited, run.ProgressState)
	assert.Equal(t, waiting.CurrentStepID, run.CurrentStepID)
	assert.Nil(t, run.FailureKind)
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestEnrollRefusesAContactOrAutomationOfAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	globex := scoped.New(env.DB, fixtures.GlobexID)
	c := contactIn(t, acme, fixtures.ContactDanielSqlID)

	_, err := enrollNow(t, env, globex, fixtures.AutomationGlobexID, c.ID)
	require.ErrorIs(t, err, scoped.ErrNotInWorkspace, "Globex cannot enroll an Acme Contact")
	_, err = enrollNow(t, env, acme, fixtures.AutomationGlobexID, c.ID)
	assert.ErrorIs(t, err, scoped.ErrNotInWorkspace, "Acme cannot enroll into a Globex Automation")
}

// A step job that expects the Enrollment elsewhere than it stands (delivered twice, or after a
// competing writer moved it) leaves it where it is and queues nothing.
func TestAStepJobForAnotherStepLeavesTheEnrollmentWhereItStands(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	runID := int64(fixtures.AutomationRunWelcomeWaitingID)
	before, err := s.AutomationRun().Get(ctx, runID)
	require.NoError(t, err)

	firstStep := env.StepIDAt(t, runID, 0)
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).Step(ctx, s, runID, firstStep))

	after, err := s.AutomationRun().Get(ctx, runID)
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateActive, after.ProgressState)
	assert.Equal(t, before.CurrentStepID, after.CurrentStepID)
	assert.Equal(t, before.ResumeAt, after.ResumeAt)
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued)
}

// An Event enrolls the Contact into an Automation only while it is active and its live version
// starts on that Event's action: a Publish that moves the Trigger, or a Deactivate, ends it.
func TestAnEventEnrollsOnlyWhileTheAutomationIsActiveOnThatTrigger(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	_, err := m.Update(ctx, s, fixtures.AutomationHoldDemoID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationHoldDemoID)), Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "hold_demo_moved"}}})
	require.NoError(t, err)
	_, err = m.Publish(ctx, s, fixtures.AutomationHoldDemoID, testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationHoldDemoID))
	require.NoError(t, err)

	handEvent(t, env, fixtures.ContactAliceID, "hold_demo", time.Now())
	afterTheOldTrigger := runsOf(t, env, fixtures.AutomationHoldDemoID, fixtures.ContactAliceID)
	_, err = m.Deactivate(ctx, s, fixtures.AutomationHoldDemoID)
	require.NoError(t, err)
	handEvent(t, env, fixtures.ContactAliceID, "hold_demo_moved", time.Now())
	whileInactive := runsOf(t, env, fixtures.AutomationHoldDemoID, fixtures.ContactAliceID)
	_, err = m.Publish(ctx, s, fixtures.AutomationHoldDemoID, testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationHoldDemoID))
	require.NoError(t, err)
	handEvent(t, env, fixtures.ContactAliceID, "hold_demo_moved", time.Now())
	onItsTrigger := runsOf(t, env, fixtures.AutomationHoldDemoID, fixtures.ContactAliceID)

	assert.Empty(t, afterTheOldTrigger, "the Trigger it was picked by is no longer live")
	assert.Empty(t, whileInactive, "an inactive Automation enrolls nobody")
	triggers := lo.Map(onItsTrigger, func(r *ent.AutomationRun, _ int) string { return lo.FromPtr(r.EventAction) })
	assert.Equal(t, []string{"hold_demo_moved"}, triggers, "active on that Trigger, it enrolls the Contact the refusals left alone")
}

func TestRuleCannotEnrollIntoDateTrigger(t *testing.T) {
	env := testhelper.Setup(t)
	made, err := enrollNow(t, env, scoped.New(env.DB, fixtures.OrDatedID), fixtures.AutomationOrDatedBirthdayID, fixtures.ContactOrDatedLocalID)
	require.ErrorIs(t, err, automations.ErrDateTriggerEnrolledInto)
	assert.False(t, made)
}

func TestReportDoesNotCountOldHTTPAsDraftEnroll(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.EnrollingID)
	m := testhelper.Module[*automations.Module](env)
	id := int64(fixtures.AutomationEnrollingCouponID)
	v := liveVersionOf(t, env, id)
	step := v.Steps.Steps[0]
	step.Payload = automationstep.Enroll{AutomationID: fixtures.AutomationEnrollingPurchaseID}
	path := automationstep.Root(step)
	revision := testhelper.AutomationRevisionIn(ctx, t, s, id)
	// test writes: reusing the HTTP Step id in an edited draft must preserve the report.
	a, err := m.Update(ctx, s, id, automations.UpdateInput{Revision: &revision, Steps: &path})
	require.NoError(t, err)
	draft := a.DraftVersion()
	require.NotNil(t, draft)
	assert.Equal(t, step.ID, draft.Steps.Steps[0].ID)
	report, err := testhelper.Module[*automations.Reports](env).ReportOf(ctx, s, id, automations.ReportInput{Period: reportday.Last(7)})
	require.NoError(t, err)
	assert.Empty(t, report.EnrollSteps)
}
