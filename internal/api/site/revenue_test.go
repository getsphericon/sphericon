package site_test

import (
	"crypto/rand"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/order"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The site's revenue overview: how a shop's order Events reach it, who reads it and the shape it
// reads in. What the read sums, its currencies, first Order and periods, is the Orders module's,
// tested in internal/domain/contacts/orders.

// shop is the Workspace's shop: it sends order Events through the external API.
type shop struct {
	t   *testing.T
	api *externalapi.Client
}

func newShop(t *testing.T, env *testhelper.TestEnv) shop {
	t.Helper()
	return shop{t: t, api: env.ExternalScoped(t, apitokens.ScopeEventsWrite, apitokens.ScopeContactsErase)}
}

// newShopfront is the shop of Shopfront, the Workspace the revenue tests read: it has no Order of
// its own, so the figures of a test are the Orders the test sends.
func newShopfront(t *testing.T, env *testhelper.TestEnv) shop {
	t.Helper()
	return newShopOf(t, env, fixtures.ShopfrontID)
}

// newShopOf is the shop of the Workspace workspaceID, one of Shopfront and its siblings, which have
// the same Contact, Owner and Member and differ in their Reporting currency and time zone.
func newShopOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64) shop {
	t.Helper()
	return shop{t: t, api: env.ExternalWithToken(t, env.ScopedBearerFor(t, workspaceID, apitokens.ScopeEventsWrite, apitokens.ScopeContactsErase))}
}

func orderInput(subject, action string, props map[string]string) externalapi.EventInput {
	raw := make(externalapi.JSONObject, len(props))
	for k, v := range props {
		raw[k] = jx.Raw(v)
	}
	return externalapi.EventInput{
		SubjectID:  externalapi.NewOptNilString(subject),
		Email:      externalapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail),
		Action:     action,
		Properties: externalapi.NewOptNilJSONObject(raw),
	}
}

// completed sends an Order Completed of the known Contact Alice.
func (s shop) completed(id, total, currency string) {
	s.t.Helper()
	s.send(orderInput("alice", "Order Completed", map[string]string{"order_id": `"` + id + `"`, "total": total, "currency": `"` + currency + `"`}))
}

func (s shop) send(in externalapi.EventInput) {
	s.t.Helper()
	// test writes: callers assert the figures the Event works into the revenue overview, or the refusal of its retry
	err := testhelper.RecordEvents(s.t.Context(), s.api, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{in}})
	require.NoError(s.t, err)
}

func revenue(t *testing.T, c *siteapi.Client, rng siteapi.OptSiteAnalyticsRange) *siteapi.SiteAnalyticsRevenue {
	t.Helper()
	return revenueOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.ShopfrontID), rng)
}

// revenueOf is the revenue overview of the Workspace with the public id ws.
func revenueOf(t *testing.T, c *siteapi.Client, ws siteapi.EntityID, rng siteapi.OptSiteAnalyticsRange) *siteapi.SiteAnalyticsRevenue {
	t.Helper()
	got, err := c.SiteAnalyticsRevenue(t.Context(), siteapi.SiteAnalyticsRevenueParams{WorkspaceID: ws, Range: rng})
	require.NoError(t, err)
	return got
}

// switchCurrency is the Owner's choice of the Reporting currency of SqShopfrontYen, the Workspace the
// currency switches of the revenue tests happen in.
func switchCurrency(t *testing.T, c *siteapi.Client, code string) {
	t.Helper()
	// test writes: the choice of the Reporting currency is the operation the caller's test asserts.
	_, err := c.SiteWorkspacesUpdateRevenueSettings(t.Context(),
		&siteapi.SiteUpdateRevenueSettingsInput{ReportingCurrency: siteapi.NewOptNilCurrencyCode(siteapi.CurrencyCode(code))},
		siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.SqShopfrontYenID)})
	require.NoError(t, err)
}

