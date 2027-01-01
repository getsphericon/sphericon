package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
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

// A Segment's Condition is stored as sent and read back in the same shape.
func TestSiteSegmentsCreateAnswersTheConditionAsSent(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewSegmentForm(t, gofakeit.New(1))
	form.Condition = testhelper.ConditionInput[siteapi.SegmentConditionInput](t, segmentConditionOfEveryLeaf)

	created, err := john.SiteSegmentsCreate(t.Context(), form, params)

	require.NoError(t, err)
	condition := testhelper.JSONOf(t, &created.Condition)
	assert.JSONEq(t, segmentConditionOfEveryLeaf, condition)
}

func TestSiteSegmentsUpdateAnswersTheConditionAsSent(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentProPlanID)}
	form := fakeSegmentForm(t, gofakeit.New(1))
	form.Condition = siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, segmentConditionOfEveryLeaf))

	updated, err := john.SiteSegmentsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	condition := testhelper.JSONOf(t, &updated.Condition)
	assert.JSONEq(t, segmentConditionOfEveryLeaf, condition)
}

// Fixtures: the Segment "Every leaf" of Forkton holds the Condition.
func TestSiteSegmentsGetReadsTheConditionAsSent(t *testing.T) {
	env := testhelper.Setup(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteSegmentsGetParams{WorkspaceID: eid(fixtures.ForktonID), SegmentID: eid(fixtures.SegmentForktonEveryLeafID)}

	segment, err := fern.SiteSegmentsGet(t.Context(), params)

	require.NoError(t, err)
	condition := testhelper.JSONOf(t, &segment.Condition)
	assert.JSONEq(t, segmentConditionOfEveryLeaf, condition)
}

// A Rule's Condition is stored as sent and read back in the same shape, in its draft version.
func TestSiteRulesCreateAnswersTheConditionAsSent(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteRulesCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewRuleForm(gofakeit.New(1))
	form.Condition = siteapi.NewOptRuleConditionInput(testhelper.ConditionInput[siteapi.RuleConditionInput](t, ruleConditionOfEveryLeaf))

	created, err := john.SiteRulesCreate(t.Context(), form, params)

	require.NoError(t, err)
	condition := testhelper.JSONOf(t, &created.Draft.Value.Condition)
	assert.JSONEq(t, ruleConditionOfEveryLeaf, condition)
}

func TestSiteRulesUpdateAnswersTheConditionAsSent(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteRulesUpdateParams{WorkspaceID: eid(fixtures.AcmeID), RuleID: eid(fixtures.RuleInactiveID)}
	form := fakeRuleForm(gofakeit.New(1))
	form.Condition = testhelper.ConditionInput[siteapi.RuleConditionInput](t, ruleConditionOfEveryLeaf)

	updated, err := john.SiteRulesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	condition := testhelper.JSONOf(t, &updated.Draft.Value.Condition)
	assert.JSONEq(t, ruleConditionOfEveryLeaf, condition)
}

// Fixtures: the draft of the Rule "Every leaf" of Forkton holds the Condition.
func TestSiteRulesGetReadsTheConditionAsSent(t *testing.T) {
	env := testhelper.Setup(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteRulesGetParams{WorkspaceID: eid(fixtures.ForktonID), RuleID: eid(fixtures.RuleForktonEveryLeafID)}

	rule, err := fern.SiteRulesGet(t.Context(), params)

	require.NoError(t, err)
	condition := testhelper.JSONOf(t, &rule.Draft.Value.Condition)
	assert.JSONEq(t, ruleConditionOfEveryLeaf, condition)
}

// A leaf a place does not admit, or a test a leaf does not take, has no value in the place's type:
// the schema refuses it with a 400 that names its path, however deep it sits (ADR 0181).
func TestSiteConditionRefusesWhatItsPlaceDoesNotAdmitByItsPath(t *testing.T) {
	for _, tc := range []struct {
		name, leaf, path string
	}{
		{
			"a property test of the triggering Event in a Segment",
			`{"kind":"property","of":{"kind":"trigger"},"key":"url","test":{"kind":"text","operator":"eq","value":"x"}}`,
			"condition.entries[1].entries[1]",
		},
		{
			"a property test of the awaited Event in a Segment",
			`{"kind":"property","of":{"kind":"awaited","name":"purchase"},"key":"total","test":{"kind":"number","operator":"gt","value":100}}`,
			"condition.entries[1].entries[1]",
		},
		{
			"a property test of the awaited Event in an Event filter",
			`{"kind":"event","selection":{"kind":"customer","action":"order.created"},"operator":"atLeast","times":1,"filter":{"kind":"group","combinator":"and","entries":[
				{"kind":"property","of":{"kind":"awaited","name":"purchase"},"key":"total","test":{"kind":"number","operator":"gt","value":100}}]}}`,
			"condition.entries[1].entries[1].filter.entries[0].of",
		},
		{
			"a test of an Enrollment's own message in a Segment",
			`{"kind":"stepMessage","step":"5a0f6d2e-8b1c-4e3a-9f7d-000000000002","engagement":"opened"}`,
			"condition.entries[1].entries[1]",
		},
		{
			"a text operator on a number test",
			`{"kind":"customField","key":"courses_completed","test":{"kind":"number","operator":"contains","value":1}}`,
			"condition.entries[1].entries[1].test.operator",
		},
		{
			"an instant where a moment test takes a day",
			`{"kind":"birthday","test":{"kind":"moment","operator":"before","day":"2000-01-02T03:04:05Z"}}`,
			"condition.entries[1].entries[1].test.day",
		},
		{
			"an unknown attribute",
			`{"kind":"attribute","attribute":"password","test":{"kind":"text","operator":"eq","value":"x"}}`,
			"condition.entries[1].entries[1].attribute",
		},
		{
			"a number test on an attribute",
			`{"kind":"attribute","attribute":"email","test":{"kind":"number","operator":"gt","value":1}}`,
			"condition.entries[1].entries[1].test",
		},
		{
			"a consent of a Channel that takes none",
			`{"kind":"engagementTracking","channel":"push","test":{"kind":"presence","operator":"set"}}`,
			"condition.entries[1].entries[1].channel",
		},
		{
			"a number test on a consent",
			`{"kind":"engagementTracking","channel":"email","test":{"kind":"number","operator":"gt","value":1}}`,
			"condition.entries[1].entries[1].test",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			misplaced := siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
				body["condition"] = testhelper.NestedCondition(t, tc.leaf)
			}))
			john := env.SiteActorVia(t, fixtures.OwnerJohnEmail, misplaced)
			params := siteapi.SiteSegmentsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewSegmentForm(t, gofakeit.New(1))

			_, err := john.SiteSegmentsCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{tc.path}, lo.Keys(map[string]string(refused.Fields)))
		})
	}
}

