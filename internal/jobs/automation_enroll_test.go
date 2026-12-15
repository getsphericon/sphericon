package jobs_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationskippedentry"
	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Enroll step (ADR 0125), through the jobs that run it: the EnrollStep Workspace's Sources each
// enroll Uma in Target, which exits on `en_exit`, and the Ring pair enroll each other.

// startsEnrollStep records the Event of the action for Uma of the EnrollStep Workspace and runs
// the jobs it queues.
func startsEnrollStep(t *testing.T, env *testhelper.TestEnv, action string, properties map[string]any) {
	t.Helper()
	publishIn(t.Context(), t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.EnrollStepID, ContactID: fixtures.ContactEnrollStepUmaID, Action: action, Properties: properties,
	})
	env.PerformEnqueuedJobs(t)
}

// enrollRecordOf is the Step record of the Enrollment's first Step, the Enroll step.
func enrollRecordOf(t *testing.T, env *testhelper.TestEnv, runID int64) *ent.AutomationStepRecord {
	t.Helper()
	return recordOf(t, env, runID, env.StepIDAt(t, runID, 0))
}

// The Enroll step enrolls Uma in Target's live version as it is reached: the new Enrollment begins
// at the Step's moment and keeps the first one's `event`, which goes on to its next Step.
func TestAnEnrollStepEnrollsTheContactAndTheEnrollmentGoesOn(t *testing.T) {
	env := testhelper.Setup(t)
	source, target := int64(fixtures.AutomationEnrollSourceID), int64(fixtures.AutomationEnrollTargetID)

	startsEnrollStep(t, env, "en_go", map[string]any{"plan": "pro"})

	sourceRun := env.Unscoped.AutomationRun.GetX(t.Context(), enrollmentOf(t, env, source, fixtures.ContactEnrollStepUmaID))
	targetRun := env.Unscoped.AutomationRun.GetX(t.Context(), enrollmentOf(t, env, target, fixtures.ContactEnrollStepUmaID))
	record := enrollRecordOf(t, env, sourceRun.ID)
	waitID := env.StepIDAt(t, sourceRun.ID, 1)
	assert.Equal(t, waitID, lo.FromPtr(sourceRun.CurrentStepID), "the first Enrollment went on to its next Step")
	assert.Equal(t, automationrun.ProgressStateActive, targetRun.ProgressState)
	assert.Equal(t, int64(fixtures.AutomationEnrollTargetVersionID), targetRun.VersionID, "on the target's live version")
	assert.Equal(t, "en_go", lo.FromPtr(targetRun.EventAction))
	assert.Equal(t, map[string]any{"plan": "pro"}, targetRun.EventProperties)
	assert.Equal(t, lo.FromPtr(record.LeftAt), targetRun.BeganAt, "it begins at the Step's moment")
	assert.Equal(t, automationsteprecord.OutcomeDone, lo.FromPtr(record.Outcome))
	assert.ElementsMatch(t, []int64{source, target}, targetRun.Chain, "the enrolling chain with the target added")
}

// An exit Event of the target recorded before the Step does not end the Enrollment it makes.
func TestAnExitEventOfTheTargetRecordedBeforeTheStepDoesNotEndTheNewEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	target := int64(fixtures.AutomationEnrollTargetID)
	// test writes: the exit Event recorded before the Enroll step runs is the scenario: its time is earlier than the Step's moment
	publishIn(t.Context(), t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.EnrollStepID, ContactID: fixtures.ContactEnrollStepUmaID, Action: "en_exit",
	})
	env.PerformEnqueuedJobs(t)

	startsEnrollStep(t, env, "en_go", nil)

	targetRun := env.Unscoped.AutomationRun.GetX(t.Context(), enrollmentOf(t, env, target, fixtures.ContactEnrollStepUmaID))
	assert.Equal(t, automationrun.ProgressStateActive, targetRun.ProgressState)
}

