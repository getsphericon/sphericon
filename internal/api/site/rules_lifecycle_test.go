package site_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Delete discards a Rule whether or not it has fired (ADR 0100): each leaves the list and is still
// read by id, inactive with discardedAt set, with its Firings, and changes no more; deleting it
// again changes nothing.
func TestSiteRulesDeleteKeepsARuleWithOrWithoutFirings(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	fired, never := idStr(fixtures.RuleTagClickedID), idStr(fixtures.RuleInactiveID)

	for _, id := range []siteapi.EntityID{fired, never} {
		err := c.SiteRulesDelete(ctx, siteapi.SiteRulesDeleteParams{WorkspaceID: ws, RuleID: id})
		require.NoError(t, err)

		res, err := c.SiteRulesGet(ctx, siteapi.SiteRulesGetParams{WorkspaceID: ws, RuleID: id})
		require.NoError(t, err)
		_, discardedAt := res.DiscardedAt.Get()
		assert.True(t, discardedAt)
		assert.Equal(t, siteapi.RuleActivityStateInactive, res.ActivityState)

		again := c.SiteRulesDelete(ctx, siteapi.SiteRulesDeleteParams{WorkspaceID: ws, RuleID: id})
		require.NoError(t, again)
		rename := testhelper.Resend[siteapi.SiteUpdateRuleInput](t, res)
		rename.Name = "renamed"
		_, renamed := c.SiteRulesUpdate(ctx, &rename, siteapi.SiteRulesUpdateParams{WorkspaceID: ws, RuleID: id})
		testhelper.SiteRefusal(t, renamed, http.StatusNotFound, "a deleted Rule changes no more")
		_, published := c.SiteRulesPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.RuleRevision(ctx, t, testhelper.Key(id)))}, siteapi.SiteRulesPublishParams{WorkspaceID: ws, RuleID: id})
		testhelper.SiteRefusal(t, published, http.StatusNotFound, "a deleted Rule is never published again")
	}
	firings, err := c.SiteRuleFiringsList(ctx, siteapi.SiteRuleFiringsListParams{WorkspaceID: ws, RuleID: fired})
	require.NoError(t, err)
	assert.NotEmpty(t, firings.Items)

	listed, err := c.SiteRulesList(ctx, siteapi.SiteRulesListParams{WorkspaceID: ws})
	require.NoError(t, err)
	for _, r := range listed.Items {
		assert.NotContains(t, []siteapi.EntityID{fired, never}, r.ID)
	}
}

func TestSiteRulesRefuseTooManyActionsAndAnOversizedCondition(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	actions := make([]siteapi.SiteRuleActionInput, rules.MaxActions+1)
	for i := range actions {
		actions[i] = tagAction(siteapi.RuleActionTypeApplyTag, "t"+strconv.Itoa(i))
	}

	_, tooMany := c.SiteRulesCreate(ctx, &siteapi.SiteCreateRuleInput{Name: siteapi.NewOptName("big"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "a"), Actions: actions},
		siteapi.SiteRulesCreateParams{WorkspaceID: ws})
	refused := testhelper.SiteRefusal(t, tooMany, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refused), "at most 20 Actions")

	leaf := `{"kind":"tag","name":"vip","operator":"has"}`
	var body strings.Builder
	body.WriteString(`{"kind":"group","combinator":"and","entries":[`)
	for i := 0; i <= condition.MaxNodes; i++ {
		body.WriteString(leaf + ",")
	}
	body.WriteString(leaf + `]}`)
	_, bigCondition := c.SiteRulesCreate(ctx, &siteapi.SiteCreateRuleInput{
		Name: siteapi.NewOptName("wide"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "a"),
		Condition: siteapi.NewOptRuleConditionInput(testhelper.ConditionInput[siteapi.RuleConditionInput](t, body.String())),
	}, siteapi.SiteRulesCreateParams{WorkspaceID: ws})
	refusedCondition := testhelper.SiteRefusal(t, bigCondition, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refusedCondition), "Condition")
}

// A Rule's Condition is refused at the test that is wrong, in words: an event test whose filter names a
// Tag the Workspace does not have (ADR 0153).
func TestSiteRuleRefusesAConditionAtTheTestThatNamesAnUnknownTag(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteRulesCreate(t.Context(), &siteapi.SiteCreateRuleInput{
		Name: siteapi.NewOptName("tagged"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "a"),
		Condition: siteapi.NewOptRuleConditionInput(testhelper.ConditionInput[siteapi.RuleConditionInput](t, `{"kind":"group","combinator":"and","entries":[
			{"kind":"event","selection":{"kind":"system","action":"contact.tagged","channels":[]},"operator":"atLeast","times":1,
				"filter":{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"tag","test":{"kind":"text","operator":"eq","value":"no-such-tag"}}]}}]}`)),
	}, siteapi.SiteRulesCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, `the filter names an unknown Tag "no-such-tag"`, map[string]string(refused.Fields)["condition.entries[0].filter.entries[0]"])
	assert.Contains(t, testhelper.SiteMessage(refused), `entry 0: filter: entry 0: the filter names an unknown Tag "no-such-tag"`)
}
