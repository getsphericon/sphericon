package jobs_test

import (
	"testing"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
)

// The Result credit of an Order Completed is its Order's own (ADR 0404): the count in a report and
// the Revenue beside it speak of the same messages.

const beaSubject = "shopper-" + beaPhone

// shopOrderInput is Bea's order Event as her shop sends it to /api.
func shopOrderInput(action, orderID string) externalapi.EventInput {
	return externalapi.EventInput{
		SubjectID: externalapi.NewOptNilString(beaSubject), Phone: externalapi.NewOptNilString(beaPhone), Action: action,
		Properties: externalapi.NewOptNilJSONObject(externalapi.JSONObject{
			"order_id": jx.Raw(testhelper.JSONString(orderID)), "total": jx.Raw("20"), "currency": jx.Raw(`"USD"`),
		}),
	}
}

// records sends the Events to the Workspace through /api and works its Orders, leaving the credits
// queued.
func records(t *testing.T, env *testhelper.TestEnv, workspaceID int64, inputs ...externalapi.EventInput) {
	t.Helper()
	shop := env.ExternalWithToken(t, env.ScopedBearerFor(t, workspaceID, apitokens.ScopeEventsWrite))
	// test writes: the order Events whose credit the callers assert
	require.NoError(t, testhelper.RecordEvents(t.Context(), shop, &externalapi.RecordEventsInput{Events: inputs}))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
}

// usdOrder is an order Event's properties of 20 USD.
func usdOrder(id string) map[string]string {
	return map[string]string{"order_id": testhelper.JSONString(id), "total": "20", "currency": `"USD"`}
}

// connectionReport is when a Connection's order was placed, whether it is read as history and whose
// it is, beside the email the order itself may name.
type connectionReport struct {
	at         time.Time
	historical bool
	phone      string
}

// connectionOrder records a store's order as a Connection reports it, and works its Order.
func connectionOrder(t *testing.T, env *testhelper.TestEnv, workspaceID int64, order *v1.Order, report connectionReport) {
	t.Helper()
	order.OccurredAt = report.at.UTC().Format(time.RFC3339Nano)
	order.UpdatedAt = order.GetOccurredAt()
	err := env.Bus.WithinScopedTx(t.Context(), scoped.New(env.DB, workspaceID), func(ts *scoped.Scoped) error {
		// test writes: the Connection's order whose credit the callers assert
		_, err := testhelper.Module[*eventrecording.Module](env).RecordProviderOrderIn(t.Context(), ts, eventrecording.ProviderOrder{
			Origin: orderorigin.Origin{System: "shopify", Store: "shop"}, Order: order, Historical: report.historical,
			Delivery: eventrecording.BusinessEvent{Operation: &v1.EventSourceResult{Phone: report.phone}},
		})
		return err
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
}

// textStats are the figures of Lumen's text Broadcast as its report shows them.
func textStats(t *testing.T, env *testhelper.TestEnv, broadcastID int64) siteapi.SiteSMSBroadcastFigures {
	t.Helper()
	res, err := env.SiteActor(t, fixtures.LumenOwnerLuxEmail).SiteSMSBroadcastsGet(t.Context(), siteapi.SiteSMSBroadcastsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.LumenID), BroadcastID: testhelper.EID[siteapi.EntityID](broadcastID),
	})
	require.NoError(t, err)
	return res.Stats
}

// creditsAndOrders are the Result count and the Orders each of Lumen's two clicked texts has.
func creditsAndOrders(t *testing.T, env *testhelper.TestEnv) (fresh, followed [2]int32) {
	t.Helper()
	of := func(id int64) [2]int32 {
		stats := textStats(t, env, id)
		return [2]int32{stats.Results[0].Count, stats.Revenue.Orders}
	}
	return of(fixtures.BroadcastLumenSmsFreshID), of(fixtures.BroadcastLumenSmsFollowedID)
}

