package external_test

import (
	"net/http"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// A Segment of the order test (ADR 0162) created through /api lists the Contacts with the Orders
// the shop sent: Alice's second Order makes her a repeat buyer.
func TestASegmentOnTheNumberOfOrdersListsTheRepeatBuyers(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite, apitokens.ScopeEventsWrite)
	const repeat = `{"kind":"order","test":{"measure":"count","operator":"atLeast","times":2}}`
	before := segmentMembers(t, env, c, "Repeat before", repeat)

	// test writes: the Order is what the repeat-buyer Segment is listed over: the before and after of the second Order
	err := testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{{
		SubjectID: externalapi.NewOptNilString("alice"),
		Email:     externalapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail),
		Action:    "Order Completed",
		Properties: externalapi.NewOptNilJSONObject(externalapi.JSONObject{
			"order_id": jx.Raw(`"E-1"`), "total": jx.Raw(`10`), "currency": jx.Raw(`"USD"`),
		}),
	}}})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	after := segmentMembers(t, env, c, "Repeat after", repeat)

	assert.Empty(t, before, "Alice has one Order from the fixtures")
	assert.Equal(t, []string{fixtures.ContactAliceEmail}, after)
}

// bobOrders sends an Order Completed of Bob.
func bobOrders(t *testing.T, c *externalapi.Client, id string) {
	t.Helper()
	// test writes: callers assert the Firings of the Rule and the Tag it applies after the Order that fired it
	err := testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{{
		SubjectID: externalapi.NewOptNilString("bob"),
		Email:     externalapi.NewOptNilEmailAddress(fixtures.ContactBobEmail),
		Action:    "Order Completed",
		Properties: externalapi.NewOptNilJSONObject(externalapi.JSONObject{
			"order_id": jx.Raw(`"` + id + `"`), "total": jx.Raw(`10`), "currency": jx.Raw(`"USD"`),
		}),
	}}})
	require.NoError(t, err)
}