// A Rule's Condition admits neither the test of an Enrollment's own message (ADR 0122) nor a test of
// the Event a Wait for event arrived on (ADR 0136), an Automation's alone: the schema refuses each
// with a 400 that names its path.
func TestSiteRuleConditionRefusesWhatOnlyAnAutomationAdmitsByItsPath(t *testing.T) {
	for _, tc := range []struct {
		name, leaf, path string
	}{
		{
			"a test of an Enrollment's own message",
			`{"kind":"stepMessage","step":"5a0f6d2e-8b1c-4e3a-9f7d-000000000002","engagement":"clicked"}`,
			"condition.entries[1].entries[1]",
		},
		{
			"a property test of the awaited Event",
			`{"kind":"property","of":{"kind":"awaited","name":"purchase"},"key":"total","test":{"kind":"number","operator":"gt","value":100}}`,
			"condition.entries[1].entries[1].of",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			misplaced := siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
				body["condition"] = testhelper.NestedCondition(t, tc.leaf)
			}))
			john := env.SiteActorVia(t, fixtures.OwnerJohnEmail, misplaced)
			params := siteapi.SiteRulesCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewRuleForm(gofakeit.New(1))
			form.Condition = siteapi.NewOptRuleConditionInput(testhelper.ConditionInput[siteapi.RuleConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`))

			_, err := john.SiteRulesCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{tc.path}, lo.Keys(map[string]string(refused.Fields)))
		})
	}
}

// Every attribute the contract lists is one a Condition tests: none is refused.
func TestSiteConditionTestsEveryContactAttribute(t *testing.T) {
	for _, attribute := range siteapi.ContactAttribute("").AllValues() {
		t.Run(string(attribute), func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := &siteapi.SitePreviewSegmentInput{
				Condition: siteapi.NewOptSegmentConditionInput(oneLeaf(t, testhelper.JSONOf(t, &siteapi.AttributeLeafInput{
					Kind: siteapi.AttributeLeafInputKindAttribute, Attribute: attribute,
					Test: siteapi.AttributeTestInput{OneOf: siteapi.NewPresenceTestInputAttributeTestInputSum(siteapi.PresenceTestInput{
						Kind: siteapi.PresenceTestInputKindPresence, Operator: siteapi.PresenceOperatorSet,
					})},
				}))),
			}

			_, err := john.SiteSegmentsPreview(t.Context(), form, params)

			require.NoError(t, err)
		})
	}
}
