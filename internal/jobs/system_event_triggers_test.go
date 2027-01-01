package jobs_test

import (
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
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

// contactsOf are the Contacts of the Events, in their order.
func contactsOf(rows []*ent.Event) []int64 {
	return lo.Map(rows, func(row *ent.Event, _ int) int64 { return lo.FromPtr(row.ContactID) })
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
	acme := scoped.New(env.DB, fixtures.AcmeID)

	// test writes: applying the Tag is the trigger under test: its contact.tagged Event must enroll the Contact and the steps see which Tag it was
	_, err := testhelper.Module[*contacts.Module](env).ApplyTag(ctx, acme, fixtures.ContactLiamID, "onboarding-ready")
	require.NoError(t, err)
	onlyEnvelope(t, env, systemevent.ContactTagged)
	triggers := triggersOn(t, env, systemevent.ContactTagged)
	triggered := contactsOf(triggers)
	require.Equal(t, []int64{fixtures.ContactLiamID}, triggered)
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})

	run, err := env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(fixtures.AutomationOnContactTaggedID), automationrun.ContactID(fixtures.ContactLiamID)).
		Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, systemevent.ContactTagged, *run.EventAction)
	assert.EqualValues(t, map[string]any{"tag": "onboarding-ready"}, run.EventProperties)
}

// A Rule triggered by automation.completed fires when an Enrollment completes, and what its Action
// then records (the Tag it applies) fires no Rule: Rules never chain (ADR 0054). Fixture: the Rule
// triggered by automation.completed, which applies completed-an-automation.
func TestARuleTriggeredByACompletedEnrollmentFiresAndItsTagFiresNoRule(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	before := env.Unscoped.RuleFiring.Query().IDsX(ctx)
	queueStep(t, env, fixtures.AutomationRunJobsGreetingStepsAliceID)
	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(acceptingSender())))

	onlyEnvelope(t, env, systemevent.AutomationCompleted)
	evaluations := rulesOn(t, env, systemevent.AutomationCompleted)
	evaluated := contactsOf(evaluations)
	require.Equal(t, []int64{fixtures.ContactAliceID}, evaluated)
	m := testhelper.Module[*rules.Module](env)
	env.PerformEnqueuedJobs(t, jobs.EvaluateRulesArgs{})
	fired := env.Unscoped.RuleFiring.Query().Where(rulefiring.IDNotIn(before...)).AllX(ctx)
	firedRules := lo.Map(fired, func(f *ent.RuleFiring, _ int) int64 { return f.RuleID })
	require.Equal(t, []int64{fixtures.RuleEnrollmentCompletedID}, firedRules)
	runner := rules.NewRunner(m, ruleEnroller(env), ruleOptOuter(env))
	// test writes: running the Firing's actions is the operation under test: the Tag it applies must fire no Rule, Rules never chain
	require.NoError(t, runner.Run(ctx, acme, fired[0].ID))
	tagged := onlyEnvelope(t, env, systemevent.ContactTagged)
	taggedEvaluations := rulesOn(t, env, systemevent.ContactTagged)
	aliceTags := tagNames(t, env, fixtures.ContactAliceID)
	firing := env.Unscoped.RuleFiring.GetX(ctx, fired[0].ID)

	assert.EqualValues(t, fixtures.RuleEnrollmentCompletedID, firing.RuleID)
	assert.Contains(t, aliceTags, "completed-an-automation")
	assert.NotEmpty(t, tagged.CausedBy, "the Action's Tag carries its Rule")
	assert.Empty(t, taggedEvaluations, "the Action's own contact.tagged queues no evaluation")
}

// rulesOn are the Events with action whose evaluation against the Rules is queued, oldest first.
func rulesOn(t *testing.T, env *testhelper.TestEnv, action string) []*ent.Event {
	t.Helper()
	return lo.Filter(env.EvaluatedEvents(t, jobs.EvaluateRulesArgs{}.Kind()),
		func(row *ent.Event, _ int) bool { return row.Action == action })
}

// triggerRouter plays river for the Automations: deliver runs the trigger evaluations the Events
// published since its last call queued, and returns their actions.
type triggerRouter struct {
	env       *testhelper.TestEnv
	evaluated int
}

func (r *triggerRouter) deliver(t *testing.T) []string {
	t.Helper()
	triggers := r.env.EvaluatedEvents(t, jobs.EvaluateTriggerArgs{}.Kind())
	actions := actionsOf(triggers[r.evaluated:])
	r.env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	r.evaluated = len(triggers)
	return actions
}

// email.confirmed is email's consent alone: an Automation triggered on it (a welcome email
// after double opt-in) does not enroll a Contact whose phone's SMS consent is recorded, which is
// sms.confirmed, and does enroll it once its address confirms (ADR 0077). A trigger is an action
// with no property filter, so sharing the action would enroll every phone that consented. Fixture:
// the Automation the fixtures trigger on email.confirmed, and the Texter, whose phone and
// address have no Confirmation.
func TestAnAutomationTriggeredByEmailConfirmedIgnoresAnSMSConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	router := &triggerRouter{env: env}
	runs := func() []*ent.AutomationRun {
		t.Helper()
		return env.Unscoped.AutomationRun.Query().
			Where(automationrun.AutomationID(fixtures.AutomationOnEmailConfirmedID), automationrun.ContactID(fixtures.ContactTexterID)).
			AllX(ctx)
	}

	// test writes: the SMS Confirmation of the phone is the trigger under test: it records sms.confirmed and must not enroll the email.confirmed Automation
	_, err := env.ExternalScoped(t, apitokens.ScopeContactsWrite).ConfirmationsCreate(ctx, &externalapi.CreateConfirmationInput{
		Channel: externalapi.ConsentChannelSMS, Destination: fixtures.ContactTexterPhone,
		Wording: "Text me offers", Source: "checkout form", Brand: "Acme",
	}, externalapi.ConfirmationsCreateParams{})
	require.NoError(t, err)

	onSMS := router.deliver(t)
	afterSMS := runs()
	// test writes: the email Confirmation of the address is the trigger under test: it records email.confirmed and must now enroll the Contact
	target := linktarget.Confirmation{
		Destination: fixtures.ContactTexterEmail, WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactTexterID,
	}
	proof := env.ConfirmationProof(t, target)
	// test writes: the confirmed address must enroll through the email.confirmed trigger.
	err = testhelper.Module[*contacts.Module](env).ConfirmEmail(ctx, scoped.New(env.DB, fixtures.AcmeID), target, proof)
	require.NoError(t, err)
	onEmail := router.deliver(t)
	afterEmail := runs()

	assert.Equal(t, []string{systemevent.SmsConfirmed}, onSMS, "the SMS consent is an Event of the Contact")
	assert.Empty(t, afterSMS, "an SMS Confirmation starts no welcome email")
	assert.ElementsMatch(t, []string{systemevent.EmailConfirmed, systemevent.EmailVerified}, onEmail, "the person's press also verifies the address (ADR 0428)")
	emailActions := lo.Map(afterEmail, func(run *ent.AutomationRun, _ int) string { return *run.EventAction })
	require.Equal(t, []string{systemevent.EmailConfirmed}, emailActions, "the address's confirmation does")
	assert.Equal(t, systemevent.EmailConfirmed, *afterEmail[0].EventAction)
}
