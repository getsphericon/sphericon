package site_test

import (
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// externalFact is an order Event of Alice as the external API takes it, under the client's id for it.
func externalFact(id, action string, props map[string]string) externalapi.EventInput {
	in := orderInput("alice", action, props)
	in.ClientEventID = externalapi.NewOptNilClientEventID(externalapi.ClientEventID(id))
	return in
}

// eventStatuses are what became of the Events of a batch, in its order.
func eventStatuses(batch *externalapi.RecordEventsResult) []externalapi.EventResultStatus {
	return lo.Map(batch.Results, func(r externalapi.EventResult, _ int) externalapi.EventResultStatus { return r.Status })
}

// refundIn is the properties of a refund the source names, in the currency when it says one.
func refundIn(orderID, total, currency string, refundID any) map[string]any {
	props := map[string]any{"order_id": orderID, "total": json.Number(total), "refund_id": refundID}
	if currency != "" {
		props["currency"] = currency
	}
	return props
}

// soldBy is props as the store of the system storefront reports them.
func soldBy(store string, props map[string]any) map[string]any {
	return lo.Assign(props, map[string]any{"order_system": "storefront", "order_store": store})
}

// The order Events of the days before today, each worked before the next, count each fact of an Order once: however its
// source writes the refund's id and whatever client id the retry has.
func TestARetriedFactOfAnOrderCountsOnce(t *testing.T) {
	alpine := orderFact("first-store", noonDaysAgo(2), "Order Completed", soldBy("alpine", orderIn("42", "35", "USD")))
	coast := orderFact("second-store", noonDaysAgo(2), "Order Completed", soldBy("coast", orderIn("42", "55", "USD")))
	reconnected := alpine
	reconnected.ClientEventID = "after-reconnection"
	for name, tc := range map[string]struct {
		facts  []eventrecording.Input
		total  siteapi.MoneyAmount
		orders int32
	}{
		"a named refund before and after its purchase": {[]eventrecording.Input{
			orderFact("early", noonDaysAgo(1), "Order Refunded", refundIn("checkout", "2.50", "", json.Number("12.0"))),
			orderFact("refund-alias", noonDaysAgo(1), "Order Refunded", refundIn("checkout", "25e-1", "", "12")),
			orderFact("purchase", noonDaysAgo(2), "Order Completed", orderIn("checkout", "35", "USD")),
			orderFact("refund-alias", noonDaysAgo(1), "Order Refunded", refundIn("checkout", "2.5", "USD", json.Number("12"))),
		}, "32.50", 1},
		"one number in two stores": {[]eventrecording.Input{alpine, coast, reconnected}, "90.00", 2},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			buyers := newOrderFeed(t, env, fixtures.ShopfrontID)
			for _, in := range tc.facts {
				buyers.record(in)
			}
			sam := env.SiteActor(t, fixtures.ShopfrontMemberSamEmail)
			params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.ShopfrontID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)}

			revenue, err := sam.SiteAnalyticsRevenue(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.total, revenue.Current.Total)
			assert.Equal(t, tc.orders, revenue.Current.Orders)
		})
	}
}

// An Event of the external API that is refused binds nothing, and the Events of its request that were accepted stay:
// each is its own unit. The API took Acme's ordinary Event with client event id "ordinary" (fixtures/event_receipts.yml).
func TestARefusedEventOfABatchKeepsTheAcceptedOnes(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	purchase := externalFact("purchase", "Order Completed", orderProps("checkout", "35"))
	alias := externalFact("ordinary", "Order Completed", orderProps("checkout", "35"))
	form := &externalapi.RecordEventsInput{Events: []externalapi.EventInput{purchase, alias}}

	// test writes: the intake is the operation under test.
	batch, err := api.EventsCreate(t.Context(), form, externalapi.EventsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, []externalapi.EventResultStatus{externalapi.EventResultStatusAccepted, externalapi.EventResultStatusFailed}, eventStatuses(batch))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	kept := scoped.New(env.DB, fixtures.AcmeID).Order().Query().Where(order.OrderID("checkout")).OnlyX(t.Context())
	movements := movementsOf(t, env, kept)
	assert.Equal(t, []string{"completed 35.00 USD"}, movements)
}

