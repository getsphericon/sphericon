package jobs_test

import (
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
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// runFiring runs the Actions of the fixture Firing, as the Actions job does, and returns it as they
// left it.
func runFiring(t *testing.T, env *testhelper.TestEnv, firingID int64) *ent.RuleFiring {
	t.Helper()
	ctx := t.Context()
	// test writes: running the fixture Firing's Actions, as the Actions job does, is the engine step these tests exist to check: each asserts the Firing's outcome and the Tags, Webhooks or Enrollments the Actions leave
	require.NoError(t, rules.NewRunner(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), nil, time.Now), ruleEnroller(env), ruleOptOuter(env)).Run(ctx, env.DB.Scoped(fixtures.AcmeID), firingID))
	return env.Unscoped.RuleFiring.GetX(ctx, firingID)
}

// fireAndRun hands the Event to the Rule module, then runs the Actions of the one Firing it wrote,
// as the evaluation job and the Actions job do, with no queue between them.
func fireAndRun(t *testing.T, env *testhelper.TestEnv, contactID int64, action, sourceID string) *ent.RuleFiring {
	t.Helper()
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), nil, time.Now)
	// test writes: evaluating the Event, as the evaluation job does, is the engine step under test: the one Firing it writes is asserted and then run
	fired, err := m.Evaluate(ctx, s, rules.Event{ContactID: contactID, Action: action, SourceID: sourceID, RecordedAt: time.Now()})
	require.NoError(t, err)
	firing, err := env.Unscoped.RuleFiring.Query().Where(rulefiring.ContactID(contactID), rulefiring.SourceID(sourceID)).OnlyID(ctx)
	require.NoError(t, err, "the Event fired one Rule")
	require.Equal(t, []int64{firing}, fired)
	// test writes: running the one Firing's Actions, as the Actions job does, is the engine step under test: the outcome each test asserts is what the Event's Rule did
	require.NoError(t, rules.NewRunner(m, ruleEnroller(env), ruleOptOuter(env)).Run(ctx, s, fired[0]))
	return env.Unscoped.RuleFiring.GetX(ctx, fired[0])
}

// resultOutcomes is the outcome of each Result, in the order of the Actions.
func resultOutcomes(results []ruleaction.Result) []ruleaction.Outcome {
	return lo.Map(results, func(r ruleaction.Result, _ int) ruleaction.Outcome { return r.Status })
}

func TestRuleActionAppliesATag(t *testing.T) {
	env := testhelper.Setup(t)

	f := runFiring(t, env, fixtures.RuleFiringPendingID)

	tags := tagNames(t, env, fixtures.ContactBobID)
	assert.Equal(t, []string{"rule-clicked"}, tags)
	results := f.Results
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.ApplyTag, Status: ruleaction.Succeeded}}, results)
	assert.NotNil(t, f.CompletedAt)
}

func TestRuleActionsRunInOrder(t *testing.T) {
	env := testhelper.Setup(t)

	// RuleMultiTrigger applies rule-multi, then removes vip: Alice starts with vip and newsletter.
	f := runFiring(t, env, fixtures.RuleFiringMultiPendingID)

	tags := tagNames(t, env, fixtures.ContactAliceID)
	assert.Equal(t, []string{"newsletter", "rule-multi"}, tags)
	results := f.Results
	assert.Equal(t, []ruleaction.Result{
		{Type: ruleaction.ApplyTag, Status: ruleaction.Succeeded},
		{Type: ruleaction.RemoveTag, Status: ruleaction.Succeeded},
	}, results)
}

func TestOneFailedRuleActionDoesNotStopTheNext(t *testing.T) {
	env := testhelper.Setup(t)

	f := runFiring(t, env, fixtures.RuleFiringFailThenTagPendingID)

	tags := tagNames(t, env, fixtures.ContactBobID)
	assert.Equal(t, []string{"rule-after-failure"}, tags)
	results := f.Results
	require.Equal(t, []ruleaction.Outcome{ruleaction.Failed, ruleaction.Succeeded}, resultOutcomes(results))
	assert.NotEmpty(t, results[0].Detail)
	assert.NotNil(t, f.CompletedAt, "a failed Action still lets the Firing finish")
}

func TestRunningAFinishedFiringAgainChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)

	// RuleFiringDone is finished (its apply_tag succeeded) and Alice, its Contact, does not hold the Tag: a second
	// run that applied the Action again would show it.
	// test writes: running a finished Firing again is the operation under test: it must change nothing, the Tag not being applied twice
	err := rules.NewRunner(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), nil, time.Now), ruleEnroller(env), ruleOptOuter(env)).Run(ctx, s, fixtures.RuleFiringDoneID)

	require.NoError(t, err)
	tags := tagNames(t, env, fixtures.ContactAliceID)
	assert.Equal(t, []string{"newsletter", "vip"}, tags, "the Action did not run a second time")
	results := env.Unscoped.RuleFiring.GetX(ctx, fixtures.RuleFiringDoneID).Results
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.ApplyTag, Status: ruleaction.Succeeded}}, results)
}

func TestRunActionsOfAFiringThatIsGoneDoesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)

	// test writes: running the actions of a Firing that is gone is the operation under test: it must do nothing
	err := rules.NewRunner(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), nil, time.Now), ruleEnroller(env), ruleOptOuter(env)).Run(t.Context(), s, 999999)

	assert.NoError(t, err)
}
