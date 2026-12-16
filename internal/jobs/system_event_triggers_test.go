package jobs_test

import (
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// queuedArgs are the args of the jobs of kind left on the queue, decoded as T.
func queuedArgs[T any](t *testing.T, env *testhelper.TestEnv, kind string) []T {
	t.Helper()
	queued := env.JobsOf(t, kind)
	out := make([]T, 0, len(queued))
	for _, raw := range queued {
		encoded, err := json.Marshal(raw)
		require.NoError(t, err)
		var args T
		require.NoError(t, json.Unmarshal(encoded, &args))
		out = append(out, args)
	}
	return out
}

// triggerContacts are the Contacts the trigger evaluations are of, in their queued order.
func triggerContacts(triggers []jobs.EvaluateTriggerArgs) []int64 {
	return lo.Map(triggers, func(args jobs.EvaluateTriggerArgs, _ int) int64 { return args.ContactID })
}

// onlyEnvelope is the one envelope of the name the test published.
func onlyEnvelope(t *testing.T, env *testhelper.TestEnv, name string) events.Envelope {
	t.Helper()
	envelopes := env.QueuedEnvelopes(t, name)
	require.NotEmptyf(t, envelopes, "a %s is queued", name)
	ids := lo.Map(envelopes, func(envelope events.Envelope, _ int) string { return envelope.ID })
	require.Equalf(t, []string{envelopes[0].ID}, ids, "only one %s is queued", name)
	return envelopes[0]
}

// An Automation whose Trigger is contact.tagged enrolls a Contact a Tag is applied to (#897), and
// its steps see which Tag it was. Fixture: the Automation the fixtures trigger on contact.tagged.
func TestAnAutomationTriggeredByATagEnrollsTheTaggedContact(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)

	// test writes: applying the Tag is the trigger under test: its contact.tagged Event must enroll the Contact and the steps see which Tag it was
	_, err := testhelper.Module[*contacts.Module](env).ApplyTag(ctx, acme, fixtures.ContactLiamID, "onboarding-ready")
	require.NoError(t, err)
	onlyEnvelope(t, env, systemevent.ContactTagged)
	triggers := triggersOn(t, env, systemevent.ContactTagged)
	triggered := triggerContacts(triggers)
	require.Equal(t, []int64{fixtures.ContactLiamID}, triggered)
	require.NoError(t, jobs.NewEvaluateTriggerWorker(env.Unscoped, testhelper.Module[*automations.StepExecution](env)).Work(ctx, job(triggers[0])))

	run, err := env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(fixtures.AutomationOnContactTaggedID), automationrun.ContactID(fixtures.ContactLiamID)).
		Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, systemevent.ContactTagged, *run.EventAction)
	assert.Equal(t, map[string]any{"tag": "onboarding-ready"}, run.EventProperties)
}

// A Rule triggered by automation.completed fires when an Enrollment completes, and what its Action
// then records (the Tag it applies) fires no Rule: Rules never chain (ADR 0054). Fixture: the Rule
// triggered by automation.completed, which applies completed-an-automation.
func TestARuleTriggeredByACompletedEnrollmentFiresAndItsTagFiresNoRule(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	queueStep(t, env, fixtures.AutomationRunJobsGreetingStepsAliceID)
	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(&fakeSender{})))

	onlyEnvelope(t, env, systemevent.AutomationCompleted)
	evaluations := lo.Filter(queuedArgs[jobs.EvaluateRulesArgs](t, env, jobkind.RuleEvaluate.Kind),
		func(args jobs.EvaluateRulesArgs, _ int) bool { return args.Action == systemevent.AutomationCompleted })
	evaluated := lo.Map(evaluations, func(args jobs.EvaluateRulesArgs, _ int) int64 { return args.ContactID })
	require.Equal(t, []int64{fixtures.ContactAliceID}, evaluated)
	m := testhelper.Module[*rules.Module](env)
	// test writes: evaluating the automation.completed Event is the operation under test: the Rule must fire
	fired, err := m.Evaluate(ctx, acme, rules.Event{
		ContactID: evaluations[0].ContactID, Action: evaluations[0].Action, SourceID: evaluations[0].SourceID,
		RecordedAt: evaluations[0].RecordedAt, Properties: evaluations[0].Properties,
	})
	require.NoError(t, err)
	firedRules := lo.Map(fired, func(id int64, _ int) int64 { return env.Unscoped.RuleFiring.GetX(ctx, id).RuleID })
	require.Equal(t, []int64{fixtures.RuleEnrollmentCompletedID}, firedRules)
	// test writes: running the Firing's actions is the operation under test: the Tag it applies must fire no Rule, Rules never chain
	require.NoError(t, rules.NewRunner(m, ruleEnroller(env), ruleOptOuter(env)).Run(ctx, acme, fired[0]))
	tagged := onlyEnvelope(t, env, systemevent.ContactTagged)
	taggedEvaluations := lo.Filter(queuedArgs[jobs.EvaluateRulesArgs](t, env, jobkind.RuleEvaluate.Kind),
		func(args jobs.EvaluateRulesArgs, _ int) bool { return args.Action == systemevent.ContactTagged })
	aliceTags := tagNames(t, env, fixtures.ContactAliceID)
	firing := env.Unscoped.RuleFiring.GetX(ctx, fired[0])

	assert.EqualValues(t, fixtures.RuleEnrollmentCompletedID, firing.RuleID)
	assert.Contains(t, aliceTags, "completed-an-automation")
	assert.NotEmpty(t, tagged.CausedBy, "the Action's Tag carries its Rule")
	assert.Empty(t, taggedEvaluations, "the Action's own contact.tagged queues no evaluation")
}

