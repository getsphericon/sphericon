package rules_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules/rulesuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// appliedTags is the Tags a version's Actions apply, in order.
func appliedTags(t *testing.T, v *ent.RuleVersion) []string {
	t.Helper()
	return lo.Map(v.Actions, func(a ruleaction.Action, _ int) string { return a.Tag })
}

// The lifecycle the Rule shares with the Automation (edit, Publish, Revert, Archive) is tested once,
// for both, in internal/domain/orchestration/versioneddefinition. These are what only a Rule has: Trigger events, the
// Condition, the Actions and the Firings.

func TestCreateStoresTheDefinitionAsTheDraftOfAnInactiveRule(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the Create under test: it stores the definition as the draft of an inactive Rule
	r, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now).Create(t.Context(), acme(env), rules.CreateInput{
		Name: "new", TriggerEvents: testhelper.RuleMatchers("signed_up"), Actions: tagAction("fresh"),
	})

	require.NoError(t, err)
	live, draft := versioneddefinition.LiveAndDraft(r)
	assert.Nil(t, live, "a Rule never published has no live version")
	require.NotNil(t, draft)
	assert.Equal(t, 1, draft.Version)
	assert.Equal(t, []string{"signed_up"}, triggerActions(draft))
	tags := appliedTags(t, draft)
	assert.Equal(t, []string{"fresh"}, tags)
	assert.Equal(t, definitionstate.ActivityStateInactive, r.ActivityState)
}

// #748: an edit of an active Rule writes a draft above its live version, and the Rule keeps firing
// on the live one.
func TestUpdatingAnActiveRuleWritesADraftAndLeavesTheLiveVersion(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)
	triggers := []string{"rule_vip", "rule_vip_again"}
	cond := `{"kind":"group","combinator":"and","entries":[]}`
	actions := tagAction("rule-vip-edited")

	r, err := m.Update(ctx, acme(env), fixtures.RuleVipOnlyID, rules.UpdateInput{Revision: new(testhelper.RuleRevisionIn(ctx, t, acme(env), fixtures.RuleVipOnlyID)), TriggerEvents: new(testhelper.RuleMatchers(triggers...)), Condition: new(testhelper.RuleCondition(t, cond)), Actions: &actions})

	require.NoError(t, err)
	live, draft := versioneddefinition.LiveAndDraft(r)
	require.NotNil(t, draft)
	assert.Equal(t, 2, draft.Version, "the draft is the version above the newest")
	assert.Equal(t, triggers, triggerActions(draft))
	assert.Equal(t, conditiontree.Rule{Group: conditiontree.Empty()}, draft.Condition, "an empty group matches every Contact")
	draftTags := appliedTags(t, draft)
	assert.Equal(t, []string{"rule-vip-edited"}, draftTags)
	assert.EqualValues(t, fixtures.RuleVipOnlyID, live.ID, "the live version is untouched")
	liveTags := appliedTags(t, live)
	assert.Equal(t, []string{"rule-vip-seen"}, liveTags)
	assert.Equal(t, definitionstate.ActivityStateActive, r.ActivityState)

	// Alice has the vip Tag and Bob has not: the live Condition still decides, and the draft's
	// Trigger event fires nothing.
	fired, err := m.Evaluate(ctx, acme(env), rules.Event{ContactID: fixtures.ContactAliceID, Action: "rule_vip", SourceID: "evt-748", RecordedAt: time.Now()})
	require.NoError(t, err)
	firing, err := env.Unscoped.RuleFiring.Query().Where(rulefiring.SourceID("evt-748")).Only(ctx)
	require.NoError(t, err)
	require.Equal(t, []int64{firing.ID}, fired)
	assert.EqualValues(t, fixtures.RuleVipOnlyID, firing.VersionID, "the Firing stands on the live version")
	runs, err := m.FiringActions(ctx, acme(env), firing)
	require.NoError(t, err)
	assert.Equal(t, "rule-vip-seen", runs[0].Tag)
	bob, err := m.Evaluate(ctx, acme(env), rules.Event{ContactID: fixtures.ContactBobID, Action: "rule_vip", SourceID: "evt-748-bob", RecordedAt: time.Now()})
	require.NoError(t, err)
	assert.Empty(t, bob, "the draft's empty Condition is not live")
	again, err := m.Evaluate(ctx, acme(env), rules.Event{ContactID: fixtures.ContactAliceID, Action: "rule_vip_again", SourceID: "evt-748-again", RecordedAt: time.Now()})
	require.NoError(t, err)
	assert.Empty(t, again, "the draft's Trigger event is not live")
}

// A rewritten draft keeps the Trigger events (its child rows) of the fields an edit leaves out.
func TestARewrittenDraftKeepsTheFieldsAnEditLeavesOut(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)
	actions := tagAction("rule-clicked-v3")

	r, err := m.Update(ctx, acme(env), fixtures.RuleTagClickedID, rules.UpdateInput{Revision: new(testhelper.RuleRevisionIn(ctx, t, acme(env), fixtures.RuleTagClickedID)), Actions: &actions})

	require.NoError(t, err)
	_, draft := versioneddefinition.LiveAndDraft(r)
	assert.EqualValues(t, fixtures.RuleTagClickedDraftVersionID, draft.ID)
	tags := appliedTags(t, draft)
	assert.Equal(t, []string{"rule-clicked-v3"}, tags)
	assert.Equal(t, []string{"rule_click"}, triggerActions(draft), "a field left out keeps the draft's")
}

