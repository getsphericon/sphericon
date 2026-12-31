package external_test

import (
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Condition of each place (ADR 0181), as a client writes it: every kind of leaf and test the place
// admits, nested and negated.
const (
	segmentConditionOfEveryLeaf = `{"kind":"group","combinator":"and","entries":[
		{"kind":"attribute","attribute":"email","test":{"kind":"text","operator":"contains","value":"@acme.test"}},
		{"kind":"attribute","attribute":"phone","test":{"kind":"presence","operator":"set"}},
		{"kind":"birthday","test":{"kind":"moment","operator":"before","day":"2000-01-02"}},
		{"kind":"tag","name":"vip","operator":"has"},
		{"kind":"source","position":"first","test":{"kind":"text","operator":"neq","value":"direct"}},
		{"kind":"source","position":"last","test":{"kind":"presence","operator":"notSet"}},
		{"kind":"sourceDetail","position":"last","detail":"campaignName","test":{"kind":"text","operator":"contains","value":"sale"}},
		{"kind":"sourceDetail","position":"first","detail":"referrer","test":{"kind":"presence","operator":"set"}},
		{"kind":"group","combinator":"or","not":true,"entries":[
			{"kind":"channelState","channel":"telegram","operator":"is","states":["none"]},
			{"kind":"channelState","channel":"sms","operator":"isNot","states":["may_receive","needs_confirmation"]},
			{"kind":"engagementTracking","channel":"telegram","test":{"kind":"presence","operator":"notSet"}},
			{"kind":"engagementTracking","channel":"email","test":{"kind":"text","operator":"eq","value":"denied"}},
			{"kind":"customField","key":"courses_completed","test":{"kind":"number","operator":"gte","value":2.5}},
			{"kind":"customField","key":"plan","test":{"kind":"presence","operator":"set"}},
			{"kind":"birthday","test":{"kind":"withinLast","days":30}}
		]},
		{"kind":"event","selection":{"kind":"customer","action":"order.placed"},"operator":"atLeast","times":2,"withinDays":7},
		{"kind":"order","test":{"measure":"count","operator":"atMost","times":0,"withinDays":90}},
		{"kind":"order","test":{"measure":"last","when":{"kind":"moment","operator":"before","day":"2000-01-02"}}},
		{"kind":"order","test":{"measure":"last","when":{"kind":"withinLast","days":30}}}
	]}`
	ruleConditionOfEveryLeaf = `{"kind":"group","combinator":"or","entries":[
		{"kind":"tag","name":"vip","operator":"doesNotHave"},
		{"kind":"order","test":{"measure":"count","operator":"atLeast","times":2}},
		{"kind":"engagementTracking","channel":"sms","test":{"kind":"text","operator":"neq","value":"granted"}},
		{"kind":"group","combinator":"and","entries":[
			{"kind":"property","of":{"kind":"trigger"},"key":"cart.total","test":{"kind":"number","operator":"gt","value":100}},
			{"kind":"property","of":{"kind":"trigger"},"key":"coupon","test":{"kind":"presence","operator":"set"}},
			{"kind":"property","of":{"kind":"trigger"},"key":"url","test":{"kind":"text","operator":"beginsWith","value":"https://"}}
		]}
	]}`
)

// A Segment's and a Rule's Condition are each stored as sent and read back in the same shape, a
// Rule's in its draft version too.
func TestExternalConditionOfEachPlaceIsReadBackAsSent(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	segment := testhelper.ConditionInput[externalapi.SegmentConditionInput](t, segmentConditionOfEveryLeaf)
	rule := testhelper.ConditionInput[externalapi.RuleConditionInput](t, ruleConditionOfEveryLeaf)

	created, err := c.SegmentsCreate(ctx, &externalapi.CreateSegmentInput{Name: "Every leaf", Condition: segment}, externalapi.SegmentsCreateParams{})
	require.NoError(t, err)
	updated, err := c.SegmentsUpdate(ctx, &externalapi.UpdateSegmentInput{Condition: externalapi.NewOptSegmentConditionInput(segment)},
		externalapi.SegmentsUpdateParams{SegmentID: created.Response.ID, IfMatch: testhelper.ETag(int64(created.Response.Revision))})
	require.NoError(t, err)
	readSegment, err := c.SegmentsGet(ctx, externalapi.SegmentsGetParams{SegmentID: created.Response.ID})
	require.NoError(t, err)
	ruled, err := c.RulesCreate(ctx, &externalapi.CreateRuleInput{
		Name: "Every leaf", TriggerEvents: testhelper.RuleTriggerInputs[externalapi.RuleTriggerEventInput](t, "checkout"),
		Actions:   []externalapi.RuleActionInput{applyTagAction("x")},
		Condition: externalapi.NewOptRuleConditionInput(rule),
	}, externalapi.RulesCreateParams{})
	require.NoError(t, err)
	updatedRule, err := c.RulesUpdate(ctx, &externalapi.UpdateRuleInput{Condition: externalapi.NewOptRuleConditionInput(rule)},
		externalapi.RulesUpdateParams{RuleID: ruled.Response.ID, IfMatch: testhelper.ETag(int64(ruled.Response.Revision))})
	require.NoError(t, err)
	readRule, err := c.RulesGet(ctx, externalapi.RulesGetParams{RuleID: ruled.Response.ID})
	require.NoError(t, err)
	createdDraft, _ := ruled.Response.Draft.Get()
	updatedDraft, _ := updatedRule.Response.Draft.Get()
	readDraft, _ := readRule.Response.Draft.Get()

	createdCondition := testhelper.JSONOf(t, &created.Response.Condition)
	assert.JSONEq(t, segmentConditionOfEveryLeaf, createdCondition)
	updatedCondition := testhelper.JSONOf(t, &updated.Response.Condition)
	assert.JSONEq(t, segmentConditionOfEveryLeaf, updatedCondition)
	readSegmentCondition := testhelper.JSONOf(t, &readSegment.Response.Condition)
	assert.JSONEq(t, segmentConditionOfEveryLeaf, readSegmentCondition)
	createdDraftCondition := testhelper.JSONOf(t, &createdDraft.Condition)
	assert.JSONEq(t, ruleConditionOfEveryLeaf, createdDraftCondition)
	updatedDraftCondition := testhelper.JSONOf(t, &updatedDraft.Condition)
	assert.JSONEq(t, ruleConditionOfEveryLeaf, updatedDraftCondition)
	readDraftCondition := testhelper.JSONOf(t, &readDraft.Condition)
	assert.JSONEq(t, ruleConditionOfEveryLeaf, readDraftCondition)
}

// A leaf a place does not admit, or a test a leaf does not take, has no value in the place's type:
// the schema refuses it with a 400 that names its path, however deep it sits (ADR 0181).
func TestExternalConditionRefusesWhatItsPlaceDoesNotAdmitByItsPath(t *testing.T) {
	for _, tc := range []struct {
		name, leaf, path string
	}{
		{
			"a property test of the triggering Event in a Segment",
			`{"kind":"property","of":{"kind":"trigger"},"key":"url","test":{"kind":"text","operator":"eq","value":"x"}}`,
			"/condition/entries/1/entries/1",
		},
		{
			"a property test of the awaited Event in a Segment",
			`{"kind":"property","of":{"kind":"awaited","name":"purchase"},"key":"total","test":{"kind":"number","operator":"gt","value":100}}`,
			"/condition/entries/1/entries/1",
		},
		{
			"a property test of the awaited Event in an Event filter",
			`{"kind":"event","selection":{"kind":"customer","action":"order.created"},"operator":"atLeast","times":1,"filter":{"kind":"group","combinator":"and","entries":[` +
				`{"kind":"property","of":{"kind":"awaited","name":"purchase"},"key":"total","test":{"kind":"number","operator":"gt","value":100}}]}}`,
			"/condition/entries/1/entries/1/filter/entries/0/of",
		},
		{
			"a property test of an HTTP step's response in a Segment",
			`{"kind":"property","of":{"kind":"http","name":"coupon"},"key":"code","test":{"kind":"text","operator":"eq","value":"X1"}}`,
			"/condition/entries/1/entries/1",
		},
		{
			"a property test of an HTTP step's response in an Event filter",
			`{"kind":"event","selection":{"kind":"customer","action":"order.created"},"operator":"atLeast","times":1,"filter":{"kind":"group","combinator":"and","entries":[` +
				`{"kind":"property","of":{"kind":"http","name":"coupon"},"key":"code","test":{"kind":"text","operator":"eq","value":"X1"}}` + `]}}`,
			"/condition/entries/1/entries/1/filter/entries/0/of",
		},
		{
			"a test of an Enrollment's own message in a Segment",
			`{"kind":"stepMessage","step":"5a0f6d2e-8b1c-4e3a-9f7d-000000000002","engagement":"opened"}`,
			"/condition/entries/1/entries/1",
		},
		{
			"a text operator on a number test",
			`{"kind":"customField","key":"courses_completed","test":{"kind":"number","operator":"contains","value":1}}`,
			"/condition/entries/1/entries/1/test/operator",
		},
		{
			"an instant where a moment test takes a day",
			`{"kind":"birthday","test":{"kind":"moment","operator":"before","day":"2000-01-02T03:04:05Z"}}`,
			"/condition/entries/1/entries/1/test/day",
		},
		{
			"an unknown attribute",
			`{"kind":"attribute","attribute":"password","test":{"kind":"text","operator":"eq","value":"x"}}`,
			"/condition/entries/1/entries/1/attribute",
		},
		{
			"a number test on an attribute",
			`{"kind":"attribute","attribute":"email","test":{"kind":"number","operator":"gt","value":1}}`,
			"/condition/entries/1/entries/1/test",
		},
		{
			"a consent of a Channel that takes none",
			`{"kind":"engagementTracking","channel":"push","test":{"kind":"presence","operator":"set"}}`,
			"/condition/entries/1/entries/1/channel",
		},
		{
			"a number test on a consent",
			`{"kind":"engagementTracking","channel":"email","test":{"kind":"number","operator":"gt","value":1}}`,
			"/condition/entries/1/entries/1/test",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			edited := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeSegmentsWrite), externalapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
				body["condition"] = testhelper.NestedCondition(t, tc.leaf)
			})))

			_, err := edited.SegmentsCreate(t.Context(), &externalapi.CreateSegmentInput{
				Name: "Misplaced", Condition: testhelper.ConditionInput[externalapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`),
			}, externalapi.SegmentsCreateParams{})

			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{tc.path}, slices.Collect(maps.Keys(testhelper.FieldDetails(refused.Errors))))
		})
	}
}

// A Rule's Condition admits neither the test of an Enrollment's own message (ADR 0122) nor a test of
// the Event a Wait for event arrived on (ADR 0136) or of an HTTP step's response (ADR 0161), an
// Automation's alone: the schema refuses each
// with a 400 that names its path.
func TestExternalRuleConditionRefusesWhatOnlyAnAutomationAdmitsByItsPath(t *testing.T) {
	for _, tc := range []struct {
		name, leaf, path string
	}{
		{
			"a test of an Enrollment's own message",
			`{"kind":"stepMessage","step":"5a0f6d2e-8b1c-4e3a-9f7d-000000000002","engagement":"clicked"}`,
			"/condition/entries/1/entries/1",
		},
		{
			"a property test of the awaited Event",
			`{"kind":"property","of":{"kind":"awaited","name":"purchase"},"key":"total","test":{"kind":"number","operator":"gt","value":100}}`,
			"/condition/entries/1/entries/1/of",
		},
		{
			"a property test of an HTTP step's response",
			`{"kind":"property","of":{"kind":"http","name":"coupon"},"key":"code","test":{"kind":"text","operator":"eq","value":"X1"}}`,
			"/condition/entries/1/entries/1/of",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			edited := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeAutomationsWrite), externalapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
				body["condition"] = testhelper.NestedCondition(t, tc.leaf)
			})))

			_, err := edited.RulesCreate(t.Context(), &externalapi.CreateRuleInput{
				Name: "Misplaced", TriggerEvents: testhelper.RuleTriggerInputs[externalapi.RuleTriggerEventInput](t, "checkout"),
				Actions:   []externalapi.RuleActionInput{applyTagAction("x")},
				Condition: externalapi.NewOptRuleConditionInput(testhelper.ConditionInput[externalapi.RuleConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`)),
			}, externalapi.RulesCreateParams{})

			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{tc.path}, slices.Collect(maps.Keys(testhelper.FieldDetails(refused.Errors))))
		})
	}
}