func TestOrderCompletedIsCountedOnTheMessageOfItsOrder(t *testing.T) {
	env := testhelper.Setup(t)
	payment := addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Payment", orders.ActionCompleted)
	_, before := creditsAndOrders(t, env)
	env.FollowShortLink(t, "lmn996201s1")

	records(t, env, fixtures.LumenID, shopOrderInput(orders.ActionCompleted, "PAY-1"))
	env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})

	fresh, followed := creditsAndOrders(t, env)
	assert.Equal(t, [2]int32{1, 1}, fresh)
	assert.Equal(t, before, followed)
	links := linkResults(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, fixtures.BroadcastLumenSmsFreshID)
	// The link of the text's short link that was followed (fixtures).
	assert.Equal(t, map[siteapi.EntityID]int32{payment: 1}, links["https://shop.test/cart"])
}

// The credit is the one the Order was given, not the last click as the job finds it.
func TestAClickAfterTheOrderWasRecordedDoesNotMoveItsResult(t *testing.T) {
	env := testhelper.Setup(t)
	addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Payment", orders.ActionCompleted)
	order := shopOrderInput(orders.ActionCompleted, "PAY-2")
	order.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(time.Now().Add(time.Hour)))
	records(t, env, fixtures.LumenID, order)

	env.FollowShortLink(t, "lmn996201s1")
	env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})

	fresh, followed := creditsAndOrders(t, env)
	assert.Equal(t, [2]int32{0, 0}, fresh)
	assert.EqualValues(t, 1, followed[0])
}

// A history Order Completed is credited as its Order is, and a cancelled or refunded Order keeps its
// Result while its Revenue falls.
func TestAHistoricalThenTakenBackOrderKeepsItsResult(t *testing.T) {
	env := testhelper.Setup(t)
	addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Payment", orders.ActionCompleted)
	_, before := creditsAndOrders(t, env)
	revenue := textStats(t, env, fixtures.BroadcastLumenSmsFollowedID).Revenue.Amount
	connectionOrder(t, env, fixtures.LumenID, &v1.Order{ExternalId: "PAY-3", Currency: "USD", Total: "20"}, connectionReport{
		at: env.FixturesNow().Add(-time.Hour), historical: true, phone: beaPhone,
	})
	env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})
	_, followed := creditsAndOrders(t, env)
	require.Equal(t, [2]int32{1, before[1] + 1}, followed)
	paid := textStats(t, env, fixtures.BroadcastLumenSmsFollowedID)
	require.NotEqual(t, revenue, paid.Revenue.Amount)

	cancelled := shopOrderInput(orders.ActionCancelled, "PAY-3")
	cancelled.Properties.Value["order_system"], cancelled.Properties.Value["order_store"] = jx.Raw(`"shopify"`), jx.Raw(`"shop"`)
	records(t, env, fixtures.LumenID, cancelled)
	env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})

	_, followed = creditsAndOrders(t, env)
	assert.EqualValues(t, 1, followed[0])
	left := textStats(t, env, fixtures.BroadcastLumenSmsFollowedID)
	assert.Equal(t, revenue, left.Revenue.Amount)
}

// The other order Events find the last click as any Event does.
func TestARefundOfTheServerIsCreditedToTheLastClick(t *testing.T) {
	env := testhelper.Setup(t)
	addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Refund", orders.ActionRefunded)
	env.FollowShortLink(t, "lmn996201s1")

	records(t, env, fixtures.LumenID, shopOrderInput(orders.ActionRefunded, "PAY-4"))
	env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})

	fresh := textStats(t, env, fixtures.BroadcastLumenSmsFreshID)
	assert.Equal(t, []int32{1}, resultCounts(fresh.Results))
}

// The default turned to no tracking between the Order and its credit: counted, out of the rate.
func TestAnOrdersWithdrawnCreditGivesAResultOutOfTheRate(t *testing.T) {
	env := testhelper.Setup(t)
	addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Payment", orders.ActionCompleted)
	env.FollowShortLink(t, "lmn996201s1")
	records(t, env, fixtures.LumenID, shopOrderInput(orders.ActionCompleted, "PAY-5"))

	// test writes: the default turned to no tracking is the write whose reach-back is asserted
	env.TurnTrackingDefaultOff(t, fixtures.LumenOwnerLuxEmail, fixtures.LumenID)
	env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})

	fresh := textStats(t, env, fixtures.BroadcastLumenSmsFreshID)
	assert.Equal(t, []int32{1}, resultCounts(fresh.Results))
	assert.Equal(t, []float32{0}, resultRates(fresh.Results))
}