// triggerRouter plays river for the Automations: deliver runs the trigger evaluations the Events
// published since its last call queued, and returns their actions.
type triggerRouter struct {
	env       *testhelper.TestEnv
	evaluated int
}

func (r *triggerRouter) deliver(t *testing.T) []string {
	t.Helper()
	triggers := queuedArgs[jobs.EvaluateTriggerArgs](t, r.env, jobs.EvaluateTriggerArgs{}.Kind())
	actions := make([]string, 0, len(triggers)-r.evaluated)
	for _, args := range triggers[r.evaluated:] {
		require.NoError(t, jobs.NewEvaluateTriggerWorker(r.env.Unscoped, testhelper.Module[*automations.StepExecution](r.env)).Work(t.Context(), job(args)))
		actions = append(actions, args.Action)
	}
	r.evaluated = len(triggers)
	return actions
}

// marketing.confirmed is email's consent alone: an Automation triggered on it (a welcome email
// after double opt-in) does not enroll a Contact whose phone's SMS consent is recorded, which is
// sms.confirmed, and does enroll it once its address confirms (ADR 0077). A trigger is an action
// with no property filter, so sharing the action would enroll every phone that consented. Fixture:
// the Automation the fixtures trigger on marketing.confirmed, and the Texter, whose phone and
// address have no Confirmation.
func TestAnAutomationTriggeredByMarketingConfirmedIgnoresAnSMSConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	router := &triggerRouter{env: env}
	runs := func() []*ent.AutomationRun {
		t.Helper()
		return env.Unscoped.AutomationRun.Query().
			Where(automationrun.AutomationID(fixtures.AutomationOnMarketingConfirmedID), automationrun.ContactID(fixtures.ContactTexterID)).
			AllX(ctx)
	}

	// test writes: the SMS Confirmation of the phone is the trigger under test: it records sms.confirmed and must not enroll the marketing.confirmed Automation
	_, err := env.ExternalScoped(t, apitokens.ScopeContactsWrite).ConfirmationsCreate(ctx, &externalapi.CreateConfirmationInput{
		Channel: externalapi.ConsentChannelSMS, Destination: fixtures.ContactTexterPhone,
		Wording: "Text me offers", Source: "checkout form", Brand: "Acme",
	}, externalapi.ConfirmationsCreateParams{})
	require.NoError(t, err)

	onSMS := router.deliver(t)
	afterSMS := runs()
	// test writes: the email Confirmation of the address is the trigger under test: it records marketing.confirmed and must now enroll the Contact
	target := linktarget.Confirmation{
		Destination: fixtures.ContactTexterEmail, WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactTexterID,
	}
	proof := env.ConfirmationProof(t, target)
	// test writes: the confirmed address must enroll through the marketing.confirmed trigger.
	err = testhelper.Module[*confirmations.Module](env).RecordConfirmation(ctx, env.DB.Scoped(fixtures.AcmeID), target, proof)
	require.NoError(t, err)
	onEmail := router.deliver(t)
	afterEmail := runs()

	assert.Equal(t, []string{systemevent.SmsConfirmed}, onSMS, "the SMS consent is an Event of the Contact")
	assert.Empty(t, afterSMS, "an SMS Confirmation starts no welcome email")
	assert.Equal(t, []string{systemevent.MarketingConfirmed}, onEmail)
	emailActions := lo.Map(afterEmail, func(run *ent.AutomationRun, _ int) string { return *run.EventAction })
	require.Equal(t, []string{systemevent.MarketingConfirmed}, emailActions, "the address's confirmation does")
	assert.Equal(t, systemevent.MarketingConfirmed, *afterEmail[0].EventAction)
}
