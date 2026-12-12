package external_test

import (
	"net/http"
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Segment of the order test (ADR 0162) created through /api lists the Contacts with the Orders
// the shop sent: Alice's second Order makes her a repeat buyer.
func TestASegmentOnTheNumberOfOrdersListsTheRepeatBuyers(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite, apitokens.ScopeEventsWrite)
	const repeat = `{"kind":"order","test":{"measure":"count","operator":"atLeast","times":2}}`
	before := segmentMembers(t, env, c, "Repeat before", repeat)

	err := testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{{
		SubjectId: "alice",
		Email:     externalapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail),
		Action:    "Order Completed",
		Properties: externalapi.NewOptNilJsonObject(externalapi.JsonObject{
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
	err := testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{{
		SubjectId: "bob",
		Email:     externalapi.NewOptNilEmailAddress(fixtures.ContactBobEmail),
		Action:    "Order Completed",
		Properties: externalapi.NewOptNilJsonObject(externalapi.JsonObject{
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
		TriggerEvents: []string{"Order Completed"},
		Condition: externalapi.NewOptRuleConditionInput(testhelper.ConditionInput[externalapi.RuleConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"order","test":{"measure":"count","operator":"atLeast","times":2}}]}`)),
		Actions: []externalapi.RuleActionInput{{Type: externalapi.RuleActionTypeApplyTag, Tag: externalapi.NewOptString("repeat-buyer")}},
	}, externalapi.RulesCreateParams{})
	require.NoError(t, err)
	_, err = publisher.RulesPublish(t.Context(), externalapi.RulesPublishParams{ID: rule.Response.ID, IfMatch: testhelper.ETag(env.RuleRevision(t.Context(), t, testhelper.Key(rule.Response.ID)))})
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

// The revenue measure through /api (ADR 0162): Bob's 10 USD Order makes a bound of 1000 cents met,
// and a save with a revenue bound without a currency, a negative one or a malformed currency is
// refused.
func TestASegmentOnRevenueInACurrencyListsItsBuyersAndASaveRefusesABadBound(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite, apitokens.ScopeEventsWrite)
	revenue := func(amount, currency string) string {
		return `{"kind":"order","test":{"measure":"revenue","operator":"atLeast","amount":` + amount + currency + `,"withinDays":30}}`
	}
	bobOrders(t, c, "B-9")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	usd := segmentMembers(t, env, c, "USD buyers", revenue("1000", `,"currency":"USD"`))
	eur := segmentMembers(t, env, c, "EUR buyers", revenue("1000", `,"currency":"EUR"`))
	refused := func(leaf string) error {
		_, err := c.SegmentsCreate(t.Context(), &externalapi.CreateSegmentInput{
			Name:      "Refused",
			Condition: testhelper.ConditionInput[externalapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[`+leaf+`]}`),
		}, externalapi.SegmentsCreateParams{})
		return err
	}

	assert.Equal(t, []string{fixtures.ContactBobEmail}, usd)
	assert.Empty(t, eur)
	testhelper.ExternalRefusal(t, refused(revenue("1000", `,"currency":""`)), http.StatusBadRequest)
	testhelper.ExternalRefusal(t, refused(revenue("-1", `,"currency":"USD"`)), http.StatusBadRequest)
	testhelper.ExternalRefusal(t, refused(revenue("1000", `,"currency":"usd"`)), http.StatusBadRequest)
}
