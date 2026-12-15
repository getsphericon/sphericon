package rules_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// evaluate hands one Event to the module as the evaluation job does, with no queue: the Actions
// jobs it writes sit in the test's queue.
func evaluate(t *testing.T, env *testhelper.TestEnv, contactID int64, action, sourceID string) []int64 {
	t.Helper()
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), nil, time.Now)
	// test writes: Evaluate is the operation under test: every caller asserts which Rules fired
	fired, err := m.Evaluate(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.Event{
		ContactID:  contactID,
		Action:     action,
		SourceID:   sourceID,
		RecordedAt: time.Now(),
	})
	require.NoError(t, err)
	return ruleIDsOf(t, env, fired)
}

// ruleIDsOf is the Rule of each Firing, in the order of firingIDs.
func ruleIDsOf(t *testing.T, env *testhelper.TestEnv, firingIDs []int64) []int64 {
	t.Helper()
	ruleIDs := make([]int64, 0, len(firingIDs))
	for _, id := range firingIDs {
		f := env.Unscoped.RuleFiring.GetX(t.Context(), id)
		ruleIDs = append(ruleIDs, f.RuleID)
	}
	return ruleIDs
}

func TestEvaluateFiresTheActiveRuleOfTheTriggerEvent(t *testing.T) {
	env := testhelper.Setup(t)

	fired := evaluate(t, env, fixtures.ContactAliceID, "rule_click", "evt-1")

	// Globex's Rule has the same Trigger event and is not Acme's.
	assert.Equal(t, []int64{fixtures.RuleTagClickedID}, fired)
	firing := env.Unscoped.RuleFiring.Query().
		Where(rulefiring.RuleID(fixtures.RuleTagClickedID), rulefiring.SourceID("evt-1")).
		OnlyX(t.Context())
	assert.EqualValues(t, fixtures.ContactAliceID, firing.ContactID)
	assert.Equal(t, "rule_click", firing.Action)
	assert.Nil(t, firing.CompletedAt, "the Actions run on a job of their own")
}

// queuedFirings is the Firing each queued Actions job runs, in the order queued.
func queuedFirings(t *testing.T, env *testhelper.TestEnv) []any {
	t.Helper()
	return lo.Map(env.JobsOf(t, rules.ActionsKind), func(args map[string]any, _ int) any { return args["firing_id"] })
}

func TestEvaluateQueuesTheActionsJobOfEachFiring(t *testing.T) {
	env := testhelper.Setup(t)

	fired := evaluate(t, env, fixtures.ContactAliceID, "rule_click", "evt-queue")

	require.Equal(t, []int64{fixtures.RuleTagClickedID}, fired)
	firing, err := env.Unscoped.RuleFiring.Query().
		Where(rulefiring.RuleID(fixtures.RuleTagClickedID), rulefiring.SourceID("evt-queue")).
		Only(t.Context())
	require.NoError(t, err)
	queued := queuedFirings(t, env)
	assert.Equal(t, []any{float64(firing.ID)}, queued)
}

func TestEvaluateFiresAnyOneOfSeveralTriggerEvents(t *testing.T) {
	env := testhelper.Setup(t)

	first := evaluate(t, env, fixtures.ContactAliceID, "rule_multi_a", "evt-a")
	second := evaluate(t, env, fixtures.ContactAliceID, "rule_multi_b", "evt-b")

	assert.Equal(t, []int64{fixtures.RuleMultiTriggerID}, first)
	assert.Equal(t, []int64{fixtures.RuleMultiTriggerID}, second)
}

func TestEvaluateFiresAnEventDeliveredTwiceOnce(t *testing.T) {
	env := testhelper.Setup(t)

	first := evaluate(t, env, fixtures.ContactAliceID, "rule_click", "evt-twice")
	again := evaluate(t, env, fixtures.ContactAliceID, "rule_click", "evt-twice")

	assert.Equal(t, []int64{fixtures.RuleTagClickedID}, first)
	assert.Empty(t, again)
	firing, err := env.Unscoped.RuleFiring.Query().
		Where(rulefiring.RuleID(fixtures.RuleTagClickedID), rulefiring.SourceID("evt-twice")).
		Only(t.Context())
	require.NoError(t, err, "one Firing of the Event")
	queued := queuedFirings(t, env)
	assert.Equal(t, []any{float64(firing.ID)}, queued, "the second delivery queued nothing")
}

