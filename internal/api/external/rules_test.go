package external_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/getsphericon/sphericon/ent/ruleversion"

	"github.com/brianvoe/gofakeit/v7"

	"github.com/getsphericon/sphericon/ent/rule"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"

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

	read, err := reader.RulesGet(ctx, externalapi.RulesGetParams{RuleID: entityIDString(fixtures.RuleEnrollGreetingID)})
	require.NoError(t, err)
	live, published := read.Response.Live.Get()
	require.True(t, published)
	require.NotEmpty(t, live.Actions)
	enroll, isEnroll := live.Actions[0].OneOf.GetEnrollAction()
	require.True(t, isEnroll, "an enroll Action, by its type")
	assert.Equal(t, entityIDString(fixtures.AutomationJobsGreetingID), enroll.AutomationID)
}

// A Condition over the lists of its Trigger event reads as it is stored, nested filters and all.
func TestExternalRulesReadAListCondition(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RuleReturnsID, apitokens.ScopeAutomationsRead))
	params := externalapi.RulesGetParams{RuleID: entityIDString(fixtures.RuleOutdoorPurchasesID)}

	read, err := reader.RulesGet(t.Context(), params)

	require.NoError(t, err)
	live := read.Response.Live.Value
	condition := testhelper.JSONOf(t, &live.Condition)
	assert.JSONEq(t, `{"kind":"group","combinator":"and","entries":[
		{"kind":"attribute","attribute":"email","test":{"kind":"text","operator":"eq","value":"lia@rulereturns.test"}},
		{"kind":"property","of":{"kind":"trigger"},"key":"status","test":{"kind":"text","operator":"eq","value":"paid"}},
		{"kind":"property","of":{"kind":"trigger"},"key":"categories","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
			{"kind":"property","test":{"kind":"text","operator":"eq","value":"outdoors"}}
		]}}},
		{"kind":"property","of":{"kind":"trigger"},"key":"products","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
			{"kind":"property","key":"sku","test":{"kind":"text","operator":"eq","value":"Y"}},
			{"kind":"property","key":"quantity","test":{"kind":"number","operator":"gt","value":1}}
		]}}}
	]}`, condition)
}

func TestExternalRulesReadShowsTheLiveVersion(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)
	params := externalapi.RulesGetParams{RuleID: entityIDString(fixtures.RuleVipOnlyID)}

	read, err := reader.RulesGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, fixtures.RuleVipOnlyName, read.Response.Name)
	assert.Equal(t, externalapi.RuleActivityStateActive, read.Response.ActivityState)
	live, published := read.Response.Live.Get()
	require.True(t, published)
	assert.True(t, read.Response.Draft.Null, "no unpublished changes")
	assert.Equal(t, int32(1), live.Number)
	liveActions := testhelper.RuleTriggerActions(t, live.TriggerEvents)
	assert.Equal(t, []string{"rule_vip"}, liveActions)
	condition := testhelper.JSONOf(t, &live.Condition)
	assert.JSONEq(t, `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"vip","operator":"has"}]}`, condition)
	tags := lo.Map(live.Actions, func(a externalapi.RuleAction, _ int) string { return applyTagOf(t, &a) })
	assert.Equal(t, []string{"rule-vip-seen"}, tags)
}

func TestExternalRuleFiringsAreListedWithTheReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)
	params := externalapi.RuleFiringsListParams{RuleID: entityIDString(fixtures.RuleTagClickedID)}

	listed, err := reader.RuleFiringsList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(listed.Items, func(f externalapi.RuleFiringResource, _ int) externalapi.EntityID { return f.ID })
	assert.ElementsMatch(t, []externalapi.EntityID{entityIDString(fixtures.RuleFiringDoneID), entityIDString(fixtures.RuleFiringPendingID)}, ids)
}

func TestExternalRulesOfAnotherWorkspaceAreNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)

	_, err := reader.RulesGet(t.Context(), externalapi.RulesGetParams{RuleID: entityIDString(fixtures.RuleGlobexID)})

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExternalRulesReadNeedsTheAutomationsReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	_, err := reader.RulesList(t.Context(), externalapi.RulesListParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// fakeRuleForm is a Rule that tags a Contact who clicked.
func fakeRuleForm(t *testing.T, faker *gofakeit.Faker) *externalapi.CreateRuleInput {
	t.Helper()
	return &externalapi.CreateRuleInput{
		Name:          externalapi.Name(faker.Company()),
		TriggerEvents: testhelper.RuleTriggerInputs[externalapi.RuleTriggerEventInput](t, systemevent.MessageClicked),
		Actions:       []externalapi.RuleActionInput{applyTagAction(faker.Noun())},
	}
}

// Created Rules are always inactive, even for a token that may publish.
func TestExternalRulesCreateIsInactive(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish)
	form := fakeRuleForm(t, gofakeit.New(1))

	res, err := author.RulesCreate(t.Context(), form, externalapi.RulesCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, externalapi.RuleActivityStateInactive, res.Response.ActivityState)
	stored := env.Unscoped.Rule.GetX(t.Context(), testhelper.Key(res.Response.ID))
	assert.Equal(t, string(form.Name), stored.Name)
	assert.Equal(t, stored.Revision, int64(res.Response.Revision), "the revision a Publish sends back")
}

