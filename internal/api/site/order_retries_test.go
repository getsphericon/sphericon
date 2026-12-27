package site_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func externalFact(id, action string, props map[string]string) externalapi.EventInput {
	in := orderInput("alice", action, props)
	in.ClientEventID = externalapi.NewOptNilClientEventID(externalapi.ClientEventID(id))
	return in
}

func TestRacingCompletionAndItsRetriesPreserveOnePurchase(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	api := newShop(t, env).api
	create := func(in externalapi.EventInput) error {
		// test writes: the event recorded over the external API is a racing completion or retry under test
		return testhelper.RecordEvents(t.Context(), api, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{in}})
	}
	accepted := externalFact("receipt-a", "Order Completed", orderProps("checkout", "35.00"))
	accepted.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(time.Now().Add(-time.Minute)))
	errs := env.QueueBehindKey(t, postgres.WorkspaceKey("orders", fixtures.AcmeID),
		testhelper.Writer{Name: "completion", Run: func() error { return create(accepted) }},
		testhelper.Writer{Name: "retry", Run: func() error {
			return create(externalFact("alias", "Order Completed", orderProps("checkout", "35e0", "tax", "1")))
		}},
		testhelper.Writer{Name: "conflict", Run: func() error {
			return create(externalFact("conflicting", "Order Completed", orderProps("checkout", "37")))
		}},
		testhelper.Writer{Name: "event on another order", Run: func() error { return create(externalFact("receipt-a", "Order Completed", orderProps("another", "35"))) }},
	)
	require.NoError(t, errs["completion"])
	require.NoError(t, errs["retry"], "a new ID and omitted time repeat the accepted purchase")
	testhelper.ExternalRefusal(t, errs["conflict"], http.StatusBadRequest)
	testhelper.ExternalRefusal(t, errs["event on another order"], http.StatusBadRequest)
	testhelper.ExternalRefusal(t, create(externalFact("alias", "Order Refunded", orderProps("checkout", "35"))), http.StatusBadRequest)
	changedTime := accepted
	changedTime.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(time.Time(accepted.OccurredAt.Value).Add(time.Minute)))
	testhelper.ExternalRefusal(t, create(changedTime), http.StatusBadRequest)
	testhelper.ExternalRefusal(t, create(externalFact("receipt-a", "Order Completed", orderProps("checkout", "35", "currency", `"EUR"`))), http.StatusBadRequest)
	require.NoError(t, create(externalFact("receipt-b", "Order Refunded", orderProps("checkout", "5"))))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	total, _ := byDay(t, env)
	assert.EqualValues(t, "30.00", total)
}

func TestEarlyNamedRefundKeepsItsIdentityAcrossCompletionAndClientIDs(t *testing.T) {
	env, shop := setup(t)
	create := func(in externalapi.EventInput) error {
		// test writes: each refund alias is accepted or refused, and the total asserts it
		return testhelper.RecordEvents(t.Context(), shop.api, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{in}})
	}
	refund := func(amount, id string) map[string]string {
		return map[string]string{"order_id": `"checkout"`, "total": amount, "refund_id": id}
	}
	shop.send(externalFact("early", "Order Refunded", refund("2.50", "12.0")))
	require.NoError(t, create(externalFact("refund-alias", "Order Refunded", refund("25e-1", `"12"`))))
	testhelper.ExternalRefusal(t, create(externalFact("refund-alias", "Order Refunded", refund("2.55", "12"))), http.StatusBadRequest)
	shop.completed("checkout", "35", "USD")
	require.NoError(t, create(externalFact("refund-alias", "Order Refunded", orderProps("checkout", "2.5", "refund_id", "12"))))
	testhelper.ExternalRefusal(t, create(externalFact("fractional", "Order Refunded", refund("0.001", "13"))), http.StatusBadRequest)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	total, _ := byDay(t, env)
	assert.EqualValues(t, "32.50", total)
}

// An Event of /api that is refused binds nothing, and the Events of its request that were accepted
// stay: each is its own unit.
func TestARefusedEventOfABatchReleasesItsFinancialIdentitiesAndKeepsTheAcceptedOnes(t *testing.T) {
	env, shop := setup(t)
	api := shop.api
	refused := func(inputs ...externalapi.EventInput) {
		t.Helper()
		// test writes: the batch recorded over the external API is the operation under test: its refused event releases its identities
		err := testhelper.RecordEvents(t.Context(), api, &externalapi.RecordEventsInput{Events: inputs})
		testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	}
	// The external API took Acme's ordinary Event with client event id "ordinary" (fixtures/event_receipts.yml).
	original := externalFact("purchase", "Order Completed", orderProps("checkout", "35"))
	alias := externalFact("ordinary", "Order Completed", orderProps("checkout", "35"))
	// test writes: the batch with the alias is the operation under test: the refused event keeps its identity
	res, err := api.EventsCreate(t.Context(), &externalapi.RecordEventsInput{Events: []externalapi.EventInput{original, alias}}, externalapi.EventsCreateParams{})
	require.NoError(t, err)
	statuses := lo.Map(res.Results, func(r externalapi.EventResult, _ int) externalapi.EventResultStatus { return r.Status })
	require.Equal(t, []externalapi.EventResultStatus{externalapi.EventResultStatusAccepted, externalapi.EventResultStatusFailed}, statuses)
	// The refused alias bound nothing; the accepted purchase did.
	refused(externalFact("purchase", "Order Completed", orderProps("checkout", "45")))
	refused(externalFact("ordinary", "Order Updated", orderProps("checkout", "50")))
	refused(externalFact("purchase", "page_view", nil))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	total, _ := byDay(t, env)
	assert.EqualValues(t, "35.00", total)
}