// chooseCurrencyOf is the Owner's choice of the Workspace's Reporting currency, the change a test
// asserts the effect of.
func chooseCurrencyOf(t *testing.T, c *siteapi.Client, workspaceID int64, code string) {
	t.Helper()
	// test writes: the choice of the Reporting currency is the operation the caller's test asserts.
	_, err := c.SiteWorkspacesUpdateRevenueSettings(t.Context(),
		&siteapi.SiteUpdateRevenueSettingsInput{ReportingCurrency: siteapi.NewOptNilCurrencyCode(siteapi.CurrencyCode(code))},
		siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID)})
	require.NoError(t, err)
}

// revenueDates are the Report days of a revenue series, in its order.
func revenueDates(series []siteapi.SiteRevenuePoint) []string {
	return lo.Map(series, func(p siteapi.SiteRevenuePoint, _ int) string { return p.From })
}

func TestACompletedOrderIsRevenueInTheMinorUnitOfTheReportingCurrency(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	newShopfront(t, env).completed("A-1", "19.99", "USD")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	got := revenue(t, env.SiteActor(t, fixtures.ShopfrontMemberSamEmail), siteapi.OptSiteAnalyticsRange{})
	assert.Equal(t, siteapi.CurrencyCode("USD"), got.ReportingCurrency.Value)
	assert.EqualValues(t, "19.99", got.Current.Total)
	assert.EqualValues(t, 1, got.Current.Orders)
	dates := revenueDates(got.Series)
	today := todayIn(t, env, fixtures.ShopfrontID, clock.Now())
	assert.Equal(t, testhelper.TrailingDays(today, 30), dates, "the range is 30 Report days until another is asked for")
	last := got.Series[len(got.Series)-1]
	assert.EqualValues(t, "19.99", last.Amount)
	assert.EqualValues(t, 1, last.Orders)
}

func TestYenAreWholeUnitsAndTheRangeCanBeSevenDays(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))

	newShopOf(t, env, fixtures.SqShopfrontYenID).completed("A-1", "1500", "JPY")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	got := revenueOf(t, env.SiteActor(t, fixtures.ShopfrontMemberSamEmail), testhelper.EID[siteapi.EntityID](fixtures.SqShopfrontYenID), siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))
	assert.EqualValues(t, "1500", got.Current.Total)
	dates := revenueDates(got.Series)
	today := todayIn(t, env, fixtures.SqShopfrontYenID, clock.Now())
	assert.Equal(t, testhelper.TrailingDays(today, 7), dates)
}

func TestRevenueIsUnsetUntilTheFirstOrderThenCountsInItsCurrency(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.ShopfrontMemberSamEmail)
	before := revenueOf(t, member, testhelper.EID[siteapi.EntityID](fixtures.SqShopfrontNewID), siteapi.OptSiteAnalyticsRange{})
	s := newShopOf(t, env, fixtures.SqShopfrontNewID)

	s.completed("A-1", "10.00", "EUR")
	s.completed("A-2", "500", "JPY")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	after := revenueOf(t, member, testhelper.EID[siteapi.EntityID](fixtures.SqShopfrontNewID), siteapi.OptSiteAnalyticsRange{})
	assert.True(t, before.ReportingCurrency.Null)
	assert.Equal(t, []siteapi.SiteOrdersInCurrency{}, before.Current.OtherCurrencyOrders, "a list, empty, not null")
	assert.Equal(t, []siteapi.SiteOrdersInCurrency{}, before.Previous.OtherCurrencyOrders, "a list, empty, not null")
	assert.Equal(t, siteapi.CurrencyCode("EUR"), after.ReportingCurrency.Value, "the currency of the first Order")
	assert.EqualValues(t, "10.00", after.Current.Total)
	assert.EqualValues(t, 1, after.Current.Orders)
	assert.Equal(t, []siteapi.SiteOrdersInCurrency{{Currency: "JPY", Orders: 1}}, after.Current.OtherCurrencyOrders)
}

