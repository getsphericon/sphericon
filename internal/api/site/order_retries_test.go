package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func externalFact(id, action string, props map[string]string) externalapi.EventInput {
	in := orderInput("alice", action, props)
	in.ClientEventId = externalapi.NewOptNilString(id)
	return in
}

func trackerFact(id, action string, props map[string]string) collectapi.CollectEventInput {
	raw := make(collectapi.JsonObject, len(props))
	for key, value := range props {
		raw[key] = jx.Raw(value)
	}
	return collectapi.CollectEventInput{VisitorId: "shopper", ClientEventId: collectapi.NewOptNilString(id), Action: action, Properties: collectapi.NewOptNilJsonObject(raw)}
}

func TestRacingCompletionAndItsRetriesPreserveOnePurchase(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	api := newShop(t, env).api
	tracker := env.CollectAcme(t)
	create := func(in externalapi.EventInput) error {
		return api.EventsCreate(t.Context(), &externalapi.RecordEventsInput{Events: []externalapi.EventInput{in}})
	}
	collect := func(in collectapi.CollectEventInput) error {
		return tracker.CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{in}})
	}
	accepted := externalFact("receipt-a", "Order Completed", orderProps("checkout", "35.00"))
	accepted.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(time.Now().Add(-time.Minute)))
	errs := env.QueueBehindKey(t, postgres.WorkspaceKey("orders", fixtures.AcmeID),
		testhelper.Writer{Name: "completion", Run: func() error { return create(accepted) }},
		testhelper.Writer{Name: "tracker retry", Run: func() error {
			return collect(trackerFact("tracker-alias", "Order Completed", orderProps("checkout", "35e0", "tax", "1")))
		}},
		testhelper.Writer{Name: "tracker conflict", Run: func() error {
			return collect(trackerFact("tracker-conflict", "Order Completed", orderProps("checkout", "37")))
		}},
		testhelper.Writer{Name: "event on another order", Run: func() error { return create(externalFact("receipt-a", "Order Completed", orderProps("another", "35"))) }},
	)
	require.NoError(t, errs["completion"])
	require.NoError(t, errs["tracker retry"], "a new ID and omitted time repeat the accepted purchase")
	testhelper.CollectRefusal(t, errs["tracker conflict"], http.StatusUnprocessableEntity)
	testhelper.ExternalRefusal(t, errs["event on another order"], http.StatusUnprocessableEntity)
	testhelper.CollectRefusal(t, collect(trackerFact("tracker-alias", "Order Refunded", orderProps("checkout", "35"))), http.StatusUnprocessableEntity)
	changedTime := accepted
	changedTime.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(time.Time(accepted.OccurredAt.Value).Add(time.Minute)))
	testhelper.ExternalRefusal(t, create(changedTime), http.StatusUnprocessableEntity)
	testhelper.ExternalRefusal(t, create(externalFact("receipt-a", "Order Completed", orderProps("checkout", "35", "currency", `"EUR"`))), http.StatusUnprocessableEntity)
	// Event IDs on different intake surfaces have independent namespaces.
	require.NoError(t, collect(trackerFact("receipt-a", "Order Refunded", orderProps("checkout", "5"))))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	total, _ := byDay(t, env)
	assert.EqualValues(t, 3000, total)
}

func TestEarlyNamedRefundKeepsItsIdentityAcrossCompletionAndIntakeSurfaces(t *testing.T) {
	env, shop := setup(t)
	tracker := env.CollectAcme(t)
	collect := func(in collectapi.CollectEventInput) error {
		return tracker.CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{in}})
	}
	refund := func(amount, id string) map[string]string {
		return map[string]string{"order_id": `"checkout"`, "total": amount, "refund_id": id}
	}
	shop.send(externalFact("early", "Order Refunded", refund("2.50", "12.0")))
	require.NoError(t, collect(trackerFact("refund-alias", "Order Refunded", refund("25e-1", `"12"`))))
	testhelper.CollectRefusal(t, collect(trackerFact("refund-alias", "Order Refunded", refund("2.55", "12"))), http.StatusUnprocessableEntity)
	shop.completed("checkout", "35", "USD")
	require.NoError(t, collect(trackerFact("refund-alias", "Order Refunded", orderProps("checkout", "2.5", "refund_id", "12"))))
	testhelper.CollectRefusal(t, collect(trackerFact("fractional", "Order Refunded", refund("0.001", "13"))), http.StatusUnprocessableEntity)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	total, _ := byDay(t, env)
	assert.EqualValues(t, 3250, total)
}

func TestARefusedAtomicEventBatchReleasesItsFinancialIdentities(t *testing.T) {
	env, shop := setup(t)
	api := shop.api
	refused := func(inputs ...externalapi.EventInput) {
		t.Helper()
		err := api.EventsCreate(t.Context(), &externalapi.RecordEventsInput{Events: inputs})
		testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	}
	shop.send(externalFact("ordinary", "page_view", nil))
	original := externalFact("purchase", "Order Completed", orderProps("checkout", "35"))
	alias := externalFact("ordinary", "Order Completed", orderProps("checkout", "35"))
	refused(original, alias)
	// Both prospective bindings rolled back with the batch.
	shop.send(externalFact("purchase", "Order Completed", orderProps("checkout", "45")))
	refused(externalFact("ordinary", "Order Updated", orderProps("checkout", "50")))
	refused(externalFact("purchase", "page_view", nil))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	total, _ := byDay(t, env)
	assert.EqualValues(t, 4500, total)
}

func TestARetryOfAnEarlyRefundKeepsItsAcceptedPrecision(t *testing.T) {
	env, shop := setup(t)
	props := map[string]string{"order_id": `"early-yen"`, "refund_id": `"early"`, "total": "1.25"}
	shop.send(externalFact("first-refund", "Order Refunded", props))
	shop.completed("early-yen", "35", "JPY")
	retry := trackerFact("tracker-retry", "Order Refunded", props)
	tracker := env.CollectAcme(t)
	err := tracker.CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{retry}})
	require.NoError(t, err)
	newRefund := trackerFact("new-refund", "Order Refunded", map[string]string{"order_id": `"early-yen"`, "total": "1.25"})
	err = tracker.CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{newRefund}})
	refused := testhelper.CollectRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Detail.Or(""), "JPY")
}

func TestRefundInAnotherCurrencyCanBeCorrectedUnderTheSameIdentity(t *testing.T) {
	env, shop := setup(t)
	shop.completed("checkout", "35", "USD")
	// The accepted completion already establishes USD while its projection is still queued.
	refund := externalFact("refund-event", "Order Refunded", orderProps("checkout", "5", "refund_id", `"return"`, "currency", `"EUR"`))
	err := shop.api.EventsCreate(t.Context(), &externalapi.RecordEventsInput{Events: []externalapi.EventInput{refund}})
	refused := testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Detail.Or(""), "USD")

	refund.Properties.Value["currency"] = jx.Raw(`"USD"`)
	shop.send(refund)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	total, _ := byDay(t, env)
	assert.EqualValues(t, 3000, total)
}
