package jobs_test

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationskippedentry"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/logging"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The cycle guard (ADR 0127), through the jobs that carry a chain from an Event to the Steps it
// causes: the Automations of Ouroboros and of the Jc Workspaces that hold one chain each cause each other's Triggers, and an entry whose cause already
// passed through the Automation is skipped as `cycle`.

// tagIn applies the Tag to the Contact of the fixture Workspace ws in ctx, as a request would.
func tagIn(ctx context.Context, t *testing.T, env *testhelper.TestEnv, ws, contactID int64, name string) {
	t.Helper()
	// test writes: the Tag application is the trigger of the chain each caller asserts: its contact.tagged Event enrolls the Automation whose cycle skip the test reads
	_, err := testhelper.Module[*contacts.Module](env).ApplyTag(ctx, env.DB.Scoped(ws), contactID, name)
	require.NoError(t, err)
}

// skipsOf is why each of the Contact's entries into the Automation was skipped, newest first.
func skipsOf(t *testing.T, env *testhelper.TestEnv, ws, automationID, contactID int64) []automationskippedentry.Reason {
	t.Helper()
	page, err := testhelper.Module[*automations.Module](env).SkippedEntries(t.Context(), env.DB.Scoped(ws),
		pagination.Params{Page: 1, PageSize: 100}, automations.SkippedEntriesFilter{AutomationID: automationID, ContactID: contactID})
	require.NoError(t, err)
	return lo.Map(page.Items, func(e *ent.AutomationSkippedEntry, _ int) automationskippedentry.Reason { return e.Reason })
}

// A removes the Tag whose application starts it and B applies it back: B's Tag, caused by A's
// Step, does not enroll Uma in A again, and the skip says `cycle`. Otto's Tag, applied later in the
// same request (one correlation id) but caused by no Automation, still enrolls him in A.
func TestAChainThatComesBackToAnAutomationIsSkippedAsACycle(t *testing.T) {
	env := testhelper.Setup(t)
	a, b := int64(fixtures.AutomationOuroborosUntagRingID), int64(fixtures.AutomationOuroborosTagRingID)
	request := logging.WithRequestID(t.Context(), "req-ring")

	tagIn(request, t, env, fixtures.OuroborosID, fixtures.ContactOuroborosUmaID, "ring")
	env.PerformEnqueuedJobs(t)
	tagIn(request, t, env, fixtures.OuroborosID, fixtures.ContactOuroborosOttoID, "ring")
	env.PerformEnqueuedJobs(t)

	umaSkips := skipsOf(t, env, fixtures.OuroborosID, a, fixtures.ContactOuroborosUmaID)
	enrollmentOf(t, env, a, fixtures.ContactOuroborosUmaID, "Uma's own Tag enrolled her in A")
	enrollmentOf(t, env, b, fixtures.ContactOuroborosUmaID, "A's Step enrolled Uma in B")
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonCycle}, umaSkips)
	enrollmentOf(t, env, a, fixtures.ContactOuroborosOttoID, "an Event no Automation caused enrolls, whatever request it shares")
}

// An Automation on `contact.tagged` whose Step applies a Tag: its own `contact.tagged` never enrolls
// Uma in it again. Its Enrollment is still active then, waiting, and the skip is `cycle`, the
// earlier check, rather than `active_enrollment`.
func TestAnAutomationsOwnTagIsSkippedAsACycleRatherThanAnActiveEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	selfTagger := int64(fixtures.AutomationOuroborosSelfTaggerID)

	tagIn(t.Context(), t, env, fixtures.JcSelfID, fixtures.ContactJcSelfUmaID, "start")
	env.PerformEnqueuedJobs(t)

	enrolled := enrollmentOf(t, env, selfTagger, fixtures.ContactJcSelfUmaID)
	skips := skipsOf(t, env, fixtures.JcSelfID, selfTagger, fixtures.ContactJcSelfUmaID)
	run := env.Unscoped.AutomationRun.GetX(t.Context(), enrolled)
	assert.Equal(t, automationrun.ProgressStateActive, run.ProgressState, "the Enrollment waits after its Tag")
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonCycle}, skips)
}

// An Automation on `automation.completed`: Starter completes at once and enrolls Uma in it, which
// completes at once too, and its own `automation.completed` never enrolls her again. Its Enrollment
// ended, so `once` holds as well; the skip is `cycle`.
func TestAnAutomationsOwnCompletionIsSkippedAsACycle(t *testing.T) {
	env := testhelper.Setup(t)
	onCompleted := int64(fixtures.AutomationOuroborosOnCompletedID)

	publishIn(t.Context(), t, env, &events.CollectedEvent{WorkspaceID: fixtures.JcStarterID, ContactID: fixtures.ContactJcStarterUmaID, Action: "ouro_start"})
	env.PerformEnqueuedJobs(t)

	skips := skipsOf(t, env, fixtures.JcStarterID, onCompleted, fixtures.ContactJcStarterUmaID)
	enrollmentOf(t, env, onCompleted, fixtures.ContactJcStarterUmaID, "Starter's completion enrolls her")
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonCycle}, skips)
}

