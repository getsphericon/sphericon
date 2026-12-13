package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/ruleaction"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestRuleActionEnrollsTheContactInAnAutomation(t *testing.T) {
	env := testhelper.Setup(t)

	f := runFiring(t, env, fixtures.RuleFiringEnrollGreetingPendingID)

	results := f.Results
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.Enroll, Status: ruleaction.Succeeded}}, results)
	run, err := env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(fixtures.AutomationJobsGreetingID), automationrun.ContactID(fixtures.ContactBobID)).
		Only(t.Context())
	require.NoError(t, err)
	steps := env.JobsOf(t, jobkind.RunStep.Kind)
	firstStep := stepJob(t, env, run.ID, 0)
	assert.Contains(t, steps, firstStep, "the run starts stepping")
}

func TestRuleActionSkipsAnAutomationThatIsNotActive(t *testing.T) {
	env := testhelper.Setup(t)
	require.NoError(t, env.DB.Scoped(fixtures.AcmeID).Automation().Archive(t.Context(), fixtures.AutomationJobsSingleEmailID, time.Now()))

	draft := runFiring(t, env, fixtures.RuleFiringEnrollDraftPendingID)
	archived := runFiring(t, env, fixtures.RuleFiringEnrollSingleEmailPendingID)

	for _, f := range []*ent.RuleFiring{draft, archived} {
		res := f.Results
		require.Equal(t, []ruleaction.Outcome{ruleaction.Skipped}, resultOutcomes(res))
		assert.NotEmpty(t, res[0].Detail)
	}
	enrolled := env.Unscoped.AutomationRun.Query().
		Where(automationrun.ContactID(fixtures.ContactBobID), automationrun.AutomationIDIn(fixtures.AutomationJobsGreetingInactiveID, fixtures.AutomationJobsSingleEmailID)).
		IDsX(t.Context())
	assert.Empty(t, enrolled)
}

// The Rule job reads the Automation before the Enrollment's lock: one deactivated since enrolls
// nobody, because the Enrollment checks it again under that lock, as an Enrollment from a Trigger
// does (ADR 0099).
func TestAnAutomationDeactivatedAfterTheRuleJobsCheckEnrollsNobody(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	_, err := testhelper.Module[*automations.Module](env).
		Deactivate(ctx, s, fixtures.AutomationJobsGreetingID)
	require.NoError(t, err)

	// test writes: enrolling on the Rule's firing is the operation under test: the Automation deactivated since the job's check must enroll nobody under the lock
	made, err := testhelper.Module[*automations.StepExecution](env).EnrollOnRule(ctx, s, automations.EnrollOnRuleInput{AutomationID: fixtures.AutomationJobsGreetingID, ContactID: fixtures.ContactBobID, SourceID: "evt-deactivated"})

	require.ErrorIs(t, err, automations.ErrInactive)
	assert.False(t, made.Enrolled)
	enrolled := env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(fixtures.AutomationJobsGreetingID), automationrun.ContactID(fixtures.ContactBobID)).
		ExistX(ctx)
	assert.False(t, enrolled)
}

func TestRuleActionSkipsAContactAlreadyEnrolled(t *testing.T) {
	env := testhelper.Setup(t)
	greeting := func() []int64 {
		return env.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(fixtures.AutomationJobsGreetingID)).IDsX(t.Context())
	}
	before := greeting()

	// Carol was enrolled in the greeting before: under `once` it enrolls her once, even though that
	// run is over, and the result names the reason the entry checks recorded.
	f := runFiring(t, env, fixtures.RuleFiringEnrollGreetingCarolID)

	res := f.Results
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.Enroll, Status: ruleaction.Skipped, Detail: "the entry was skipped: once"}}, res)
	after := greeting()
	assert.ElementsMatch(t, before, after)
	steps := env.JobsOf(t, jobkind.RunStep.Kind)
	assert.Empty(t, steps)
}

// A Rule's Enrollment begins when the Event the Rule fired on occurred (#751), not when the
// Actions job runs: the Contact paid after that Event, so the Enrollment is made already at its
// goal, the Action succeeded and no step is queued. It keeps that Event's action and properties
// (#752), as the Rule's own http Action binds them.
func TestARuleEnrollmentBeginsWhenTheEventTheRuleFiredOnOccurred(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	fired, err := env.Unscoped.Event.Get(ctx, fixtures.EventRecoveryRuleTriggerID)
	require.NoError(t, err)

	f := fireAndRun(t, env, fixtures.ContactPaidBeforeEnrolledID, fixtures.EventRecoveryRuleTriggerAction, *fired.SourceID)

	run, err := env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(fixtures.AutomationPaymentRecoveryID), automationrun.ContactID(fixtures.ContactPaidBeforeEnrolledID)).
		Only(ctx)
	require.NoError(t, err)
	results := f.Results
	steps := env.JobsOf(t, jobkind.RunStep.Kind)
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.Enroll, Status: ruleaction.Succeeded}}, results)
	assert.Equal(t, automationrun.ProgressStateGoalReached, run.ProgressState)
	assert.WithinDuration(t, fired.OccurredAt, run.BeganAt, time.Microsecond)
	assert.Empty(t, steps, "no step runs after the goal")
	assert.Equal(t, new(fixtures.EventRecoveryRuleTriggerAction), run.EventAction)
	assert.Equal(t, fired.Properties, run.EventProperties)
}
