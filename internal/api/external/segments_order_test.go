package external_test

import (
	"net/http"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/ent/segment"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

const segmentRepeatBuyer = `{"kind":"order","test":{"measure":"count","operator":"atLeast","times":2}}`

// A Segment of the order test (ADR 0162) counts the Orders the shop sent: Rex's two make him a
// repeat buyer, Pat's one does not.
func TestExternalSegmentsPreviewOnTheNumberOfOrdersCountsTheRepeatBuyers(t *testing.T) {
	for name, tc := range map[string]struct {
		email string
		count int32
	}{
		"two Orders": {fixtures.ContactRebuyRexEmail, 1},
		"one Order":  {fixtures.ContactRebuyPatEmail, 0},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RebuyID, apitokens.ScopeContactsRead, apitokens.ScopeSegmentsRead))
			form := &externalapi.PreviewSegmentInput{Condition: externalapi.NewOptSegmentConditionInput(
				testhelper.ConditionInput[externalapi.SegmentConditionInput](t, testhelper.GroupOf(t, conditiontree.And, emailIs(t, tc.email), segmentRepeatBuyer)))}

			preview, err := c.SegmentsPreview(t.Context(), form)

			require.NoError(t, err)
			assert.Equal(t, tc.count, preview.Count)
		})
	}
}

// orderCompleted is an Order Completed Event of the customer with the email, under the Order id.
func orderCompleted(email, id string) externalapi.EventInput {
	return externalapi.EventInput{
		SubjectID: externalapi.NewOptNilString(id),
		Email:     externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)),
		Action:    "Order Completed",
		Properties: externalapi.NewOptNilJSONObject(externalapi.JSONObject{
			"order_id": jx.Raw(testhelper.JSONString(id)), "total": jx.Raw(`10`), "currency": jx.Raw(`"USD"`),
		}),
	}
}

// A Rule on Order Completed that asks for at least 2 Orders tags the Contact on their second Order,
// not on their first: the Rule runs after the Order that fired it is recorded (ADR 0235). The other
// Rule of the Workspace, on every Order, shows the Rules ran.
func TestExternalARuleOnOrderCompletedWithTwoOrdersTagsOnlyFromTheSecond(t *testing.T) {
	for name, tc := range map[string]struct {
		contactID int64
		email     string
		tags      []string
	}{
		"the first Order":  {fixtures.ContactRebuyZedID, fixtures.ContactRebuyZedEmail, []string{"ordered"}},
		"the second Order": {fixtures.ContactRebuyPatID, fixtures.ContactRebuyPatEmail, []string{"buyer", "ordered", "repeat-buyer"}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			shop := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RebuyID, apitokens.ScopeEventsWrite))

			// test writes: the Order the shop sends is what fires the Rules
			err := testhelper.RecordEvents(t.Context(), shop, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{orderCompleted(tc.email, "NEW-1")}})

			require.NoError(t, err)
			env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{}, jobs.EvaluateRulesArgs{}, rules.ActionsArgs{})
			tags := contactTagNames(t, env, tc.contactID)
			assert.ElementsMatch(t, tc.tags, tags)
		})
	}
}