// An Enroll step job executed twice makes one Enrollment.
func TestAnEnrollStepJobExecutedTwiceMakesOneEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	source, target := int64(fixtures.AutomationEnrollSourceID), int64(fixtures.AutomationEnrollTargetID)
	startsEnrollStep(t, env, "en_go", nil)
	runID := enrollmentOf(t, env, source, fixtures.ContactEnrollStepUmaID)
	enrollStepID := env.StepIDAt(t, runID, 0)
	targetRunID := enrollmentOf(t, env, target, fixtures.ContactEnrollStepUmaID)

	// test writes: the repeated execution of the Enroll step is the operation under test: it must make nothing new
	err := testhelper.Module[*automations.StepExecution](env).Step(t.Context(), env.DB.Scoped(fixtures.EnrollStepID), runID, enrollStepID)

	require.NoError(t, err)
	again := enrollmentOf(t, env, target, fixtures.ContactEnrollStepUmaID, "the Contact still has one Enrollment in the target")
	assert.Equal(t, targetRunID, again)
}

// An entry the target's checks refuse skips the Step with the check's reason, in the Step record
// and in the target's skipped entries, and the Enrollment goes on: an active Enrollment is
// `active_enrollment`, an earlier one under `once` is `once`.
func TestAnEnrollStepIntoATargetThatRefusesTheEntryIsSkippedWithTheReason(t *testing.T) {
	env := testhelper.Setup(t)
	target := int64(fixtures.AutomationEnrollTargetID)
	startsEnrollStep(t, env, "en_go", nil)

	startsEnrollStep(t, env, "en_go_second", nil)

	secondRun := enrollmentOf(t, env, fixtures.AutomationEnrollSourceSecondID, fixtures.ContactEnrollStepUmaID)
	record := enrollRecordOf(t, env, secondRun)
	secondRow := env.Unscoped.AutomationRun.GetX(t.Context(), secondRun)
	assert.Equal(t, automationsteprecord.OutcomeSkipped, lo.FromPtr(record.Outcome))
	assert.Equal(t, automationsteprecord.EntrySkipReasonActiveEnrollment, lo.FromPtr(record.EntrySkipReason))
	secondWaitID := env.StepIDAt(t, secondRun, 1)
	assert.Equal(t, secondWaitID, lo.FromPtr(secondRow.CurrentStepID), "the Enrollment went on")
	activeSkips := skipsOf(t, env, fixtures.EnrollStepID, target, fixtures.ContactEnrollStepUmaID)
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonActiveEnrollment}, activeSkips)

	startsEnrollStep(t, env, "en_exit", nil)
	startsEnrollStep(t, env, "en_go_third", nil)

	thirdRun := enrollmentOf(t, env, fixtures.AutomationEnrollSourceThirdID, fixtures.ContactEnrollStepUmaID)
	thirdRecord := enrollRecordOf(t, env, thirdRun)
	assert.Equal(t, automationsteprecord.EntrySkipReasonOnce, lo.FromPtr(thirdRecord.EntrySkipReason))
	onceSkips := skipsOf(t, env, fixtures.EnrollStepID, target, fixtures.ContactEnrollStepUmaID)
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonOnce, automationskippedentry.ReasonActiveEnrollment}, onceSkips)
}

// An inactive target takes no entry: the Step records `inactive_target` and the target records no
// skipped entry.
func TestAnEnrollStepIntoAnInactiveTargetRecordsNoSkippedEntry(t *testing.T) {
	env := testhelper.Setup(t)
	target := int64(fixtures.AutomationEnrollTargetInactiveID)

	startsEnrollStep(t, env, "en_go_inactive", nil)

	runID := enrollmentOf(t, env, fixtures.AutomationEnrollSourceInactiveID, fixtures.ContactEnrollStepUmaID)
	record := enrollRecordOf(t, env, runID)
	skips := skipsOf(t, env, fixtures.EnrollStepID, target, fixtures.ContactEnrollStepUmaID)
	assert.Equal(t, automationsteprecord.EntrySkipReasonInactiveTarget, lo.FromPtr(record.EntrySkipReason))
	assert.Empty(t, skips)
	targetRuns := env.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(target)).AllX(t.Context())
	assert.Empty(t, targetRuns)
}