// A waits an hour before it removes the Tag, and B applies it back: the chain survives the wait,
// which a Step resumed later reads from its Enrollment, and the entry into A is still `cycle`.
func TestAChainThroughAWaitIsStillSkippedAsACycle(t *testing.T) {
	env := testhelper.Setup(t)
	a, b := int64(fixtures.AutomationOuroborosWaitThenUntagRingID), int64(fixtures.AutomationJcRingWaitTagRingID)
	tagIn(t.Context(), t, env, fixtures.JcRingWaitID, fixtures.ContactJcRingWaitUmaID, "ring")
	env.PerformEnqueuedJobs(t)
	enrollmentOf(t, env, a, fixtures.ContactJcRingWaitUmaID, "Uma waits in A")

	ran := env.RunNextStep(t, stepperOf(env, resolvingTo(&fakeSender{})))
	env.PerformEnqueuedJobs(t)

	require.True(t, ran, "the wait was queued")
	skips := skipsOf(t, env, fixtures.JcRingWaitID, a, fixtures.ContactJcRingWaitUmaID)
	enrollmentOf(t, env, b, fixtures.ContactJcRingWaitUmaID, "A's Step after the wait enrolled Uma in B")
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonCycle}, skips)
}

// Uma reaches Goal's goal, and a Rule on `automation.goal_reached` enrolls her in Goal: the Rule's
// Enroll is skipped as `cycle`, since the goal it fired on was Goal's own.
func TestARulesEnrollBackIntoTheAutomationItsEventCameFromIsSkippedAsACycle(t *testing.T) {
	env := testhelper.Setup(t)
	goal := int64(fixtures.AutomationOuroborosGoalID)
	publishIn(t.Context(), t, env, &events.CollectedEvent{WorkspaceID: fixtures.JcGoalID, ContactID: fixtures.ContactJcGoalUmaID, Action: "ouro_go"})
	env.PerformEnqueuedJobs(t)

	publishIn(t.Context(), t, env, &events.CollectedEvent{WorkspaceID: fixtures.JcGoalID, ContactID: fixtures.ContactJcGoalUmaID, Action: "ouro_paid"})
	env.PerformEnqueuedJobs(t)

	enrolled := enrollmentOf(t, env, goal, fixtures.ContactJcGoalUmaID)
	run := env.Unscoped.AutomationRun.GetX(t.Context(), enrolled)
	skips := skipsOf(t, env, fixtures.JcGoalID, goal, fixtures.ContactJcGoalUmaID)
	firing, err := env.Unscoped.RuleFiring.Query().Where(rulefiring.RuleID(fixtures.RuleOuroborosEnrollOnGoalID)).Only(t.Context())
	assert.Equal(t, automationrun.ProgressStateGoalReached, run.ProgressState)
	require.NoError(t, err, "the Rule fired on the goal")
	assert.Equal(t, int64(fixtures.ContactJcGoalUmaID), firing.ContactID)
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonCycle}, skips)
}

// A click of the Automation's own email carries no chain, so the guard does not see it: it runs the
// entry checks like any Event. While Uma's Enrollment is active it is skipped as
// `active_enrollment`, and after the Enrollment ended, under `once`, as `once`.
func TestAClickOnTheAutomationsOwnEmailIsBoundedByTheEntryChecks(t *testing.T) {
	env := testhelper.Setup(t)
	onClick := int64(fixtures.AutomationOuroborosOnClickID)
	click := func(at time.Time) *sendingevents.MessageClick {
		return &sendingevents.MessageClick{
			Channel: channels.Email, WorkspaceID: fixtures.JcClickID, ContactID: fixtures.ContactJcClickUmaID,
			Email: fixtures.ContactJcClickUmaEmail, AutomationID: onClick, ObservedAt: at,
		}
	}
	// Uma's Enrollment, begun by an earlier click, is active in the fixtures.
	publishIn(t.Context(), t, env, click(time.Now().Add(-time.Hour)))
	env.PerformEnqueuedJobs(t)
	whileActive := skipsOf(t, env, fixtures.JcClickID, onClick, fixtures.ContactJcClickUmaID)
	// test writes: exiting Uma's Enrollment, whose `exited` result is asserted, is the transition between the clicks: the click before it skips as active_enrollment and the one after it as once
	exited, err := env.ExitEnrollment(t.Context(), env.DB.Scoped(fixtures.JcClickID), onClick, fixtures.ContactJcClickUmaID)
	require.NoError(t, err)
	publishIn(t.Context(), t, env, click(time.Now().Add(time.Minute)))
	env.PerformEnqueuedJobs(t)

	afterEnd := skipsOf(t, env, fixtures.JcClickID, onClick, fixtures.ContactJcClickUmaID)
	enrollmentOf(t, env, onClick, fixtures.ContactJcClickUmaID, "Uma has her one Enrollment")
	assert.True(t, exited)
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonActiveEnrollment}, whileActive)
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonOnce, automationskippedentry.ReasonActiveEnrollment}, afterEnd)
}
