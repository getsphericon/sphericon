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
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// publishIn publishes ev in a bus transaction of its own, in ctx.
func publishIn(ctx context.Context, t *testing.T, env *testhelper.TestEnv, ev events.DomainEvent) {
	t.Helper()
	require.NoError(t, env.Bus.WithinTx(ctx, func(tx *ent.Client) error {
		return env.Bus.PublishIn(ctx, tx, ev)
	}))
}

// aliceOpened is a person's open of an email by Alice.
func aliceOpened() *sendingevents.EmailEngagement {
	return &sendingevents.EmailEngagement{
		Action: systemevent.EmailOpened, WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: fixtures.ContactAliceEmail,
	}
}

// A live Event of a Contact queues its evaluation against the Automations, on its semantic action,
// and against the Rules.
func TestALiveEventOfAContactQueuesItsAutomationAndRuleEvaluations(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, aliceOpened())

	triggers := env.EvaluatedEvents(t, jobs.EvaluateTriggerArgs{}.Kind())
	triggered := actionsOf(triggers)
	require.Equal(t, []string{systemevent.EmailOpened}, triggered)
	triggerContact := lo.FromPtr(triggers[0].ContactID)
	assert.EqualValues(t, fixtures.ContactAliceID, triggerContact)
	evaluations := env.EvaluatedEvents(t, jobs.EvaluateRulesArgs{}.Kind())
	evaluated := actionsOf(evaluations)
	require.Equal(t, []string{systemevent.EmailOpened}, evaluated)
	ruleContact := lo.FromPtr(evaluations[0].ContactID)
	assert.EqualValues(t, fixtures.ContactAliceID, ruleContact)
}

// The queued evaluations name the Event's row and, for the Rules, when it was recorded: nothing of
// the Contact is copied into the queue.
func TestTheQueuedEvaluationsNameTheEventAndHoldNothingOfTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, SubjectID: "alice", Action: "queued_args_click",
		Properties: map[string]any{"url": "https://example.com/a"},
	})
	published := env.QueuedEnvelopes(t)
	stored := env.StoredEvents(t, "queued_args_click")
	sources := lo.Map(stored, func(row *ent.Event, _ int) string { return lo.FromPtr(row.SourceID) })
	ids := lo.Map(published, func(e events.Envelope, _ int) string { return e.ID })
	require.Equal(t, ids, sources, "the one publication stored one Event")

	triggers := env.JobsOf(t, jobs.EvaluateTriggerArgs{}.Kind())
	evaluations := env.JobsOf(t, jobs.EvaluateRulesArgs{}.Kind())

	row := float64(stored[0].ID)
	workspace := float64(fixtures.AcmeID)
	recordedAt := published[0].RecordedAt.Format(time.RFC3339Nano)
	assert.Equal(t, []map[string]any{{jobkind.WorkspaceArg: workspace, "event_row_id": row}}, triggers)
	assert.Equal(t, []map[string]any{{
		jobkind.WorkspaceArg: workspace, "event_row_id": row,
		"recorded_at": recordedAt,
	}}, evaluations)
}

// An Event erased before its evaluations run fires no Rule and enrolls no one.
func TestAnEventErasedBeforeItsEvaluationsTouchesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	publishEvent(t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactLiamID, SubjectID: "liam", Action: "rule_revisit",
	})
	publishEvent(t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactLiamID, SubjectID: "liam",
		Action: triggerOf(t, env, fixtures.AutomationJobsGreetingID), OccurredAt: time.Now(),
	})
	erasure := testhelper.Module[*contacterasure.UseCase](env)
	// test writes: the erasure between the publication and the jobs is the operation under test
	require.NoError(t, erasure.Erase(ctx, env.DB.Scoped(fixtures.AcmeID),
		contacterasure.Identifier{ContactID: fixtures.ContactLiamID}, contacterasure.Requester{Kind: contactevents.RequestedByAPIToken}))
	firings := env.Unscoped.RuleFiring.Query().IDsX(ctx)
	runs := env.Unscoped.AutomationRun.Query().IDsX(ctx)

	env.PerformEnqueuedJobs(t, jobs.EvaluateRulesArgs{}, jobs.EvaluateTriggerArgs{})

	after := env.Unscoped.RuleFiring.Query().IDsX(ctx)
	assert.ElementsMatch(t, firings, after)
	enrolled := env.Unscoped.AutomationRun.Query().IDsX(ctx)
	assert.ElementsMatch(t, runs, enrolled)
}