// A Rule on Order Completed still fires once for each Event and records its Firing, though its job
// waits for the orders job (ADR 0235): the same Event's jobs run again without a second Firing.
func TestExternalARuleOnOrderCompletedFiresOnceForEachEventAndRecordsItsFiring(t *testing.T) {
	env := testhelper.Setup(t)
	shop := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RebuyID, apitokens.ScopeEventsWrite))
	form := &externalapi.RecordEventsInput{Events: []externalapi.EventInput{
		orderCompleted(fixtures.ContactRebuyZedEmail, "F-1"), orderCompleted(fixtures.ContactRebuyPatEmail, "F-2"),
	}}

	// test writes: the Orders the shop sends are what fire the Rule
	err := testhelper.RecordEvents(t.Context(), shop, form)

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{}, jobs.EvaluateRulesArgs{}, rules.ActionsArgs{})
	sent := lo.FilterMap(env.StoredEvents(t, "Order Completed"), func(row *ent.Event, _ int) (string, bool) { return lo.FromPtr(row.SourceID), row.SourceID != nil })
	first := env.Unscoped.RuleFiring.Query().Where(rulefiring.RuleID(fixtures.RuleEveryOrderID)).Order(ent.Asc(rulefiring.FieldID)).AllX(t.Context())
	firedFirst := lo.Map(first, func(row *ent.RuleFiring, _ int) string { return row.SourceID })
	require.ElementsMatch(t, sent, firedFirst)

	env.RetryJobs(t, jobs.OrderEventArgs{}, jobs.EvaluateRulesArgs{})
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{}, jobs.EvaluateRulesArgs{}, rules.ActionsArgs{})
	firings, err := env.Unscoped.RuleFiring.Query().Where(rulefiring.RuleID(fixtures.RuleEveryOrderID)).All(t.Context())
	require.NoError(t, err)
	bySource := lo.Map(firings, func(row *ent.RuleFiring, _ int) string { return row.SourceID })
	assert.ElementsMatch(t, firedFirst, bySource)
	of := lo.Map(firings, func(row *ent.RuleFiring, _ int) int64 { return row.ContactID })
	assert.ElementsMatch(t, []int64{fixtures.ContactRebuyZedID, fixtures.ContactRebuyPatID}, of)
}

// revenueLeaf is the revenue measure of the order test over the last 30 days.
func revenueLeaf(t *testing.T, amount, currency string) string {
	t.Helper()
	return testhelper.JSONOf(t, &externalapi.OrderLeafInput{
		Kind: externalapi.OrderLeafInputKindOrder,
		Test: externalapi.OrderTestInput{OneOf: externalapi.NewOrderRevenueTestInputOrderTestInputSum(externalapi.OrderRevenueTestInput{
			Measure: externalapi.OrderRevenueTestInputMeasureRevenue, Operator: externalapi.EventCountOperatorAtLeast,
			Amount: amount, Currency: externalapi.CurrencyCode(currency), WithinDays: externalapi.NewOptInt32(30),
		})},
	})
}

// The revenue measure through /api (ADR 0162): the buyer's 10 USD Order meets a bound of 10 in its
// own currency alone.
func TestExternalSegmentsPreviewOnRevenueCountsTheBuyersInTheCurrency(t *testing.T) {
	for name, tc := range map[string]struct {
		currency string
		count    int32
	}{
		"the currency of the Order": {"USD", 1},
		"another currency":          {"EUR", 0},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SegRevenueID, apitokens.ScopeContactsRead, apitokens.ScopeSegmentsRead))
			form := &externalapi.PreviewSegmentInput{Condition: externalapi.NewOptSegmentConditionInput(
				testhelper.ConditionInput[externalapi.SegmentConditionInput](t, testhelper.GroupOf(t, conditiontree.And, revenueLeaf(t, "10.00", tc.currency))))}

			preview, err := c.SegmentsPreview(t.Context(), form)

			require.NoError(t, err)
			assert.Equal(t, tc.count, preview.Count)
		})
	}
}

// A save with a revenue bound without a currency, a negative one or a malformed currency is refused.
func TestExternalSegmentsCreateRefusesABadRevenueBound(t *testing.T) {
	for name, tc := range map[string]struct{ amount, currency string }{
		"no currency":           {"10.00", ""},
		"a negative amount":     {"-1", "USD"},
		"a lower case currency": {"10.00", "usd"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SegRevenueID, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite))
			form := &externalapi.CreateSegmentInput{
				Name:      "Refused",
				Condition: testhelper.ConditionInput[externalapi.SegmentConditionInput](t, testhelper.GroupOf(t, conditiontree.And, revenueLeaf(t, tc.amount, tc.currency))),
			}

			_, err := c.SegmentsCreate(t.Context(), form, externalapi.SegmentsCreateParams{})

			testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			kept, err := env.Unscoped.Segment.Query().Where(segment.WorkspaceID(fixtures.SegRevenueID), segment.Name("Refused")).Exist(t.Context())
			require.NoError(t, err)
			assert.False(t, kept)
		})
	}
}
