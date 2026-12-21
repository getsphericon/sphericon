package jobs_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// publishIn publishes ev in a bus transaction of its own, in ctx.
func publishIn(ctx context.Context, t *testing.T, env *testhelper.TestEnv, ev events.DomainEvent) {
	t.Helper()
	require.NoError(t, env.Bus.WithinTx(ctx, func(_ *ent.Client, pub events.Publisher) error {
		return pub.Publish(ctx, ev)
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

	triggers := env.JobsOf(t, jobs.EvaluateTriggerArgs{}.Kind())
	require.Equal(t, []any{systemevent.EmailOpened}, jobActions(triggers))
	assert.EqualValues(t, fixtures.AcmeID, triggers[0][jobkind.WorkspaceArg])
	assert.EqualValues(t, fixtures.ContactAliceID, triggers[0]["contact_id"])
	evaluations := env.JobsOf(t, jobs.EvaluateRulesArgs{}.Kind())
	require.Equal(t, []any{systemevent.EmailOpened}, jobActions(evaluations))
	assert.EqualValues(t, fixtures.AcmeID, evaluations[0][jobkind.WorkspaceArg])
	assert.EqualValues(t, fixtures.ContactAliceID, evaluations[0]["contact_id"])
}

// When the Event occurred travels with the job: an Event older than an Enrollment ends nothing
// (#751).
func TestTheAutomationEvaluationSaysWhenTheEventOccurred(t *testing.T) {
	env := testhelper.Setup(t)
	occurred := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	publishEvent(t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Action: "payment_succeeded", OccurredAt: occurred,
	})

	triggers := env.JobsOf(t, jobs.EvaluateTriggerArgs{}.Kind())
	require.Equal(t, []any{"payment_succeeded"}, jobActions(triggers))
	assert.Equal(t, "2026-03-01T12:00:00Z", triggers[0]["occurred_at"])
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

		automationJobs := env.JobsOf(t, jobs.EvaluateTriggerArgs{}.Kind())
		ruleJobs := env.JobsOf(t, jobs.EvaluateRulesArgs{}.Kind())

		assert.Equal(t, []any{systemevent.EmailOpened}, jobActions(automationJobs))
		assert.Empty(t, ruleJobs)
	})
}

// The rule evaluation carries what a Firing is unique on (the Event's source id: the envelope id,
// as no DedupKey is set) and the properties the Event carries.
func TestTheRuleEvaluationCarriesTheSourceIDAndTheProperties(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, SubjectID: "alice", Action: "rule_click",
		Properties: map[string]any{"url": "https://example.com/a"},
	})
	published := env.QueuedEnvelopes(t)
	publishedActions := collectedActions(t, published)
	require.Equal(t, []string{"rule_click"}, publishedActions)

	evaluations := env.JobsOf(t, jobs.EvaluateRulesArgs{}.Kind())
	require.Equal(t, []any{"rule_click"}, jobActions(evaluations))
	assert.Equal(t, published[0].ID, evaluations[0]["source_id"])
	assert.Equal(t, map[string]any{"url": "https://example.com/a"}, evaluations[0]["properties"])
}

// An Event heavier than PropertiesBound is evaluated without its properties.
func TestTheRuleEvaluationOfAnOversizedEventHasNoProperties(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, SubjectID: "alice", Action: "rule_click",
		Properties: map[string]any{"pad": strings.Repeat("x", events.PropertiesBound)},
	})

	evaluations := env.JobsOf(t, jobs.EvaluateRulesArgs{}.Kind())
	require.Equal(t, []any{"rule_click"}, jobActions(evaluations))
	assert.NotContains(t, evaluations[0], "properties")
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

	evaluations := queuedArgs[jobs.EvaluateRulesArgs](t, env, jobs.EvaluateRulesArgs{}.Kind())
	evaluated := lo.Map(evaluations, func(args jobs.EvaluateRulesArgs, _ int) string { return args.Action })
	require.Equal(t, []string{"rule_revisit"}, evaluated)
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)
	for _, args := range []jobs.EvaluateRulesArgs{evaluations[0], evaluations[0]} {
		// test writes: evaluating the same Event twice is the operation under test: a retried job must fire the Rule once, the Firing being unique on the Event's source id
		_, err := m.Evaluate(ctx, env.DB.Scoped(fixtures.AcmeID), rules.Event{
			ContactID: args.ContactID, Action: args.Action, SourceID: args.SourceID, RecordedAt: args.RecordedAt, Properties: args.Properties,
		})
		require.NoError(t, err)
	}

	firings, err := env.Unscoped.RuleFiring.Query().
		Where(rulefiring.RuleID(fixtures.RuleSecondRevisitID), rulefiring.ContactID(fixtures.ContactLiamID)).All(ctx)
	require.NoError(t, err)
	fired := lo.Map(firings, func(f *ent.RuleFiring, _ int) string { return f.SourceID })
	assert.Equal(t, []string{evaluations[0].SourceID}, fired)
}

// triggersOn are the queued evaluations against the Automations of the Events with action, oldest
// first: every live Event of a Contact queues one when it is published.
// jobActions are the action argument of each queued job, in the order JobsOf reads them.
func jobActions(queued []map[string]any) []any {
	return lo.Map(queued, func(args map[string]any, _ int) any { return args["action"] })
}

func triggersOn(t *testing.T, env *testhelper.TestEnv, action string) []jobs.EvaluateTriggerArgs {
	t.Helper()
	return lo.Filter(queuedArgs[jobs.EvaluateTriggerArgs](t, env, jobs.EvaluateTriggerArgs{}.Kind()),
		func(args jobs.EvaluateTriggerArgs, _ int) bool { return args.Action == action })
}
