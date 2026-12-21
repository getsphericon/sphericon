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

	rule, err := reader.RulesGet(ctx, externalapi.RulesGetParams{RuleId: entityIDString(fixtures.RuleEnrollGreetingID)})
	require.NoError(t, err)
	live, published := rule.Response.Live.Get()
	require.True(t, published)
	require.NotEmpty(t, live.Actions)
	enroll, isEnroll := live.Actions[0].OneOf.GetEnrollAction()
	require.True(t, isEnroll, "an enroll Action, by its type")
	assert.Equal(t, entityIDString(fixtures.AutomationJobsGreetingID), enroll.AutomationID)
}

func TestExternalRulesReadNeedsTheAutomationsReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	reader := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)

	rule, err := reader.RulesGet(ctx, externalapi.RulesGetParams{RuleId: entityIDString(fixtures.RuleVipOnlyID)})
	require.NoError(t, err)
	assert.Equal(t, fixtures.RuleVipOnlyName, rule.Response.Name)
	assert.Equal(t, externalapi.RuleActivityStateActive, rule.Response.ActivityState)
	live, published := rule.Response.Live.Get()
	require.True(t, published)
	assert.True(t, rule.Response.Draft.Null, "no unpublished changes")
	assert.EqualValues(t, 1, live.Number)
	liveActions := testhelper.RuleTriggerActions(t, live.TriggerEvents)
	assert.Equal(t, []string{"rule_vip"}, liveActions)
	condition := testhelper.JSONOf(t, &live.Condition)
	assert.JSONEq(t, `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"vip","operator":"has"}]}`, condition)
	require.NotEmpty(t, live.Actions)
	tag, isTag := live.Actions[0].OneOf.GetApplyTagAction()
	require.True(t, isTag, "an apply_tag Action, by its type")
	assert.Equal(t, "rule-vip-seen", tag.Tag)

	listed, err := reader.RuleFiringsList(ctx, externalapi.RuleFiringsListParams{RuleID: entityIDString(fixtures.RuleTagClickedID)})
	require.NoError(t, err)
	assert.NotEmpty(t, lo.Drop(listed.Items, 1), "two firings")
	assert.Empty(t, lo.Drop(listed.Items, 2), "no more than two")

	_, err = reader.RulesGet(ctx, externalapi.RulesGetParams{RuleId: entityIDString(fixtures.RuleGlobexID)})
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
		TriggerEvents: testhelper.RuleTriggerInputs[externalapi.RuleTriggerEventInput](t, systemevent.MessageClicked),
		Actions:       []externalapi.RuleActionInput{applyTagAction("clicker")},
	}, externalapi.RulesCreateParams{})
	require.NoError(t, err)
	assert.Equal(t, externalapi.RuleActivityStateInactive, res.Response.ActivityState)

	_, err = author.RulesPublish(ctx, externalapi.RulesPublishParams{RuleId: res.Response.ID, IfMatch: testhelper.ETag(env.RuleRevision(ctx, t, testhelper.Key(res.Response.ID)))})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	active, err := publisher.RulesPublish(ctx, externalapi.RulesPublishParams{RuleId: res.Response.ID, IfMatch: testhelper.ETag(env.RuleRevision(ctx, t, testhelper.Key(res.Response.ID)))})
	require.NoError(t, err)
	assert.Equal(t, externalapi.RuleActivityStateActive, active.Response.ActivityState)

	_, err = author.RulesCreate(ctx, &externalapi.CreateRuleInput{
		Name:          "Typo",
		TriggerEvents: testhelper.RuleTriggerInputs[externalapi.RuleTriggerEventInput](t, systemevent.MessageClicked),
		Condition: externalapi.NewOptRuleConditionInput(testhelper.ConditionInput[externalapi.RuleConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"no_such_field","test":{"kind":"text","operator":"eq","value":"x"}}]}`)),
	}, externalapi.RulesCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	_, err = author.RulesCreate(ctx, &externalapi.CreateRuleInput{
		Name:          "Clicked twice this week",
		TriggerEvents: testhelper.RuleTriggerInputs[externalapi.RuleTriggerEventInput](t, systemevent.MessageClicked),
		Actions:       []externalapi.RuleActionInput{applyTagAction("keen")},
		Condition: externalapi.NewOptRuleConditionInput(testhelper.ConditionInput[externalapi.RuleConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"event","selection":{"kind":"system","action":"message.clicked","channels":["email"]},"operator":"atLeast","times":2,"withinDays":7}]}`)),
	}, externalapi.RulesCreateParams{})
	require.NoError(t, err)

	_, err = publisher.RulesDeactivate(ctx, externalapi.RulesDeactivateParams{RuleId: res.Response.ID})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	inactive, err := author.RulesDeactivate(ctx, externalapi.RulesDeactivateParams{RuleId: res.Response.ID})
	require.NoError(t, err)
	assert.Equal(t, externalapi.RuleActivityStateInactive, inactive.Response.ActivityState)
}

// A Rule's enroll Action is spelled `enroll`, as a Step's is: the earlier spelling `enroll_automation`
// is no Action type of the contract and is refused.
func TestExternalRuleRefusesTheEarlierSpellingOfAnEnrollAction(t *testing.T) {
	env := testhelper.Setup(t)
	edited := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeAutomationsWrite), externalapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		body["actions"].([]any)[0].(map[string]any)["type"] = "enroll_automation"
	})))

	_, err := edited.RulesCreate(t.Context(), &externalapi.CreateRuleInput{
		Name: "Enroll", TriggerEvents: testhelper.RuleTriggerInputs[externalapi.RuleTriggerEventInput](t, "checkout"),
		Actions: []externalapi.RuleActionInput{{OneOf: externalapi.NewEnrollActionInputRuleActionInputSum(externalapi.EnrollActionInput{
			Type: externalapi.EnrollActionInputTypeEnroll, AutomationID: entityIDString(fixtures.AutomationJobsGreetingID),
		})}},
	}, externalapi.RulesCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}
