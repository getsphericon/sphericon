package rules_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contacttag"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

func dryRun(t *testing.T, env *testhelper.TestEnv, ruleID, eventID int64) rules.DryRun {
	t.Helper()
	res, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now).DryRun(t.Context(), scoped.New(env.DB, fixtures.AcmeID), ruleID, eventID)
	require.NoError(t, err)
	return res
}

func TestDryRunReportsTheActionsAStoredEventWouldRun(t *testing.T) {
	env := testhelper.Setup(t)

	res := dryRun(t, env, fixtures.RuleUrlPricingID, fixtures.EventRuleUrlPricingID)

	assert.Equal(t, rules.WouldFire, res.Outcome)
	types := lo.Map(res.Actions, func(a rules.PlannedAction, _ int) ruleaction.Type { return a.Type })
	require.Equal(t, []ruleaction.Type{ruleaction.ApplyTag}, types)
	assert.Contains(t, res.Actions[0].Summary, "rule-pricing")
}

func TestDryRunWritesAndRunsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	firingsOf := func() []int64 {
		return env.Unscoped.RuleFiring.Query().Where(rulefiring.RuleID(fixtures.RuleTagClickedID)).IDsX(ctx)
	}
	liamsTags := func() []int {
		return env.Unscoped.ContactTag.Query().Where(contacttag.ContactID(fixtures.ContactLiamID)).Select(contacttag.FieldTagID).IntsX(ctx)
	}
	firingsBefore := firingsOf()
	tagsBefore := liamsTags()
	jobsBefore := env.JobsOf(t, rules.ActionsKind)

	dryRun(t, env, fixtures.RuleTagClickedID, fixtures.EventRuleClickLiamID)
	dryRun(t, env, fixtures.RuleTagClickedID, fixtures.EventRuleClickLiamID)

	firingsAfter := firingsOf()
	assert.Equal(t, firingsBefore, firingsAfter, "no Firing")
	tagsAfter := liamsTags()
	assert.Equal(t, tagsBefore, tagsAfter, "no Tag change")
	jobsAfter := env.JobsOf(t, rules.ActionsKind)
	assert.Equal(t, jobsBefore, jobsAfter, "no Actions job queued")
}

func TestDryRunSaysWhyARuleWouldNotFire(t *testing.T) {
	env := testhelper.Setup(t)

	// RuleVipOnly needs the vip Tag, which Liam lacks; the Event has no Contact; the Rule has
	// another Trigger event.
	notVip := dryRun(t, env, fixtures.RuleVipOnlyID, fixtures.EventRuleVipLiamID)
	assert.Equal(t, rules.ConditionNotMet, notVip.Outcome)
	anonymous := dryRun(t, env, fixtures.RuleTagClickedID, fixtures.EventRuleClickAnonymousID)
	assert.Equal(t, rules.NoContact, anonymous.Outcome)
	otherTrigger := dryRun(t, env, fixtures.RuleVipOnlyID, fixtures.EventRuleClickLiamID)
	assert.Equal(t, rules.NotTriggered, otherTrigger.Outcome)
	assert.Empty(t, notVip.Actions)
}

// A mail scanner's open or click never fires a Rule, so a dry run on one must not say it would.
func TestDryRunSaysAMachineEventNeverFires(t *testing.T) {
	env := testhelper.Setup(t)

	res := dryRun(t, env, fixtures.RuleTagClickedID, fixtures.EventRuleClickMachineID)

	assert.Equal(t, rules.Machine, res.Outcome)
	assert.Empty(t, res.Actions)
}

// History loaded with a backfill is recorded and never reacted to, so a dry run on it must not say
// the Rule would fire.
func TestDryRunSaysABackfilledEventNeverFires(t *testing.T) {
	env := testhelper.Setup(t)

	res := dryRun(t, env, fixtures.RuleTagClickedID, fixtures.EventRuleClickBackfillID)

	assert.Equal(t, rules.Backfill, res.Outcome)
	assert.Empty(t, res.Actions)
}

func TestDryRunTestsTheStoredEventsProperties(t *testing.T) {
	env := testhelper.Setup(t)

	pricing := dryRun(t, env, fixtures.RuleUrlPricingID, fixtures.EventRuleUrlPricingID)
	assert.Equal(t, rules.WouldFire, pricing.Outcome)
	docs := dryRun(t, env, fixtures.RuleUrlPricingID, fixtures.EventRuleUrlDocsID)
	assert.Equal(t, rules.ConditionNotMet, docs.Outcome)
}

// An Event too heavy to be shown to a Rule has no properties for a real firing; a dry run must
// say the same, not "would fire" for an Event the Rule would never fire on.
func TestDryRunSeesAnOversizedEventsPropertiesAsAbsent(t *testing.T) {
	env := testhelper.Setup(t)

	oversized := dryRun(t, env, fixtures.RuleUrlPricingID, fixtures.EventRuleUrlOversizedID)
	assert.Equal(t, rules.ConditionNotMet, oversized.Outcome)
}

func TestDryRunTestsAnInactiveRuleWithoutLookingAtActivation(t *testing.T) {
	env := testhelper.Setup(t)

	// RuleInactive is inactive: dry-running it shows what publishing it would do.
	res := dryRun(t, env, fixtures.RuleInactiveID, fixtures.EventRuleClickLiamID)

	assert.Equal(t, rules.NotTriggered, res.Outcome, "rule_click is not the inactive Rule's Trigger event")
}

func TestDryRunRefusesAnotherWorkspacesEventOrRule(t *testing.T) {
	env := testhelper.Setup(t)
	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), time.Now)
	s := scoped.New(env.DB, fixtures.AcmeID)

	_, err := m.DryRun(t.Context(), s, fixtures.RuleTagClickedID, fixtures.EventGlobexID)
	require.ErrorIs(t, err, rules.ErrEventNotFound)
	_, err = m.DryRun(t.Context(), s, fixtures.RuleGlobexID, fixtures.EventRuleClickLiamID)
	assert.ErrorIs(t, err, rules.ErrNotFound)
}