// The last Event of each sequence is sent to the external API and refused for what is accepted of its Order. An accepted
// completion establishes the currency while its worker is still to run.
func TestAnEventThatDisagreesWithItsOrderIsRefused(t *testing.T) {
	purchase := orderFact("purchase", noonDaysAgo(1), "Order Completed", orderIn("checkout", "35", "USD"))
	yen := orderFact("purchase", noonDaysAgo(1), "Order Completed", orderIn("checkout", "35", "JPY"))
	early := orderFact("early", noonDaysAgo(2), "Order Refunded", refundIn("checkout", "2.50", "", "12"))
	for name, tc := range map[string]struct {
		accepted []eventrecording.Input
		sent     externalapi.EventInput
		named    string
	}{
		"a refund in another currency": {
			[]eventrecording.Input{purchase}, externalFact("refund", "Order Refunded", orderProps("checkout", "5", "currency", `"EUR"`)), "USD",
		},
		"a new refund finer than the currency": {
			[]eventrecording.Input{early, yen}, externalFact("refund", "Order Refunded", map[string]string{"order_id": `"checkout"`, "total": "1.25"}), "JPY",
		},
		"another amount of the named refund": {
			[]eventrecording.Input{early}, externalFact("refund", "Order Refunded", map[string]string{"order_id": `"checkout"`, "total": "2.55", "refund_id": "12"}),
			"its action, order, amount or refund differs",
		},
		"another kind of Event under the id of the purchase": {
			[]eventrecording.Input{purchase}, externalFact("purchase", "page_view", nil), "conflicts with an accepted financial identity",
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			buyers := newOrderFeed(t, env, fixtures.ShopfrontID)
			for _, in := range tc.accepted {
				buyers.accept(in)
			}
			api := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ShopfrontID, apitokens.ScopeEventsWrite))
			form := &externalapi.RecordEventsInput{Events: []externalapi.EventInput{tc.sent}}
			queued := env.QueuedEnvelopes(t)

			// test writes: the intake is the operation under test.
			batch, err := api.EventsCreate(t.Context(), form, externalapi.EventsCreateParams{})

			require.NoError(t, err)
			require.Equal(t, []externalapi.EventResultStatus{externalapi.EventResultStatusFailed}, eventStatuses(batch))
			assert.Contains(t, batch.Results[0].Error.Value.Detail.Or(""), tc.named)
			published := env.QueuedEnvelopes(t)
			assert.Equal(t, queued, published, "the refused Event is not published")
		})
	}
}

// A refund accepted before the currency of its Order was known keeps the precision it came with: its retry is no new refund,
// which yen would refuse.
func TestARetryOfAnEarlyRefundKeepsItsAcceptedPrecision(t *testing.T) {
	env := testhelper.Setup(t)
	buyers := newOrderFeed(t, env, fixtures.ShopfrontID)
	buyers.record(orderFact("first-refund", noonDaysAgo(1), "Order Refunded", refundIn("early-yen", "1.25", "", "early")))
	buyers.record(orderFact("purchase", noonDaysAgo(2), "Order Completed", orderIn("early-yen", "35", "JPY")))
	api := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ShopfrontID, apitokens.ScopeEventsWrite))
	retry := externalFact("retry", "Order Refunded", map[string]string{"order_id": `"early-yen"`, "refund_id": `"early"`, "total": "1.25"})
	form := &externalapi.RecordEventsInput{Events: []externalapi.EventInput{retry}}

	// test writes: the intake is the operation under test.
	batch, err := api.EventsCreate(t.Context(), form, externalapi.EventsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, []externalapi.EventResultStatus{externalapi.EventResultStatusAccepted}, eventStatuses(batch))
}