func TestACurrencyChosenBeforeAnyOrderLeavesFirstOrderAtNull(t *testing.T) {
	env := testhelper.Setup(t)
	art := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	// test writes: choosing the currency before any Order is the operation under test.
	_, err := art.SiteWorkspacesUpdateRevenueSettings(t.Context(),
		&siteapi.SiteUpdateRevenueSettingsInput{ReportingCurrency: siteapi.NewOptNilCurrencyCode("EUR")},
		siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VandelayID)})
	require.NoError(t, err)

	got, err := art.SiteAnalyticsRevenue(t.Context(), siteapi.SiteAnalyticsRevenueParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VandelayID)})
	require.NoError(t, err)
	assert.Equal(t, siteapi.CurrencyCode("EUR"), got.ReportingCurrency.Value)
	assert.True(t, got.FirstOrderAt.Null, "a chosen currency is not an Order")
}

// An order of someone new counts and belongs to the Contact its Event claims (ADR 0396).
func TestAnOrderOfAnUnknownContactCountsAndIsTheNewContacts(t *testing.T) {
	env := testhelper.Setup(t)

	in := orderInput("guest-checkout-1", "Order Completed", map[string]string{"order_id": `"G-1"`, "total": `7.25`, "currency": `"USD"`})
	in.Email = externalapi.OptNilEmailAddress{}
	newShopfront(t, env).send(in)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	got := revenue(t, env.SiteActor(t, fixtures.ShopfrontMemberSamEmail), siteapi.OptSiteAnalyticsRange{})
	assert.EqualValues(t, "7.25", got.Current.Total)
	created, err := env.DB.Scoped(fixtures.ShopfrontID).Contact().Query().Where(contact.SubjectID("guest-checkout-1")).Only(t.Context())
	require.NoError(t, err)
	guest := env.DB.Scoped(fixtures.ShopfrontID).Order().Query().Where(order.OrderID("G-1")).OnlyX(t.Context())
	assert.Equal(t, &created.ID, guest.ContactID)
}

func TestErasingTheContactUnlinksItsOrdersAndTheAmountsStay(t *testing.T) {
	env := testhelper.Setup(t)
	s := newShopfront(t, env)
	s.at(noonDaysAgo(3), "Order Completed", orderProps("A-1", "20.00"))
	s.at(noonDaysAgo(1), "Order Updated", orderProps("A-1", "8.00"))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	linked := env.DB.Scoped(fixtures.ShopfrontID).Order().Query().Where(order.OrderID("A-1")).OnlyX(t.Context())
	require.NotNil(t, linked.ContactID)

	// test writes: the erasure is the operation under test: the orders are unlinked and the amounts stay
	err := s.api.PrivacyErasuresCreate(t.Context(), &externalapi.PrivacyErasureInput{Address: fixtures.ContactAliceEmail}, externalapi.PrivacyErasuresCreateParams{})
	require.NoError(t, err)

	kept := env.DB.Scoped(fixtures.ShopfrontID).Order().Query().Where(order.OrderID("A-1")).OnlyX(t.Context())
	got := revenue(t, env.SiteActor(t, fixtures.ShopfrontMemberSamEmail), siteapi.OptSiteAnalyticsRange{})
	gone := env.DB.Scoped(fixtures.ShopfrontID).Contact().Query().Where(contact.Email(fixtures.ContactAliceEmail)).ExistX(t.Context())
	assert.False(t, gone)
	assert.Nil(t, kept.ContactID)
	assert.EqualValues(t, "8.00", got.Current.Total)

	// The late refund uses just the Order ID. Its date puts it before the purchase correction.
	refund := orderInput("guest-checkout", "Order Refunded", map[string]string{"order_id": `"A-1"`, "total": `12.00`})
	refund.Email = externalapi.OptNilEmailAddress{}
	refund.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(noonDaysAgo(2)))
	s.backfill(refund)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	got = revenue(t, env.SiteActor(t, fixtures.ShopfrontMemberSamEmail), siteapi.OptSiteAnalyticsRange{})
	assert.EqualValues(t, "0.00", got.Current.Total)
	assert.Contains(t, got.Series, siteapi.SiteRevenuePoint{From: reportDay(2), To: reportDay(2), Amount: "-12.00"})
	assert.Contains(t, got.Series, siteapi.SiteRevenuePoint{From: reportDay(1), To: reportDay(1), Amount: "-8.00"})
	assert.EqualValues(t, 1, got.Current.Orders)
}