func TestEvaluateFiresEveryDistinctEvent(t *testing.T) {
	env := testhelper.Setup(t)

	first := evaluate(t, env, fixtures.ContactAliceID, "rule_click", "evt-one")
	second := evaluate(t, env, fixtures.ContactAliceID, "rule_click", "evt-two")

	assert.Equal(t, []int64{fixtures.RuleTagClickedID}, first)
	assert.Equal(t, []int64{fixtures.RuleTagClickedID}, second)
}

func TestEvaluateLeavesNothingWhenTheConditionIsFalse(t *testing.T) {
	env := testhelper.Setup(t)

	// RuleVipOnly needs the vip Tag: Alice has it, Bob does not.
	forAlice := evaluate(t, env, fixtures.ContactAliceID, "rule_vip", "evt-vip-alice")
	forBob := evaluate(t, env, fixtures.ContactBobID, "rule_vip", "evt-vip-bob")

	assert.Equal(t, []int64{fixtures.RuleVipOnlyID}, forAlice)
	assert.Empty(t, forBob)
	bobs := env.Unscoped.RuleFiring.Query().Where(rulefiring.ContactID(fixtures.ContactBobID), rulefiring.SourceID("evt-vip-bob")).AllX(t.Context())
	assert.Empty(t, bobs)
}

func TestEvaluateIgnoresAnInactiveRuleAndAnEventNoRuleTriggersOn(t *testing.T) {
	env := testhelper.Setup(t)

	draft := evaluate(t, env, fixtures.ContactAliceID, "rule_draft", "evt-draft")
	unknown := evaluate(t, env, fixtures.ContactAliceID, "nobody_listens", "evt-unknown")

	assert.Empty(t, draft)
	assert.Empty(t, unknown)
}

func TestEvaluateNeverReplaysAnEventRecordedBeforeActivation(t *testing.T) {
	env := testhelper.Setup(t)

	// RuleActivatedLater was published an hour from now: an Event recorded now predates it.
	before := evaluate(t, env, fixtures.ContactAliceID, "rule_later", "evt-before")

	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), nil, time.Now)
	after, err := m.Evaluate(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.Event{
		ContactID: fixtures.ContactAliceID, Action: "rule_later", SourceID: "evt-after", RecordedAt: time.Now().Add(2 * time.Hour),
	})
	require.NoError(t, err)

	afterRules := ruleIDsOf(t, env, after)

	assert.Empty(t, before)
	assert.Equal(t, []int64{fixtures.RuleActivatedLaterID}, afterRules)
}

func TestEvaluateFiresNothingForAnotherWorkspacesContact(t *testing.T) {
	env := testhelper.Setup(t)
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), nil, time.Now)

	// The Contact belongs to Globex; the scope is Acme's.
	fired, err := m.Evaluate(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.Event{
		ContactID: fixtures.ContactGlobexID, Action: "rule_click", SourceID: "evt-foreign", RecordedAt: time.Now(),
	})

	require.NoError(t, err)
	assert.Empty(t, fired)
}

// "rule_url whose url contains pricing" (RuleUrlPricing): any property key is a leaf of the
// Condition, so it fires only for an Event whose url carries the word, not for another url, another
// key, a url that is not text or an Event with no properties.
func TestEvaluateTestsTheEventsProperties(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), nil, time.Now)

	fire := func(sourceID string, props map[string]any) int {
		fired, err := m.Evaluate(ctx, s, rules.Event{
			ContactID: fixtures.ContactAliceID, Action: "rule_url", SourceID: sourceID,
			RecordedAt: time.Now().Add(time.Minute), Properties: props,
		})
		require.NoError(t, err)
		return len(fired)
	}

	assert.Equal(t, 0, fire("p-miss", map[string]any{"url": "https://x.test/docs"}))
	assert.Equal(t, 0, fire("p-missing", map[string]any{"other": "pricing"}))
	assert.Equal(t, 0, fire("p-type", map[string]any{"url": 7}))
	assert.Equal(t, 0, fire("p-none", nil))
	assert.Equal(t, 1, fire("p-hit", map[string]any{"url": "https://x.test/pricing"}))
}