func TestARefundRefusedForItsCurrencyIsCorrectedUnderTheSameIdentity(t *testing.T) {
	env := testhelper.Setup(t)
	buyers := newOrderFeed(t, env, fixtures.ShopfrontID)
	buyers.record(orderFact("purchase", noonDaysAgo(1), "Order Completed", orderIn("checkout", "35", "USD")))
	refused := orderFact("refund-event", noonDaysAgo(1), "Order Refunded", refundIn("checkout", "5", "EUR", "return"))
	// test writes: a sequence under test, the refusal whose identities the corrected refund takes
	err := testhelper.Module[*eventrecording.Module](env).Record(t.Context(), scoped.New(env.DB, fixtures.ShopfrontID), []eventrecording.Input{refused})
	require.ErrorContains(t, err, "currency EUR differs from the Order's currency USD")
	api := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ShopfrontID, apitokens.ScopeEventsWrite))
	corrected := externalFact("refund-event", "Order Refunded", orderProps("checkout", "5", "refund_id", `"return"`))
	form := &externalapi.RecordEventsInput{Events: []externalapi.EventInput{corrected}}

	// test writes: the intake is the operation under test.
	batch, err := api.EventsCreate(t.Context(), form, externalapi.EventsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, []externalapi.EventResultStatus{externalapi.EventResultStatusAccepted}, eventStatuses(batch))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	kept := scoped.New(env.DB, fixtures.ShopfrontID).Order().Query().Where(order.OrderID("checkout")).OnlyX(t.Context())
	movements := movementsOf(t, env, kept)
	assert.Equal(t, []string{"completed 35.00 USD", "refunded -5.00 USD"}, movements)
}

// Takings Feeds counts its store alpine by the store's own reports and its store coast by the forwarded copy, which comes
// through an Event source.
func TestRevenueUsesTheSelectedFeedOfEachStore(t *testing.T) {
	refund := func(total string) map[string]any { return refundIn("42", total, "USD", "return") }
	forwarded := func(in eventrecording.Input) eventrecording.Input {
		in.Door = &eventrecording.Door{Namespace: "event-source-input-4100000"}
		return in
	}
	alpine := []eventrecording.Input{
		forwarded(orderFact("forwarded-first", noonDaysAgo(2), "Order Completed", soldBy("alpine", orderIn("42", "100", "USD")))),
		orderFact("direct-alpine", noonDaysAgo(2), "Order Completed", soldBy("alpine", orderIn("42", "35", "USD"))),
		forwarded(orderFact("forwarded-refund", noonDaysAgo(1), "Order Refunded", soldBy("alpine", refund("20")))),
		orderFact("direct-refund", noonDaysAgo(1), "Order Refunded", soldBy("alpine", refund("5"))),
	}
	coast := []eventrecording.Input{
		orderFact("direct-coast", noonDaysAgo(2), "Order Completed", soldBy("coast", orderIn("42", "65", "USD"))),
		forwarded(orderFact("coast-refund", noonDaysAgo(1), "Order Refunded", soldBy("coast", refund("3")))),
		forwarded(orderFact("coast-completion", noonDaysAgo(2), "Order Completed", soldBy("coast", orderIn("42", "55", "USD")))),
	}
	// An Order that names no store, under the same number.
	storeless := orderFact("storeless", noonDaysAgo(2), "Order Completed", orderIn("42", "7", "USD"))
	for name, tc := range map[string]struct {
		facts  []eventrecording.Input
		total  siteapi.MoneyAmount
		orders int32
	}{
		"its own reports":         {alpine, "30.00", 1},
		"the forwarded copy":      {coast, "52.00", 1},
		"both, and no store said": {append(append([]eventrecording.Input{storeless}, alpine...), coast...), "89.00", 3},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			buyers := newOrderFeed(t, env, fixtures.TakingsFeedsID)
			for _, in := range tc.facts {
				buyers.record(in)
			}
			wanda := env.SiteActor(t, fixtures.TakingsOwnerWandaEmail)
			params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.TakingsFeedsID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)}

			revenue, err := wanda.SiteAnalyticsRevenue(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.total, revenue.Current.Total)
			assert.Equal(t, tc.orders, revenue.Current.Orders)
		})
	}
}