// backfillCompleted sends a backfilled Order Completed of 30.00 USD that happened at old.
func backfillCompleted(t *testing.T, env *testhelper.TestEnv, old externalapi.Timestamp) {
	t.Helper()
	in := orderInput("alice", "Order Completed", map[string]string{"order_id": `"H-1"`, "total": `30.00`, "currency": `"USD"`})
	in.OccurredAt = externalapi.NewOptNilTimestamp(old)
	in.ClientEventID = externalapi.NewOptNilClientEventID(externalapi.ClientEventID(rand.Text()))

	// test writes: the backfill load is the operation under test: the Order it builds lands on the day it happened
	_, err := newShopfront(t, env).api.EventsCreate(t.Context(), &externalapi.RecordEventsInput{Backfill: externalapi.NewOptBool(true), Events: []externalapi.EventInput{in}}, externalapi.EventsCreateParams{})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
}

func TestABackfilledHistoryBuildsOrdersOnTheDaysTheyHappened(t *testing.T) {
	env := testhelper.Setup(t)
	old := externalapi.Timestamp(time.Now().AddDate(0, 0, -40))
	backfillCompleted(t, env, old)

	member := env.SiteActor(t, fixtures.ShopfrontMemberSamEmail)
	thirty := revenue(t, member, siteapi.OptSiteAnalyticsRange{})
	ninety := revenue(t, member, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange90d))
	assert.EqualValues(t, "0.00", thirty.Current.Total)
	assert.EqualValues(t, "30.00", thirty.Previous.Total, "40 days back is in the 30 days before the range")
	assert.EqualValues(t, 1, thirty.Previous.Orders)
	assert.False(t, thirty.FirstOrderAt.Null, "the first Order is the one 40 days back, outside the 30 days of the range")
	assert.EqualValues(t, "30.00", ninety.Current.Total)
	day, found := lo.Find(ninety.Series, func(p siteapi.SiteRevenuePoint) bool { return p.Amount != "0.00" })
	require.True(t, found)
	assert.Equal(t, time.Time(old).UTC().Format("2006-01-02"), day.From, "UTC Workspace: the Report day is the UTC date")
}

func TestAResentBackfillLoadChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	api := newShopfront(t, env).api
	occurred := externalapi.NewOptNilTimestamp(externalapi.Timestamp(time.Now().AddDate(0, 0, -40)))
	load := func(clientEventID, orderID string) {
		in := orderInput("alice", "Order Completed", map[string]string{"order_id": `"` + orderID + `"`, "total": `30.00`, "currency": `"USD"`})
		in.OccurredAt = occurred
		in.ClientEventID = externalapi.NewOptNilClientEventID(externalapi.ClientEventID(clientEventID))
		// test writes: the backfill load, resent and repeated, is the operation under test: it changes nothing after the first
		batch, err := api.EventsCreate(t.Context(), &externalapi.RecordEventsInput{Backfill: externalapi.NewOptBool(true), Events: []externalapi.EventInput{in}}, externalapi.EventsCreateParams{})
		require.NoError(t, err)
		require.Equal(t, externalapi.EventResultStatusAccepted, batch.Results[0].Status, batch.Results[0].Error.Value.Detail.Or(""))
		env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	}

	load("ce-1", "H-1")
	load("ce-1", "H-1") // the same load resent: the clientEventId dedups it
	load("ce-2", "H-1") // a new Event for the same order: the order_id rule makes it a no-op

	got := revenue(t, env.SiteActor(t, fixtures.ShopfrontMemberSamEmail), siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange90d))
	assert.EqualValues(t, "30.00", got.Current.Total)
	assert.EqualValues(t, 1, got.Current.Orders)
}