// A enrolling B enrolling A records `cycle` at the second A: the chain survives the hand-offs.
func TestAnEnrollStepBackIntoTheAutomationOfItsChainIsSkippedAsACycle(t *testing.T) {
	env := testhelper.Setup(t)
	first, second := int64(fixtures.AutomationEnrollRingFirstID), int64(fixtures.AutomationEnrollRingSecondID)

	startsEnrollStep(t, env, "en_ring", nil)

	secondRun := enrollmentOf(t, env, second, fixtures.ContactEnrollStepUmaID, "A enrolled the Contact in B")
	record := enrollRecordOf(t, env, secondRun)
	skips := skipsOf(t, env, fixtures.EnrollStepID, first, fixtures.ContactEnrollStepUmaID)
	assert.Equal(t, automationsteprecord.EntrySkipReasonCycle, lo.FromPtr(record.EntrySkipReason))
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonCycle}, skips)
}

// The report counts, for each Enroll step, the Enrollments it made and the entries it skipped by
// reason, over the period, through /api.
func TestTheReportCountsWhatEachEnrollStepDidAndSkipped(t *testing.T) {
	env := testhelper.Setup(t)
	startsEnrollStep(t, env, "en_go", nil)
	startsEnrollStep(t, env, "en_go_second", nil)

	made := automationReport(t, env, fixtures.AutomationEnrollSourceID)
	skipped := automationReport(t, env, fixtures.AutomationEnrollSourceSecondID)

	sourceStep := env.StepIDAt(t, enrollmentOf(t, env, fixtures.AutomationEnrollSourceID, fixtures.ContactEnrollStepUmaID), 0)
	secondStep := env.StepIDAt(t, enrollmentOf(t, env, fixtures.AutomationEnrollSourceSecondID, fixtures.ContactEnrollStepUmaID), 0)
	assert.Equal(t, []externalapi.AutomationEnrollFigures{{StepId: externalapi.StepId(sourceStep), Done: 1}}, made.EnrollSteps)
	assert.Equal(t, []externalapi.AutomationEnrollFigures{
		{StepId: externalapi.StepId(secondStep), SkippedTotal: 1, Skipped: externalapi.AutomationEnrollSkippedCounts{ActiveEnrollment: 1}},
	}, skipped.EnrollSteps)
}

// An Enroll step of an older version that meets a target whose live version has since published a
// date Trigger skips with `date_trigger`: no entry check is made, the target records no skipped
// entry and takes no Enrollment but its occurrences, and the Enrollment moves on.
func TestAnEnrollStepIntoATargetThatNowHasADateTriggerIsSkippedWithoutASkippedEntry(t *testing.T) {
	env := testhelper.Setup(t)
	target := int64(fixtures.AutomationEnrollTargetDatedID)

	startsEnrollStep(t, env, "en_go_dated", nil)

	runID := enrollmentOf(t, env, fixtures.AutomationEnrollSourceDatedID, fixtures.ContactEnrollStepUmaID)
	record := enrollRecordOf(t, env, runID)
	row := env.Unscoped.AutomationRun.GetX(t.Context(), runID)
	assert.Equal(t, automationsteprecord.OutcomeSkipped, lo.FromPtr(record.Outcome))
	assert.Equal(t, automationsteprecord.EntrySkipReasonDateTrigger, lo.FromPtr(record.EntrySkipReason))
	waitID := env.StepIDAt(t, runID, 1)
	assert.Equal(t, waitID, lo.FromPtr(row.CurrentStepID), "the Enrollment went on")
	skips := skipsOf(t, env, fixtures.EnrollStepID, target, fixtures.ContactEnrollStepUmaID)
	assert.Empty(t, skips)
	assert.Empty(t, env.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(target)).AllX(t.Context()))
}