// A Rule on Order Completed that asks for at least 2 Orders tags the Contact on their second Order,
// not on their first: the Rule runs after the Order that fired it is recorded (ADR 0235).
func TestARuleOnOrderCompletedWithTwoOrdersTagsTheContactOnTheSecond(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	publisher := env.ExternalScoped(t, apitokens.ScopeAutomationsPublish)
	shop := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	rule, err := author.RulesCreate(t.Context(), &externalapi.CreateRuleInput{
		Name:          "Repeat buyer",
		TriggerEvents: testhelper.RuleTriggerInputs[externalapi.RuleTriggerEventInput](t, "Order Completed"),
		Condition: externalapi.NewOptRuleConditionInput(testhelper.ConditionInput[externalapi.RuleConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"order","test":{"measure":"count","operator":"atLeast","times":2}}]}`)),
		Actions: []externalapi.RuleActionInput{applyTagAction("repeat-buyer")},
	}, externalapi.RulesCreateParams{})
	require.NoError(t, err)
	_, err = publisher.RulesPublish(t.Context(), externalapi.RulesPublishParams{RuleID: rule.Response.ID, IfMatch: testhelper.ETag(env.RuleRevision(t.Context(), t, testhelper.Key(rule.Response.ID)))})
	require.NoError(t, err)
	perform := func() {
		env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{}, jobs.EvaluateRulesArgs{}, rules.ActionsArgs{})
	}

	bobOrders(t, shop, "B-1")
	perform()
	afterFirst := siteContact(t, env, fixtures.ContactBobID).Tags
	bobOrders(t, shop, "B-2")
	perform()
	afterSecond := siteContact(t, env, fixtures.ContactBobID).Tags

	assert.NotContains(t, afterFirst, "repeat-buyer")
	assert.Contains(t, afterSecond, "repeat-buyer")
}

// A Rule on Order Completed still fires once for each Event and records its Firing, though its job now
// waits for the orders job (ADR 0235): the Firing of an Event is there when the Event's jobs ran, and
// the same Event's jobs run again without a second one.
func TestARuleOnOrderCompletedFiresOnceForEachEventAndRecordsItsFiring(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	publisher := env.ExternalScoped(t, apitokens.ScopeAutomationsPublish)
	shop := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	rule, err := author.RulesCreate(t.Context(), &externalapi.CreateRuleInput{
		Name:          "Every order",
		TriggerEvents: testhelper.RuleTriggerInputs[externalapi.RuleTriggerEventInput](t, "Order Completed"),
		Actions:       []externalapi.RuleActionInput{applyTagAction("ordered")},
	}, externalapi.RulesCreateParams{})
	require.NoError(t, err)
	_, err = publisher.RulesPublish(t.Context(), externalapi.RulesPublishParams{RuleID: rule.Response.ID, IfMatch: testhelper.ETag(env.RuleRevision(t.Context(), t, testhelper.Key(rule.Response.ID)))})
	require.NoError(t, err)
	// The Events a Rule fires on are the Order Completed Events the shop sent, each by its source id.
	sentEvents := func() []string {
		rows := env.StoredEvents(t, "Order Completed")
		sent := lo.FilterMap(rows, func(row *ent.Event, _ int) (string, bool) { return lo.FromPtr(row.SourceID), row.SourceID != nil })
		return sent
	}
	firedOn := func() []string {
		listed, err := author.RuleFiringsList(t.Context(), externalapi.RuleFiringsListParams{RuleID: rule.Response.ID})
		require.NoError(t, err)
		return lo.Map(listed.Items, func(f externalapi.RuleFiringResource, _ int) string { return f.EventSourceID })
	}

	bobOrders(t, shop, "F-1")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{}, jobs.EvaluateRulesArgs{}, rules.ActionsArgs{})
	sentOne := sentEvents()
	afterOne := firedOn()
	env.RetryJobs(t, jobs.OrderEventArgs{}, jobs.EvaluateRulesArgs{})
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{}, jobs.EvaluateRulesArgs{}, rules.ActionsArgs{})
	afterRetry := firedOn()
	bobOrders(t, shop, "F-2")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{}, jobs.EvaluateRulesArgs{}, rules.ActionsArgs{})
	sentTwo := sentEvents()
	afterTwo := firedOn()
	bobTags := siteContact(t, env, fixtures.ContactBobID).Tags

	assert.Equal(t, sentOne, afterOne, "the Event fired the Rule, and the Firing is its own")
	assert.Equal(t, sentOne, afterRetry, "the same Event fires the Rule once")
	assert.ElementsMatch(t, sentTwo, afterTwo, "a second Event is a second Firing")
	assert.Contains(t, bobTags, "ordered")
}

// The revenue measure through /api (ADR 0162): the buyer's 10 USD Order makes a bound of 10 USD met,
// and a save with a revenue bound without a currency, a negative one or a malformed currency is
// refused.
func TestASegmentOnRevenueInACurrencyListsItsBuyersAndASaveRefusesABadBound(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SegRevenueID, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite))
	revenue := func(amount, currency string) string {
		return testhelper.JSONOf(t, &externalapi.OrderLeafInput{
			Kind: externalapi.OrderLeafInputKindOrder,
			Test: externalapi.OrderTestInput{OneOf: externalapi.NewOrderRevenueTestInputOrderTestInputSum(externalapi.OrderRevenueTestInput{
				Measure: externalapi.OrderRevenueTestInputMeasureRevenue, Operator: externalapi.EventCountOperatorAtLeast,
				Amount: amount, Currency: externalapi.CurrencyCode(currency), WithinDays: externalapi.NewOptInt32(30),
			})},
		})
	}
	usd := segmentMembersIn(t, env, c, fixtures.SegRevenueOwnerEmail, fixtures.SegRevenueID, "USD buyers", revenue("10.00", "USD"))
	eur := segmentMembersIn(t, env, c, fixtures.SegRevenueOwnerEmail, fixtures.SegRevenueID, "EUR buyers", revenue("10.00", "EUR"))
	refused := func(leaf string) error {
		_, err := c.SegmentsCreate(t.Context(), &externalapi.CreateSegmentInput{
			Name:      "Refused",
			Condition: testhelper.ConditionInput[externalapi.SegmentConditionInput](t, testhelper.GroupOf(t, conditiontree.And, leaf)),
		}, externalapi.SegmentsCreateParams{})
		return err
	}

	assert.Equal(t, []string{fixtures.ContactSegRevenueBuyerEmail}, usd)
	assert.Empty(t, eur)
	testhelper.ExternalRefusal(t, refused(revenue("10.00", "")), http.StatusBadRequest)
	testhelper.ExternalRefusal(t, refused(revenue("-1", "USD")), http.StatusBadRequest)
	testhelper.ExternalRefusal(t, refused(revenue("10.00", "usd")), http.StatusBadRequest)
}
