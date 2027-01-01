package external_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/ruleversion"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// #748: a token with only the read and write scopes edits an active Rule's Trigger events,
// Condition and Actions. The edit is a draft and the live version is untouched (ADR 0065); what the
// Rule fires on meanwhile is TestUpdatingAnActiveRuleWritesADraftAndLeavesTheLiveVersion of the
// rules module.
func TestAnAuthoringTokenCannotChangeWhatAnActiveRuleDoes(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	form := &externalapi.UpdateRuleInput{
		TriggerEvents: testhelper.RuleTriggerInputs[externalapi.RuleTriggerEventInput](t, "rule_vip", "anything"),
		Condition:     externalapi.NewOptRuleConditionInput(testhelper.ConditionInput[externalapi.RuleConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`)),
		Actions:       []externalapi.RuleActionInput{applyTagAction("hijacked")},
	}
	params := externalapi.RulesUpdateParams{RuleID: entityIDString(fixtures.RuleVipOnlyID), IfMatch: testhelper.ETag(1)}

	res, err := author.RulesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	live, _ := res.Response.Live.Get()
	draft, drafted := res.Response.Draft.Get()
	require.True(t, drafted)
	liveActions := testhelper.RuleTriggerActions(t, live.TriggerEvents)
	assert.Equal(t, []string{"rule_vip"}, liveActions)
	liveTag := applyTagOf(t, &live.Actions[0])
	assert.Equal(t, "rule-vip-seen", liveTag)
	draftActions := testhelper.RuleTriggerActions(t, draft.TriggerEvents)
	assert.Equal(t, []string{"rule_vip", "anything"}, draftActions)
	draftTag := applyTagOf(t, &draft.Actions[0])
	assert.Equal(t, "hijacked", draftTag)
}

// Revert is authoring: it drops the draft with the write scope.
func TestExternalRevertDropsTheDraft(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	params := externalapi.RulesRevertParams{RuleID: entityIDString(fixtures.RuleTagClickedID), IfMatch: testhelper.ETag(1)}

	res, err := author.RulesRevert(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, res.Response.Draft.Null)
	live, _ := res.Response.Live.Get()
	tag := applyTagOf(t, &live.Actions[0])
	assert.Equal(t, "rule-clicked", tag)
}

func TestExternalRevertIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	for name, tc := range map[string]struct {
		scope  apitokens.Scope
		rule   int64
		status int
	}{
		"without the write scope": {apitokens.ScopeAutomationsRead, fixtures.RuleTagClickedID, http.StatusForbidden},
		"with nothing to revert":  {apitokens.ScopeAutomationsWrite, fixtures.RuleVipOnlyID, http.StatusConflict},
	} {
		t.Run(name, func(t *testing.T) {
			client := env.ExternalScoped(t, tc.scope)
			params := externalapi.RulesRevertParams{RuleID: entityIDString(tc.rule), IfMatch: testhelper.ETag(1)}

			before := ruleAndVersions(t, env, tc.rule)

			_, err := client.RulesRevert(t.Context(), params)

			testhelper.ExternalRefusal(t, err, tc.status)
			after := ruleAndVersions(t, env, tc.rule)
			assert.Equal(t, before, after)
		})
	}
}

// ruleAndVersions is what a revert could change of the fixture Rule: its revision and its versions.
func ruleAndVersions(t *testing.T, env *testhelper.TestEnv, ruleID int64) []string {
	t.Helper()
	stored := env.Unscoped.Rule.GetX(t.Context(), ruleID)
	versions := env.Unscoped.RuleVersion.Query().Where(ruleversion.RuleID(ruleID)).Order(ent.Asc(ruleversion.FieldID)).AllX(t.Context())
	return append([]string{fmt.Sprintf("revision %d", stored.Revision)}, lo.Map(versions, func(v *ent.RuleVersion, _ int) string {
		return fmt.Sprintf("version %d %s", v.ID, v.PublicationState)
	})...)
}