// The editor always sends every field; saving it unchanged, or renaming the Rule, makes no draft.
func TestAnUnchangedDefinitionMakesNoDraft(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)
	name := "Renamed"
	triggers := []string{"rule_vip"}
	cond := `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"vip","operator":"has"}]}`
	actions := tagAction("rule-vip-seen")

	r, err := m.Update(ctx, acme(env), fixtures.RuleVipOnlyID, rules.UpdateInput{Revision: new(testhelper.RuleRevisionIn(ctx, t, acme(env), fixtures.RuleVipOnlyID)), Name: &name, TriggerEvents: new(testhelper.RuleMatchers(triggers...)), Condition: new(testhelper.RuleCondition(t, cond)), Actions: &actions})

	require.NoError(t, err)
	_, draft := versioneddefinition.LiveAndDraft(r)
	assert.Nil(t, draft)
	assert.Equal(t, "Renamed", r.Name)
}

// A version with no tests holds the empty group (ADR 0169): saving it again makes no draft.
func TestSavingTheEmptyConditionAgainMakesNoDraft(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)
	empty := `{"kind":"group","combinator":"and","entries":[]}`
	triggers := []string{"rule_multi_a", "rule_multi_b"}

	r, err := m.Update(ctx, acme(env), fixtures.RuleMultiTriggerID, rules.UpdateInput{Revision: new(testhelper.RuleRevisionIn(ctx, t, acme(env), fixtures.RuleMultiTriggerID)), TriggerEvents: new(testhelper.RuleMatchers(triggers...)), Condition: new(testhelper.RuleCondition(t, empty))})

	require.NoError(t, err)
	_, draft := versioneddefinition.LiveAndDraft(r)
	assert.Nil(t, draft)
}

func TestPublishRefusesADraftWithNoActions(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)
	none := []ruleaction.Action{}
	_, err := m.Update(ctx, acme(env), fixtures.RuleTagClickedID, rules.UpdateInput{Revision: new(testhelper.RuleRevisionIn(ctx, t, acme(env), fixtures.RuleTagClickedID)), Actions: &none})
	require.NoError(t, err)

	_, err = m.Publish(ctx, acme(env), fixtures.RuleTagClickedID, testhelper.RuleRevisionIn(ctx, t, acme(env), fixtures.RuleTagClickedID))

	require.ErrorIs(t, err, rules.ErrInvalid)
	r, err := m.Get(ctx, acme(env), fixtures.RuleTagClickedID)
	require.NoError(t, err)
	live, _ := versioneddefinition.LiveAndDraft(r)
	assert.EqualValues(t, fixtures.RuleTagClickedLiveVersionID, live.ID)
}

// A draft names a Tag as much as a live version does (spec #767, "In use"): the Rule never
// published and the draft of an active Rule both hold theirs.
func TestADraftThatNamesATagUsesIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	neverPublished, err := testhelper.UnderWorkspaceLock(t, env.Bus, acme(env), func(l *scoped.WorkspaceLocked) ([]*ent.Rule, error) {
		return rulesuse.New().UsingTag(ctx, l, "rule-inactive")
	})
	require.NoError(t, err)
	draftOfActive, err := testhelper.UnderWorkspaceLock(t, env.Bus, acme(env), func(l *scoped.WorkspaceLocked) ([]*ent.Rule, error) {
		return rulesuse.New().UsingTag(ctx, l, "rule-clicked-v2")
	})
	require.NoError(t, err)

	assert.Equal(t, []int64{fixtures.RuleInactiveID}, lo.Map(neverPublished, func(r *ent.Rule, _ int) int64 { return r.ID }))
	assert.Equal(t, []int64{fixtures.RuleTagClickedID}, lo.Map(draftOfActive, func(r *ent.Rule, _ int) int64 { return r.ID }))
}

// Only an active Rule enrolls through its live version, so only that keeps an Automation from
// being archived (ADR 0099, ADR 0100): a draft, the active Rule's or a never-published one's, does
// not.
func TestOnlyTheLiveVersionOfAnActiveRuleEnrollsInAnAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)
	enroll := []ruleaction.Action{{Type: ruleaction.Enroll, AutomationID: fixtures.AutomationJobsWaitFirstID}}
	_, err := m.Update(ctx, acme(env), fixtures.RuleInactiveID, rules.UpdateInput{Revision: new(testhelper.RuleRevisionIn(ctx, t, acme(env), fixtures.RuleInactiveID)), Actions: &enroll})
	require.NoError(t, err)
	_, err = m.Update(ctx, acme(env), fixtures.RuleTagClickedID, rules.UpdateInput{Revision: new(testhelper.RuleRevisionIn(ctx, t, acme(env), fixtures.RuleTagClickedID)), Actions: &enroll})
	require.NoError(t, err)

	using, err := testhelper.UnderWorkspaceLock(t, env.Bus, acme(env), func(l *scoped.WorkspaceLocked) ([]*ent.Rule, error) {
		return m.ActiveEnrollingInto(ctx, l, fixtures.AutomationJobsWaitFirstID)
	})

	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.RuleEnrollWaitFirstID}, lo.Map(using, func(r *ent.Rule, _ int) int64 { return r.ID }))
}

// A dry run tries what the author is editing: the draft when there is one.
func TestDryRunUsesTheDraft(t *testing.T) {
	env := testhelper.Setup(t)

	res := dryRun(t, env, fixtures.RuleTagClickedID, fixtures.EventRuleClickLiamID)

	assert.Equal(t, rules.WouldFire, res.Outcome)
	types := lo.Map(res.Actions, func(a rules.PlannedAction, _ int) ruleaction.Type { return a.Type })
	require.Equal(t, []ruleaction.Type{ruleaction.ApplyTag}, types)
	assert.Contains(t, res.Actions[0].Summary, `"rule-clicked-v2"`)
}

// triggerActions are the actions of the version's Trigger events.
func triggerActions(v *ent.RuleVersion) []string {
	return lo.Map(rules.TriggerMatchers(v), func(m eventmatcher.Matcher, _ int) string { return m.Action })
}