func TestARetryOfAnEarlyRefundKeepsItsAcceptedPrecision(t *testing.T) {
	_, shop := setup(t)
	props := map[string]string{"order_id": `"early-yen"`, "refund_id": `"early"`, "total": "1.25"}
	shop.send(externalFact("first-refund", "Order Refunded", props))
	shop.completed("early-yen", "35", "JPY")
	retry := externalFact("retry", "Order Refunded", props)
	// test writes: the retry recorded over the external API is the operation under test
	err := testhelper.RecordEvents(t.Context(), shop.api, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{retry}})
	require.NoError(t, err)
	newRefund := externalFact("new-refund", "Order Refunded", map[string]string{"order_id": `"early-yen"`, "total": "1.25"})
	// test writes: a new refund is refused naming the Order's JPY
	err = testhelper.RecordEvents(t.Context(), shop.api, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{newRefund}})
	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "JPY")
}

func TestRefundInAnotherCurrencyCanBeCorrectedUnderTheSameIdentity(t *testing.T) {
	env, shop := setup(t)
	shop.completed("checkout", "35", "USD")
	// The accepted completion already establishes USD while its projection is still queued.
	refund := externalFact("refund-event", "Order Refunded", orderProps("checkout", "5", "refund_id", `"return"`, "currency", `"EUR"`))
	// test writes: the refund recorded over the external API is the operation under test
	err := testhelper.RecordEvents(t.Context(), shop.api, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{refund}})
	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "USD")

	refund.Properties.Value["currency"] = jx.Raw(`"USD"`)
	shop.send(refund)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	total, _ := byDay(t, env)
	assert.EqualValues(t, "30.00", total)
}

func TestTwoStoresCanReportTheSameOrderNumber(t *testing.T) {
	env, shop := setup(t)
	a := orderProps("42", "35", "order_system", `"storefront"`, "order_store", `"alpine"`)
	b := orderProps("42", "55", "order_system", `"storefront"`, "order_store", `"coast"`)
	shop.send(externalFact("first-store", "Order Completed", a))
	shop.send(externalFact("second-store", "Order Completed", b))
	shop.send(externalFact("after-reconnection", "Order Completed", a))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	total, _ := byDay(t, env)
	assert.EqualValues(t, "90.00", total)
}

func TestRevenueUsesTheSelectedFeedForEachStore(t *testing.T) {
	env, shop := setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: the key enables a forwarded copy of the order whose revenue the test asserts
	key, err := owner.SiteEventSourcesAddInput(t.Context(), &siteapi.SiteCreateEventSourceInput{Name: "Website"}, siteapi.SiteEventSourcesAddInputParams{
		WorkspaceID: acme(), Platform: "segment",
	})
	require.NoError(t, err)
	direct := siteapi.SiteOrderFeedRuleInput{System: "storefront", Store: "alpine", Feed: siteapi.OrderFeedDirect}
	forwarded := siteapi.SiteOrderFeedRuleInput{System: "storefront", Store: "coast", Feed: siteapi.OrderFeedForwarded}
	_, err = updateRevenueSettings(t, owner, siteapi.SiteUpdateRevenueSettingsInput{
		AuthoritativeOrderFeeds: []siteapi.SiteOrderFeedRuleInput{direct, forwarded},
	})
	require.NoError(t, err)
	settings := revenueSettings(t, owner)
	require.Equal(t, []siteapi.SiteOrderFeedRule{
		{System: "storefront", Store: "alpine", Feed: siteapi.OrderFeedDirect},
		{System: "storefront", Store: "coast", Feed: siteapi.OrderFeedForwarded},
	}, settings.AuthoritativeOrderFeeds)

	post := func(store, eventID, action, amount string) {
		t.Helper()
		body := fmt.Sprintf(`{"channel":"server","type":"track","event":%q,"messageId":%q,"userId":"alice",
			"properties":{"order_system":"storefront","order_store":%q,"order_id":"42","currency":"USD","total":%s,"refund_id":"return"}}`,
			action, eventID, store, amount)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/sources/segment", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+key.Key)
		rec := env.Serve(req)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	}
	props := func(store, total string) map[string]string {
		return orderProps("42", total, "order_system", `"storefront"`, "order_store", fmt.Sprintf("%q", store), "refund_id", `"return"`)
	}
	post("alpine", "forwarded-first", "Order Completed", "100")
	shop.send(externalFact("direct-alpine", "Order Completed", props("alpine", "35")))
	post("alpine", "forwarded-refund", "Order Refunded", "20")
	shop.send(externalFact("direct-refund", "Order Refunded", props("alpine", "5")))
	// test writes: the chosen feed's conflicting refund is refused against its retained financial identity
	err = testhelper.RecordEvents(t.Context(), shop.api, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{
		externalFact("different-refund", "Order Refunded", props("alpine", "6")),
	}})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	shop.send(externalFact("direct-coast", "Order Completed", props("coast", "65")))
	post("coast", "coast-refund", "Order Refunded", "3")
	post("coast", "coast-completion", "Order Completed", "55")
	// The legacy order with the same number still belongs to the single-store history.
	shop.completed("42", "7", "USD")

	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	got := revenueOf(t, owner, acme(), siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))
	assert.EqualValues(t, "89.00", got.Current.Total)
	assert.EqualValues(t, 3, got.Current.Orders)
}