// A withdrawal of tracking removes the Event of a click and leaves its Contact (ADR 0120): the
// evaluations queued for it fire no Rule and enroll no one. Unheld holds a live Rule and Automation
// that start on a click.
func TestAnEventWithdrawnBeforeItsEvaluationsFiresNoRuleAndEnrollsNoOne(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	number := fixtures.OutboundMessageUnheldMonaTextDestination
	publishEvent(t, env, &sendingevents.MessageClick{
		Channel: channels.SMS, WorkspaceID: fixtures.UnheldID, ContactID: fixtures.ContactUnheldMonaID, Destination: number,
		OutboundMessageID: fixtures.OutboundMessageUnheldMonaTextID, URL: "https://example.com/offer",
	})
	queued := triggersOn(t, env, systemevent.MessageClicked)
	require.NotEmpty(t, queued)
	refuseTrackingOn(t, env, fixtures.UnheldID, channels.SMS, number)
	withdrawn := queued[0].ID
	kept, err := env.Unscoped.Event.Query().Where(event.ID(withdrawn)).Exist(ctx)
	require.NoError(t, err)
	require.False(t, kept, "the click's Event is gone")
	firingsOf := env.Unscoped.RuleFiring.Query().Where(rulefiring.WorkspaceID(fixtures.UnheldID))
	firings := firingsOf.Clone().IDsX(ctx)
	runsOf := env.Unscoped.AutomationRun.Query().Where(automationrun.WorkspaceID(fixtures.UnheldID)).Order(automationrun.ByID())
	runs := enrollmentStates(runsOf.Clone().AllX(ctx))

	env.PerformEnqueuedJobs(t, jobs.EvaluateRulesArgs{}, jobs.EvaluateTriggerArgs{})

	after := firingsOf.Clone().IDsX(ctx)
	assert.ElementsMatch(t, firings, after)
	enrolled := enrollmentStates(runsOf.Clone().AllX(ctx))
	assert.Equal(t, runs, enrolled)
}

// The click a Wait for event awaits, withdrawn before its evaluation runs, neither wakes nor ends
// the Enrollment that waits for it.
func TestAnEventWithdrawnBeforeItsEvaluationLeavesTheWaitingEnrollment(t *testing.T) {
	env, clock := waitUntilEnv(t, time.Now())
	clock.Set(env.FixturesNow())
	ctx := t.Context()
	stepper := stepperAt(env, newMod(env, resolvingTo(newMailbox().sender)), clock.Now)
	welcome := definitionOf(t, env, fixtures.AutomationJbAwaitClickThanksID).Steps[0]
	alice := standingOn(t, env, fixtures.AutomationJbAwaitClickThanksID, fixtures.ContactJcTrackAliceID)
	// test writes: the welcome sent and the wait begun through the production steps are what the click would wake
	sent := env.RunNextStep(t, stepper)
	require.True(t, sent, "Alice's welcome is sent")
	waiting := env.RunNextStep(t, stepper)
	require.True(t, waiting, "Alice's Enrollment waits for the click")
	message := sentMessageOf(t, env, alice, welcome.ID)
	recordClick(t, env, message)
	refuseTracking(t, env, fixtures.JcTrackID, fixtures.ContactJcTrackAliceEmail)
	before := enrollmentStates([]*ent.AutomationRun{env.Unscoped.AutomationRun.GetX(ctx, alice)})
	stepJobs := env.JobRowsOf(t, automations.RunStepArgs{}.Kind())

	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})

	after := enrollmentStates([]*ent.AutomationRun{env.Unscoped.AutomationRun.GetX(ctx, alice)})
	assert.Equal(t, before, after)
	stepJobsAfter := env.JobRowsOf(t, automations.RunStepArgs{}.Kind())
	assert.Equal(t, stepJobs, stepJobsAfter)
}

// enrollmentState is where an Enrollment stands: what an Event that ends or wakes it changes.
type enrollmentState struct {
	ID       int64
	Progress runstate.ProgressState
	Exit     *runstate.ExitReason
	Step     *automationstep.ID
	ResumeAt *time.Time
}

func enrollmentStates(runs []*ent.AutomationRun) []enrollmentState {
	return lo.Map(runs, func(r *ent.AutomationRun, _ int) enrollmentState {
		return enrollmentState{ID: r.ID, Progress: r.ProgressState, Exit: r.ExitReason, Step: r.CurrentStepID, ResumeAt: r.ResumeAt}
	})
}

// A job that names the Event of another Workspace does nothing: the row is read in the Workspace of
// the args.
func TestAnEventIsNotEvaluatedInAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	publishEvent(t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactLiamID, SubjectID: "liam",
		Action: triggerOf(t, env, fixtures.AutomationJobsGreetingID), OccurredAt: time.Now(),
	})
	stored := env.StoredEvents(t, triggerOf(t, env, fixtures.AutomationJobsGreetingID))
	row := stored[len(stored)-1]
	runs := env.Unscoped.AutomationRun.Query().IDsX(ctx)
	firings := env.Unscoped.RuleFiring.Query().IDsX(ctx)

	env.DeleteJobs(t, jobs.EvaluateTriggerArgs{}, jobs.EvaluateRulesArgs{})

	// By hand: a Workspace that is not the row's is what the test is about.
	env.EnqueueJob(t, jobs.EvaluateTriggerArgs{WorkspaceID: fixtures.GlobexID, EventRowID: row.ID})
	env.EnqueueJob(t, jobs.EvaluateRulesArgs{WorkspaceID: fixtures.GlobexID, EventRowID: row.ID, RecordedAt: time.Now()})
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{}, jobs.EvaluateRulesArgs{})

	enrolled := env.Unscoped.AutomationRun.Query().IDsX(ctx)
	assert.ElementsMatch(t, runs, enrolled)
	after := env.Unscoped.RuleFiring.Query().IDsX(ctx)
	assert.ElementsMatch(t, firings, after)
}