func TestExternalRulesCreateTakesAConditionOverEvents(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	form := fakeRuleForm(t, gofakeit.New(1))
	sent := `{"kind":"group","combinator":"and","entries":[{"kind":"event","selection":{"kind":"system","action":"message.clicked","channels":["email"]},"operator":"atLeast","times":2,"withinDays":7}]}`
	form.Condition = externalapi.NewOptRuleConditionInput(testhelper.ConditionInput[externalapi.RuleConditionInput](t, sent))

	res, err := author.RulesCreate(t.Context(), form, externalapi.RulesCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, externalapi.RuleActivityStateInactive, res.Response.ActivityState)
	stored := env.Unscoped.Rule.GetX(t.Context(), testhelper.Key(res.Response.ID))
	assert.Equal(t, string(form.Name), stored.Name)
	draft := env.Unscoped.RuleVersion.Query().Where(ruleversion.RuleID(stored.ID)).OnlyX(t.Context())
	condition, err := json.Marshal(draft.Condition)
	require.NoError(t, err)
	assert.JSONEq(t, sent, string(condition))
}

func TestExternalRulesCreateRefusesAnUnknownCustomField(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	form := fakeRuleForm(t, gofakeit.New(1))
	form.Condition = externalapi.NewOptRuleConditionInput(testhelper.ConditionInput[externalapi.RuleConditionInput](t,
		`{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"no_such_field","test":{"kind":"text","operator":"eq","value":"x"}}]}`))

	_, err := author.RulesCreate(t.Context(), form, externalapi.RulesCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	stored := env.Unscoped.Rule.Query().Where(rule.WorkspaceID(fixtures.AcmeID), rule.Name(string(form.Name))).IDsX(t.Context())
	assert.Empty(t, stored)
}

// Publishing takes the send-class scope.
func TestExternalRulesPublishNeedsThePublishScope(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	params := externalapi.RulesPublishParams{RuleID: entityIDString(fixtures.RuleTagClickedID), IfMatch: testhelper.ETag(1)}
	before := env.Unscoped.RuleVersion.GetX(t.Context(), fixtures.RuleTagClickedDraftVersionID)

	_, err := author.RulesPublish(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	after := env.Unscoped.RuleVersion.GetX(t.Context(), fixtures.RuleTagClickedDraftVersionID)
	assert.Equal(t, before.PublicationState, after.PublicationState)
}

func TestExternalRulesPublishMakesTheDraftLive(t *testing.T) {
	env := testhelper.Setup(t)
	publisher := env.ExternalScoped(t, apitokens.ScopeAutomationsPublish)
	params := externalapi.RulesPublishParams{RuleID: entityIDString(fixtures.RuleTagClickedID), IfMatch: testhelper.ETag(1)}

	published, err := publisher.RulesPublish(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.RuleActivityStateActive, published.Response.ActivityState)
	live, _ := published.Response.Live.Get()
	assert.Equal(t, int32(2), live.Number)
	tag := applyTagOf(t, &live.Actions[0])
	assert.Equal(t, "rule-clicked-v2", tag)
	assert.True(t, published.Response.Draft.Null)
}

// Deactivating takes only the write scope.
func TestExternalRulesDeactivate(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)

	inactive, err := author.RulesDeactivate(t.Context(), externalapi.RulesDeactivateParams{RuleID: entityIDString(fixtures.RuleVipOnlyID)})

	require.NoError(t, err)
	assert.Equal(t, externalapi.RuleActivityStateInactive, inactive.Response.ActivityState)
}

func TestExternalRulesDeactivateNeedsTheWriteScope(t *testing.T) {
	env := testhelper.Setup(t)
	publisher := env.ExternalScoped(t, apitokens.ScopeAutomationsPublish)

	_, err := publisher.RulesDeactivate(t.Context(), externalapi.RulesDeactivateParams{RuleID: entityIDString(fixtures.RuleVipOnlyID)})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	stored := env.Unscoped.Rule.GetX(t.Context(), fixtures.RuleVipOnlyID)
	assert.Equal(t, definitionstate.ActivityStateActive, stored.ActivityState)
}