func TestALiveOrderEventOlderThanTheLiveWindowIsRefusedNamingBackfill(t *testing.T) {
	env := testhelper.Setup(t)
	in := orderInput("alice", "Order Completed", map[string]string{"order_id": `"S-1"`, "total": `30.00`, "currency": `"USD"`})
	in.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(time.Now().AddDate(0, 0, -40)))

	// test writes: the live event is the operation under test: it is refused naming backfill
	res, err := newShopfront(t, env).api.EventsCreate(t.Context(), &externalapi.RecordEventsInput{Events: []externalapi.EventInput{in}}, externalapi.EventsCreateParams{})
	require.NoError(t, err)
	batch := res
	indexes := lo.Map(batch.Results, func(r externalapi.EventResult, _ int) int32 { return r.Index })
	require.Equal(t, []int32{0}, indexes)
	assert.Equal(t, externalapi.EventResultStatusFailed, batch.Results[0].Status)
	assert.Contains(t, batch.Results[0].Error.Value.Detail.Or(""), "backfill")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	got := revenue(t, env.SiteActor(t, fixtures.ShopfrontMemberSamEmail), siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange90d))
	assert.EqualValues(t, "0.00", got.Current.Total)
}

func TestOnlyAMemberOfTheWorkspaceReadsItsRevenue(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.SiteActor(t, fixtures.OutsiderOscarEmail).SiteAnalyticsRevenue(t.Context(),
		siteapi.SiteAnalyticsRevenueParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ShopfrontID)})

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestErasureKeepsTheRevenueOfOrdersStillWaitingForTheirWorker(t *testing.T) {
	env := testhelper.Setup(t)
	// Souk's buyer has a qualifying Broadcast click before this completion.
	const buyer = fixtures.ContactSoukBuyerEmail
	s := shop{t: t, api: env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SoukID, apitokens.ScopeEventsWrite, apitokens.ScopeContactsErase))}
	purchase := orderInput(buyer, "Order Completed", orderProps("pending-erasure", "20.00"))
	purchase.Email = externalapi.NewOptNilEmailAddress(buyer)
	s.send(purchase)
	refund := orderInput(buyer, "Order Refunded", orderProps("pending-erasure", "5.00",
		"refund_id", `"shopper-personal-refund"`, "note", `"personal note"`))
	refund.Email = purchase.Email
	refund.ClientEventID = externalapi.NewOptNilClientEventID("shopper-personal-event")
	s.send(refund)

	// test writes: the erasure is the operation under test: the orders are unlinked and the amounts stay
	err := s.api.PrivacyErasuresCreate(t.Context(), &externalapi.PrivacyErasureInput{Address: buyer}, externalapi.PrivacyErasuresCreateParams{})
	require.NoError(t, err)
	// A waiting financial job survives erasure. Its identifiers are opaque and its fields
	// cannot expose the original subject, destination, arbitrary properties or client IDs.
	queued, ok := lo.Find(env.JobsOf(t, jobs.OrderEventArgs{}.Kind()), func(args map[string]any) bool {
		return args["action"] == "Order Refunded"
	})
	require.True(t, ok)
	assert.ElementsMatch(t, []string{"workspaceId", "action", "orderId", "eventKey", "refundKey", "total", "currency", "occurredAt", "reactions"}, lo.Keys(queued))
	assert.ElementsMatch(t, []string{"rowId", "recordedAt", "rules", "triggers"}, lo.Keys(queued["reactions"].(map[string]any)),
		"the reactions of an Event name its row, never the Contact or the client's ids")
	assert.Regexp(t, "^[a-f0-9]{64}$", queued["eventKey"])
	assert.Regexp(t, "^[a-f0-9]{64}$", queued["refundKey"])
	for _, row := range env.JobRowsOf(t, jobs.OrderEventArgs{}.Kind()) {
		var metadata map[string]any
		require.NoError(t, json.Unmarshal(row.Metadata, &metadata))
		require.NotEmpty(t, metadata["causation_id"])
		assert.Equal(t, metadata["causation_id"], metadata["correlation_id"], "the internal Event ID replaces the client request ID")
	}
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	got := revenueOf(t, env.SiteActor(t, fixtures.RevenueOwnerRitaEmail), testhelper.EID[siteapi.EntityID](fixtures.SoukID), siteapi.OptSiteAnalyticsRange{})
	assert.EqualValues(t, "15.00", got.Current.Total)
	assert.EqualValues(t, 1, got.Current.Orders)
	assert.EqualValues(t, "0.00", got.Current.Credited)
}