// What is recorded but never reacted to queues no evaluation, against the Automations or the Rules: a
// scanner's open or click (ADR 0053), an Event with no Contact, loaded history and an
// administrative action. An event a Rule's Action published may still enroll, but fires no Rule:
// Rules never chain (ADR 0054).
func TestAnEventThatTriggersNothingQueuesNoAutomationOrRuleJob(t *testing.T) {
	machine := aliceOpened()
	machine.Machine = true
	machineClick := &sendingevents.MessageClick{
		Channel: channels.Email, WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
		Email: fixtures.ContactAliceEmail, Machine: true,
	}
	for name, ev := range map[string]events.DomainEvent{
		"machine open":  machine,
		"machine click": machineClick,
		"no Contact":    &events.CollectedEvent{WorkspaceID: fixtures.AcmeID, SubjectID: "visitor:x", Action: "page_view"},
		"audit entry":   &events.AuditEntry{WorkspaceID: fixtures.AcmeID, Actor: events.Actor{Kind: events.ActorUser}, Action: "membership.update", TargetType: membership.Label},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			publishEvent(t, env, ev)

			automationJobs := env.JobsOf(t, jobs.EvaluateTriggerArgs{}.Kind())
			ruleJobs := env.JobsOf(t, jobs.EvaluateRulesArgs{}.Kind())

			assert.Empty(t, automationJobs)
			assert.Empty(t, ruleJobs)
		})
	}

	t.Run("history", func(t *testing.T) {
		env := testhelper.Setup(t)
		history := &events.CollectedEvent{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, SubjectID: "alice", Action: "purchase"}

		publishIn(events.WithCause(t.Context(), events.Backfill()), t, env, history)

		automationJobs := env.JobsOf(t, jobs.EvaluateTriggerArgs{}.Kind())
		ruleJobs := env.JobsOf(t, jobs.EvaluateRulesArgs{}.Kind())

		assert.Empty(t, automationJobs)
		assert.Empty(t, ruleJobs)
	})

	t.Run("an Action's own event", func(t *testing.T) {
		env := testhelper.Setup(t)

		publishIn(events.CausedBy(t.Context(), "rule:1"), t, env, aliceOpened())

		automationJobs := env.EvaluatedEvents(t, jobs.EvaluateTriggerArgs{}.Kind())
		ruleJobs := env.JobsOf(t, jobs.EvaluateRulesArgs{}.Kind())

		evaluated := actionsOf(automationJobs)
		assert.Equal(t, []string{systemevent.EmailOpened}, evaluated)
		assert.Empty(t, ruleJobs)
	})
}

// An evaluation river retries evaluates the Event again, but a Firing is unique on the Event's
// source id, so the Rule fires once. Fixture: RuleSecondRevisit fires on a second rule_revisit
// within a week, and Liam did one yesterday.
func TestARetriedRuleJobFiresTheRuleOnce(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// test writes: Liam's second rule_revisit is stored by its publish and queues the evaluation job the test retries: the Rule counts the stored Events, this one included
	publishEvent(t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactLiamID, SubjectID: "liam", Action: "rule_revisit",
	})

	evaluations := env.EvaluatedEvents(t, jobs.EvaluateRulesArgs{}.Kind())
	queuedActions := actionsOf(evaluations)
	require.Equal(t, []string{"rule_revisit"}, queuedActions)

	env.PerformEnqueuedJobs(t, jobs.EvaluateRulesArgs{})
	env.RetryJobs(t, jobs.EvaluateRulesArgs{})
	env.PerformEnqueuedJobs(t, jobs.EvaluateRulesArgs{})

	firings, err := env.Unscoped.RuleFiring.Query().
		Where(rulefiring.RuleID(fixtures.RuleSecondRevisitID), rulefiring.ContactID(fixtures.ContactLiamID)).All(ctx)
	require.NoError(t, err)
	fired := lo.Map(firings, func(f *ent.RuleFiring, _ int) string { return f.SourceID })
	source := lo.FromPtr(evaluations[0].SourceID)
	assert.Equal(t, []string{source}, fired)
}

// actionsOf are the actions of the Events, in their order.
func actionsOf(rows []*ent.Event) []string {
	return lo.Map(rows, func(row *ent.Event, _ int) string { return row.Action })
}

// triggersOn are the Events with action whose evaluation against the Automations is queued, oldest
// first: every live Event of a Contact queues one when it is published.
func triggersOn(t *testing.T, env *testhelper.TestEnv, action string) []*ent.Event {
	t.Helper()
	return lo.Filter(env.EvaluatedEvents(t, jobs.EvaluateTriggerArgs{}.Kind()),
		func(row *ent.Event, _ int) bool { return row.Action == action })
}
