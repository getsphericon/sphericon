package external_test

import (
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	entrule "github.com/getsphericon/sphericon/ent/rule"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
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

// storedDraftRuleCondition is the Condition of the Rule's draft as stored, as a document.
func storedDraftRuleCondition(t *testing.T, env *testhelper.TestEnv, ruleID int64) string {
	t.Helper()
	row, err := env.Unscoped.Rule.Query().Where(entrule.ID(ruleID)).WithLiveAndDraftVersions().Only(t.Context())
	require.NoError(t, err)
	return testhelper.Document(t, row.DraftVersion().Condition)
}

// A Segment's and a Rule's Condition are each stored as sent and answered in the same shape, a
// Rule's in its draft version.
func TestExternalSegmentsCreateTakesAConditionOfEveryLeaf(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite)
	form := &externalapi.CreateSegmentInput{Name: "Every leaf", Condition: testhelper.ConditionInput[externalapi.SegmentConditionInput](t, segmentConditionOfEveryLeaf)}

	created, err := c.SegmentsCreate(t.Context(), form, externalapi.SegmentsCreateParams{})

	require.NoError(t, err)
	answered := testhelper.JSONOf(t, &created.Response.Condition)
	assert.JSONEq(t, segmentConditionOfEveryLeaf, answered)
	stored := env.Unscoped.Segment.GetX(t.Context(), testhelper.Key(created.Response.ID))
	kept := testhelper.Document(t, stored.Condition)
	assert.JSONEq(t, segmentConditionOfEveryLeaf, kept)
}

func TestExternalSegmentsUpdateTakesAConditionOfEveryLeaf(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite)
	form := &externalapi.UpdateSegmentInput{Condition: externalapi.NewOptSegmentConditionInput(
		testhelper.ConditionInput[externalapi.SegmentConditionInput](t, segmentConditionOfEveryLeaf))}
	params := externalapi.SegmentsUpdateParams{SegmentID: entityIDString(fixtures.SegmentActiveID), IfMatch: testhelper.ETag(1)}

	updated, err := c.SegmentsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	answered := testhelper.JSONOf(t, &updated.Response.Condition)
	assert.JSONEq(t, segmentConditionOfEveryLeaf, answered)
	stored := env.Unscoped.Segment.GetX(t.Context(), fixtures.SegmentActiveID)
	kept := testhelper.Document(t, stored.Condition)
	assert.JSONEq(t, segmentConditionOfEveryLeaf, kept)
}

// A Rule's Condition is read back in the shape a client writes it. RuleVipOnly asks for the Tag vip.
func TestExternalRulesGetAnswersTheConditionInTheShapeItIsWritten(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)

	rule, err := c.RulesGet(t.Context(), externalapi.RulesGetParams{RuleID: entityIDString(fixtures.RuleVipOnlyID)})

	require.NoError(t, err)
	live, ok := rule.Response.Live.Get()
	require.True(t, ok)
	answered := testhelper.JSONOf(t, &live.Condition)
	assert.JSONEq(t, `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"vip","operator":"has"}]}`, answered)
}

func TestExternalRulesCreateTakesAConditionOfEveryLeaf(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	form := &externalapi.CreateRuleInput{
		Name: "Every leaf", TriggerEvents: testhelper.RuleTriggerInputs[externalapi.RuleTriggerEventInput](t, "checkout"),
		Actions:   []externalapi.RuleActionInput{applyTagAction("x")},
		Condition: externalapi.NewOptRuleConditionInput(testhelper.ConditionInput[externalapi.RuleConditionInput](t, ruleConditionOfEveryLeaf)),
	}

	ruled, err := c.RulesCreate(t.Context(), form, externalapi.RulesCreateParams{})

	require.NoError(t, err)
	draft, ok := ruled.Response.Draft.Get()
	require.True(t, ok)
	answered := testhelper.JSONOf(t, &draft.Condition)
	assert.JSONEq(t, ruleConditionOfEveryLeaf, answered)
	kept := storedDraftRuleCondition(t, env, testhelper.Key(ruled.Response.ID))
	assert.JSONEq(t, ruleConditionOfEveryLeaf, kept)
}

func TestExternalRulesUpdateTakesAConditionOfEveryLeaf(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	params := externalapi.RulesUpdateParams{RuleID: entityIDString(fixtures.RuleTagClickedID), IfMatch: testhelper.ETag(1)}
	form := &externalapi.UpdateRuleInput{Condition: externalapi.NewOptRuleConditionInput(
		testhelper.ConditionInput[externalapi.RuleConditionInput](t, ruleConditionOfEveryLeaf))}

	updated, err := c.RulesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	draft, ok := updated.Response.Draft.Get()
	require.True(t, ok)
	answered := testhelper.JSONOf(t, &draft.Condition)
	assert.JSONEq(t, ruleConditionOfEveryLeaf, answered)
	kept := storedDraftRuleCondition(t, env, fixtures.RuleTagClickedID)
	assert.JSONEq(t, ruleConditionOfEveryLeaf, kept)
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
			`{"kind":"event","selection":{"kind":"customer","action":"order.created"},"operator":"atLeast","times":1,"filter":{"kind":"group","combinator":"and","entries":[{"kind":"property","of":{"kind":"awaited","name":"purchase"},"key":"total","test":{"kind":"number","operator":"gt","value":100}}]}}`,
			"/condition/entries/1/entries/1/filter/entries/0/of",
		},
		{
			"a property test of an HTTP step's response in a Segment",
			`{"kind":"property","of":{"kind":"http","name":"coupon"},"key":"code","test":{"kind":"text","operator":"eq","value":"X1"}}`,
			"/condition/entries/1/entries/1",
		},
		{
			"a property test of an HTTP step's response in an Event filter",
			`{"kind":"event","selection":{"kind":"customer","action":"order.created"},"operator":"atLeast","times":1,"filter":{"kind":"group","combinator":"and","entries":[{"kind":"property","of":{"kind":"http","name":"coupon"},"key":"code","test":{"kind":"text","operator":"eq","value":"X1"}}]}}`,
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