// trackingSampleFigures are the figures of the Acme Broadcast that sent the tracking sample email.
func trackingSampleFigures(t *testing.T, env *testhelper.TestEnv) siteapi.SiteEmailBroadcastFigures {
	t.Helper()
	res, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteEmailBroadcastsGet(t.Context(), siteapi.SiteEmailBroadcastsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastSentUntrackedID),
	})
	require.NoError(t, err)
	return res.Stats
}

// countOf is the count of the Result id among the figures.
func countOf(figures []siteapi.WorkspaceResultNamedFigure, id siteapi.EntityID) int32 {
	got, _ := lo.Find(figures, func(f siteapi.WorkspaceResultNamedFigure) bool { return f.ResultID == id })
	return got.Count
}

// The external API, an Event source and a Connection each report an Order Completed.
func TestOrderCompletedOfEveryServerCounts(t *testing.T) {
	env := testhelper.Setup(t)
	id := addResultFor(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeID, "Payment", orders.ActionCompleted)
	aliceClicks(t, env)

	// test writes: the external API's order Event whose credit is asserted
	env.ShopEmailOrder(t, fixtures.AcmeID, fixtures.ContactAliceEmail, orders.ActionCompleted, usdOrder("API-1"))
	// test writes: the Event source's order Event whose credit is asserted
	publishEvent(t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, VisitorID: "buyer",
		EventSourceID: fixtures.EventSourceAcmeRudderStackID, Action: orders.ActionCompleted,
		Properties: map[string]any{"order_id": "SOURCE-1", "total": 20.0, "currency": "USD"},
	})
	connectionOrder(t, env, fixtures.AcmeID, &v1.Order{ExternalId: "STORE-1", Currency: "USD", Total: "20", Email: fixtures.ContactAliceEmail},
		connectionReport{at: time.Now()})
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})

	stats := trackingSampleFigures(t, env)
	assert.EqualValues(t, 3, countOf(stats.Results, id))
	assert.EqualValues(t, 3, stats.Revenue.Orders)
}

// A shop that reports a purchase from its page and from its server has one Result, and the page's
// order Events count none.
func TestAnOrderEventOfTheTrackerIsNoResult(t *testing.T) {
	env := testhelper.Setup(t)
	payment := addResultFor(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeID, "Payment", orders.ActionCompleted)
	refund := addResultFor(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeID, "Refund", orders.ActionRefunded)
	// test writes: the Identify that makes the tracker's order Events a known Contact's
	env.IdentifyVisitor(t, "v-alice", fixtures.ContactAliceEmail)
	aliceClicks(t, env)

	props := collectapi.JSONObject{"order_id": jx.Raw(`"T-1"`), "total": jx.Raw("20"), "currency": jx.Raw(`"USD"`)}
	// test writes: the tracker's order Events, asserted to count in no Result
	err := testhelper.CollectEvents(t.Context(), env.CollectAcme(t), &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{
		{VisitorID: "v-alice", Action: orders.ActionCompleted, Properties: collectapi.NewOptNilJSONObject(props)},
		{VisitorID: "v-alice", Action: orders.ActionRefunded, Properties: collectapi.NewOptNilJSONObject(props)},
	}})
	require.NoError(t, err)
	// test writes: the server's report of the same purchase, the one that counts
	env.ShopEmailOrder(t, fixtures.AcmeID, fixtures.ContactAliceEmail, orders.ActionCompleted, usdOrder("T-1"))
	env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})

	stats := trackingSampleFigures(t, env)
	assert.EqualValues(t, 1, countOf(stats.Results, payment))
	assert.EqualValues(t, 0, countOf(stats.Results, refund))
	// Nor are they in the Summary's total of all such Results.
	today := time.Now().UTC()
	paid := summaryOf(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeID, payment, today.AddDate(0, 0, -1), today)
	refunded := summaryOf(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeID, refund, today.AddDate(0, 0, -1), today)
	assert.EqualValues(t, 1, paid.Current.Total)
	assert.EqualValues(t, 0, refunded.Current.Total)
}
