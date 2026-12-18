package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteRuleReadsItsLiveVersionAndItsDraft(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	got, err := c.SiteRulesGet(t.Context(), siteapi.SiteRulesGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](fixtures.RuleTagClickedID),
	})

	require.NoError(t, err)
	res := got
	live, isLive := res.Live.Get()
	draft, drafted := res.Draft.Get()
	require.True(t, isLive)
	require.True(t, drafted)
	assert.EqualValues(t, 1, live.Number)
	assert.Equal(t, "rule-clicked", live.Actions[0].Tag)
	assert.EqualValues(t, 2, draft.Number)
	assert.Equal(t, "rule-clicked-v2", draft.Actions[0].Tag)
	draftActions := testhelper.RuleTriggerActions(t, draft.TriggerEvents)
	assert.Equal(t, []string{"rule_click"}, draftActions)
}

// The editor sends every field on save, the empty group for no Condition: saving a live Rule
// unchanged makes no draft.
func TestSiteSavingALiveRuleUnchangedMakesNoDraft(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	updated, err := c.SiteRulesUpdate(t.Context(), &siteapi.SiteUpdateRuleInput{
		Name:          "Either of two events",
		TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "rule_multi_a", "rule_multi_b"),
		Condition:     testhelper.ConditionInput[siteapi.RuleConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`),
		Actions: []siteapi.SiteRuleActionEdit{
			actionEdit(tagAction(siteapi.RuleActionTypeApplyTag, "rule-multi")),
			actionEdit(tagAction(siteapi.RuleActionTypeRemoveTag, "vip")),
		},
	}, siteapi.SiteRulesUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](fixtures.RuleMultiTriggerID)})

	require.NoError(t, err)
	res := updated
	assert.True(t, res.Draft.Null)
}

func TestSiteRevertRefusesARuleNeverPublished(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteRulesRevert(t.Context(), siteapi.SiteRulesRevertParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](fixtures.RuleInactiveID),
	})

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, "no unpublished changes to revert", refused.Detail.Or(""))
}