// "nps_submitted with score >= 9" (RulePromoters): a number test of the Event's property fires for
// a score of 9 or more, whichever way the number was decoded, and not for a lower one or a number
// as text.
func TestEvaluateComparesANumberProperty(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), nil, time.Now)
	fire := func(sourceID string, score any) int {
		fired, err := m.Evaluate(ctx, s, rules.Event{
			ContactID: fixtures.ContactAliceID, Action: "nps_submitted", SourceID: sourceID,
			RecordedAt: time.Now(), Properties: map[string]any{"score": score},
		})
		require.NoError(t, err)
		return len(fired)
	}

	collected := fire("nps-collected", json.Number("10"))
	stored := fire("nps-stored", 9.0)
	detractor := fire("nps-low", 6.0)
	text := fire("nps-text", "10")

	assert.Equal(t, 1, collected)
	assert.Equal(t, 1, stored)
	assert.Equal(t, 0, detractor)
	assert.Equal(t, 0, text)
}

// record publishes a Contact's Event recorded now, which stores it and queues its rules job.
func record(t *testing.T, env *testhelper.TestEnv, id string, contactID int64, action string) {
	t.Helper()
	ev := &events.CollectedEvent{WorkspaceID: fixtures.AcmeID, ContactID: contactID, SubjectID: id, Action: action}
	require.NoError(t, env.Bus.WithinTx(t.Context(), func(_ *ent.Client, pub events.Publisher) error {
		return pub.Publish(t.Context(), ev)
	}))
}

// evaluateQueued hands every queued rule evaluation to the module, as the evaluation job does.
func evaluateQueued(t *testing.T, env *testhelper.TestEnv, m *rules.Module) {
	t.Helper()
	for _, raw := range env.JobsOf(t, jobkind.RuleEvaluate.Kind) {
		encoded, err := json.Marshal(raw)
		require.NoError(t, err)
		var args jobs.EvaluateRulesArgs
		require.NoError(t, json.Unmarshal(encoded, &args))
		// test writes: Evaluate is the operation under test: the caller asserts the Rules the queued Events fired
		_, err = m.Evaluate(t.Context(), env.DB.Scoped(args.WorkspaceID), rules.Event{
			ContactID: args.ContactID, Action: args.Action, SourceID: args.SourceID, RecordedAt: args.RecordedAt, Properties: args.Properties,
		})
		require.NoError(t, err)
	}
}

// A Rule's Condition counts the Contact's Events, the one that fired it included: the Event is
// stored when it is published, before its rules job runs (#751). RuleSecondRevisit fires on a
// second rule_revisit within a week. Liam did one yesterday, Alice none.
func TestEvaluateCountsTheEventThatFiredTheRule(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	firedFor := func(contactID int64) bool {
		ok, err := env.Unscoped.RuleFiring.Query().
			Where(rulefiring.RuleID(fixtures.RuleSecondRevisitID), rulefiring.ContactID(contactID)).
			Exist(ctx)
		require.NoError(t, err)
		return ok
	}

	record(t, env, "revisit-liam", fixtures.ContactLiamID, "rule_revisit")
	record(t, env, "revisit-alice", fixtures.ContactAliceID, "rule_revisit")
	evaluateQueued(t, env, rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), nil, time.Now))
	liam := firedFor(fixtures.ContactLiamID)
	alice := firedFor(fixtures.ContactAliceID)

	assert.True(t, liam, "his second revisit")
	assert.False(t, alice, "her first revisit")
}

// An Event whose properties exceed the bound a Rule is shown has none for evaluation and for the
// Firing alike: the Condition does not see the url the Actions could never have templated.
func TestEvaluateSeesAnOversizedEventsPropertiesAsAbsent(t *testing.T) {
	env := testhelper.Setup(t)
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), nil, time.Now)

	fired, err := m.Evaluate(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.Event{
		ContactID: fixtures.ContactAliceID, Action: "rule_url", SourceID: "evt-oversized",
		RecordedAt: time.Now(),
		Properties: map[string]any{"url": "https://x.test/pricing", "pad": strings.Repeat("x", events.PropertiesBound)},
	})

	require.NoError(t, err)
	assert.Empty(t, fired)
}
