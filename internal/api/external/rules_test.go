package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A Rule that enrolls Contacts in an Automation reads as it is stored: the action kind and the
// Automation it names, the same as on the site API.
func TestExternalRulesReadAnEnrollAction(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	reader := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)

	rule, err := reader.RulesGet(ctx, externalapi.RulesGetParams{ID: entityIDString(fixtures.RuleEnrollGreetingID)})
	require.NoError(t, err)
	live, published := rule.Response.Live.Get()
	require.True(t, published)
	actionTypes := lo.Map(live.Actions, func(a externalapi.RuleAction, _ int) externalapi.RuleActionType { return a.Type })
	require.Equal(t, []externalapi.RuleActionType{externalapi.RuleActionTypeEnrollAutomation}, actionTypes)
	assert.Equal(t, entityIDString(fixtures.AutomationJobsGreetingID), live.Actions[0].AutomationId.Or(entityIDString(0)))
}

func TestExternalRulesReadNeedsTheAutomationsReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	reader := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)

	rule, err := reader.RulesGet(ctx, externalapi.RulesGetParams{ID: entityIDString(fixtures.RuleVipOnlyID)})
	require.NoError(t, err)
	assert.Equal(t, fixtures.RuleVipOnlyName, rule.Response.Name)
	assert.Equal(t, externalapi.RuleActivityStateActive, rule.Response.ActivityState)
	live, published := rule.Response.Live.Get()
	require.True(t, published)
	assert.True(t, rule.Response.Draft.Null, "no unpublished changes")
	assert.EqualValues(t, 1, live.Number)
	assert.Equal(t, []string{"rule_vip"}, live.TriggerEvents)
	condition := testhelper.JSONOf(t, &live.Condition)
	assert.JSONEq(t, `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"vip","operator":"has"}]}`, condition)
	actionTypes := lo.Map(live.Actions, func(a externalapi.RuleAction, _ int) externalapi.RuleActionType { return a.Type })
	require.Equal(t, []externalapi.RuleActionType{externalapi.RuleActionTypeApplyTag}, actionTypes)
	assert.Equal(t, "rule-vip-seen", live.Actions[0].Tag.Or(""))

	listed, err := reader.RuleFiringsList(ctx, externalapi.RuleFiringsListParams{RuleId: entityIDString(fixtures.RuleTagClickedID)})
	require.NoError(t, err)
	assert.NotEmpty(t, lo.Drop(listed.Items, 1), "two firings")
	assert.Empty(t, lo.Drop(listed.Items, 2), "no more than two")

	_, err = reader.RulesGet(ctx, externalapi.RulesGetParams{ID: entityIDString(fixtures.RuleGlobexID)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	denied := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	_, err = denied.RulesList(ctx, externalapi.RulesListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// Created Rules are always inactive, even for a token that may publish; publishing takes the
// send-class scope, deactivating only the write scope, and a Condition naming an unknown custom
// field is refused.
func TestExternalRulesCreatePublishAndDeactivate(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	publisher := env.ExternalScoped(t, apitokens.ScopeAutomationsPublish)

	res, err := author.RulesCreate(ctx, &externalapi.CreateRuleInput{
		Name:          "Tag who clicks",
		TriggerEvents: []string{systemevent.EmailClicked},
		Actions:       []externalapi.RuleActionInput{{Type: externalapi.RuleActionTypeApplyTag, Tag: externalapi.NewOptString("clicker")}},
	}, externalapi.RulesCreateParams{})
	require.NoError(t, err)
	assert.Equal(t, externalapi.RuleActivityStateInactive, res.Response.ActivityState)

	_, err = author.RulesPublish(ctx, externalapi.RulesPublishParams{ID: res.Response.ID, IfMatch: testhelper.ETag(env.RuleRevision(ctx, t, testhelper.Key(res.Response.ID)))})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	active, err := publisher.RulesPublish(ctx, externalapi.RulesPublishParams{ID: res.Response.ID, IfMatch: testhelper.ETag(env.RuleRevision(ctx, t, testhelper.Key(res.Response.ID)))})
	require.NoError(t, err)
	assert.Equal(t, externalapi.RuleActivityStateActive, active.Response.ActivityState)

	_, err = author.RulesCreate(ctx, &externalapi.CreateRuleInput{
		Name:          "Typo",
		TriggerEvents: []string{systemevent.EmailClicked},
		Condition: externalapi.NewOptRuleConditionInput(testhelper.ConditionInput[externalapi.RuleConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"no_such_field","test":{"kind":"text","operator":"eq","value":"x"}}]}`)),
	}, externalapi.RulesCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	_, err = author.RulesCreate(ctx, &externalapi.CreateRuleInput{
		Name:          "Clicked twice this week",
		TriggerEvents: []string{systemevent.EmailClicked},
		Actions:       []externalapi.RuleActionInput{{Type: externalapi.RuleActionTypeApplyTag, Tag: externalapi.NewOptString("keen")}},
		Condition: externalapi.NewOptRuleConditionInput(testhelper.ConditionInput[externalapi.RuleConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"event","action":"email.clicked","operator":"atLeast","times":2,"withinDays":7}]}`)),
	}, externalapi.RulesCreateParams{})
	require.NoError(t, err)

	_, err = publisher.RulesDeactivate(ctx, externalapi.RulesDeactivateParams{ID: res.Response.ID})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	inactive, err := author.RulesDeactivate(ctx, externalapi.RulesDeactivateParams{ID: res.Response.ID})
	require.NoError(t, err)
	assert.Equal(t, externalapi.RuleActivityStateInactive, inactive.Response.ActivityState)
}
