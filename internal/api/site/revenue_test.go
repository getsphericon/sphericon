package site_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/ordermovement"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The site's revenue overview: what it reads of the Orders of a Workspace, who reads it and the shape it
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

// orderFeed records the order Events of a Workspace through the intake that the external API uses, and works each
// before the next: the figures of a report read after them come of the whole sequence.
type orderFeed struct {
	t           *testing.T
	env         *testhelper.TestEnv
	workspaceID int64
}

func newOrderFeed(t *testing.T, env *testhelper.TestEnv, workspaceID int64) orderFeed {
	t.Helper()
	return orderFeed{t: t, env: env, workspaceID: workspaceID}
}

func (f orderFeed) record(in eventrecording.Input) {
	f.t.Helper()
	f.accept(in)
	f.env.PerformEnqueuedJobs(f.t, jobs.OrderEventArgs{})
}

// accept leaves the order Event waiting for its worker.
func (f orderFeed) accept(in eventrecording.Input) {
	f.t.Helper()
	// test writes: a sequence whose every order Event is part of the rule under test: the caller reads the figures it makes
	err := testhelper.Module[*eventrecording.Module](f.env).Record(f.t.Context(), f.env.DB.Scoped(f.workspaceID), []eventrecording.Input{in})
	require.NoError(f.t, err)
}

// orderFact is a past order Event of Alice, a Contact of Shopfront and its siblings, under the client's id for it.
func orderFact(id string, at time.Time, action string, props map[string]any) eventrecording.Input {
	return eventrecording.Input{
		SubjectID: "alice", Email: new(fixtures.ContactAliceEmail), Action: action,
		OccurredAt: at, Backfill: true, Properties: props, ClientEventID: id,
	}
}

// orderIn is the properties of an order Event with its total, kept to its last digit, in the currency.
func orderIn(orderID, total, currency string) map[string]any {
	return map[string]any{"order_id": orderID, "total": json.Number(total), "currency": currency}
}

// movedDays are the days of a revenue series that moved, with their amounts.
func movedDays(series []siteapi.SiteRevenuePoint) map[string]siteapi.MoneyAmount {
	moved := lo.Filter(series, func(p siteapi.SiteRevenuePoint, _ int) bool { return p.Amount != "0.00" && p.Amount != "0" })
	return lo.SliceToMap(moved, func(p siteapi.SiteRevenuePoint) (string, siteapi.MoneyAmount) { return p.From, p.Amount })
}

// movementsOf are the kinds and changes of the Order's Movements in time order.
func movementsOf(t *testing.T, env *testhelper.TestEnv, orderRow *ent.Order) []string {
	t.Helper()
	rows := env.DB.Scoped(orderRow.WorkspaceID).OrderMovement().Query().Where(ordermovement.OrderID(orderRow.ID)).Order(ordermovement.ByOccurredAt()).AllX(t.Context())
	return lo.Map(rows, func(m *ent.OrderMovement, _ int) string {
		return string(m.Kind) + " " + m.Change.StringFixed(2) + " " + m.Currency
	})
}

// revenueOf is the revenue overview of the Workspace with the public id ws.
func revenueOf(t *testing.T, c *siteapi.Client, ws siteapi.EntityID, rng siteapi.OptSiteAnalyticsRange) *siteapi.SiteAnalyticsRevenue {
	t.Helper()
	got, err := c.SiteAnalyticsRevenue(t.Context(), siteapi.SiteAnalyticsRevenueParams{WorkspaceID: ws, Range: rng})
	require.NoError(t, err)
	return got
}

// revenue is the revenue overview of Shopfront.
func revenue(t *testing.T, c *siteapi.Client, rng siteapi.OptSiteAnalyticsRange) *siteapi.SiteAnalyticsRevenue {
	t.Helper()
	return revenueOf(t, c, eid(fixtures.ShopfrontID), rng)
}

// Mercado's Orders are of 3 and of 10 days ago, 20.00 and 7.25. The range is 30 Report days until another is asked for.
func TestTheRevenueCoversTheRange(t *testing.T) {
	for name, tc := range map[string]struct {
		period siteapi.OptSiteAnalyticsRange
		days   int
		total  siteapi.MoneyAmount
		orders int32
	}{
		"by itself": {siteapi.OptSiteAnalyticsRange{}, 30, "27.25", 2},
		"a week":    {siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d), 7, "20.00", 1},
		"a quarter": {siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange90d), 90, "27.25", 2},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)
			rita := env.SiteActor(t, fixtures.RevenueOwnerRitaEmail)
			params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.MercadoID), Range: tc.period}

			revenue, err := rita.SiteAnalyticsRevenue(t.Context(), params)

			require.NoError(t, err)
			dates := lo.Map(revenue.Series, func(p siteapi.SiteRevenuePoint, _ int) string { return p.From })
			assert.Equal(t, testhelper.TrailingDays(env.FixturesNow().UTC(), tc.days), dates)
			assert.Equal(t, siteapi.NewNilCurrencyCode("USD"), revenue.ReportingCurrency)
			assert.Equal(t, tc.total, revenue.Current.Total)
			assert.Equal(t, tc.orders, revenue.Current.Orders)
		})
	}
}

// Of Takings Ginza's Orders, 19.99 dollars came 4 days ago and 1500 yen 3 days ago, less 125 a day later and more by
// 250 the day after. Yen are whole units.
func TestTheRevenueIsOfTheOrdersInTheReportingCurrency(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	wanda := env.SiteActor(t, fixtures.TakingsOwnerWandaEmail)
	params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.TakingsGinzaID)}

	revenue, err := wanda.SiteAnalyticsRevenue(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilCurrencyCode("JPY"), revenue.ReportingCurrency)
	assert.Equal(t, siteapi.MoneyAmount("1625"), revenue.Current.Total)
	assert.Equal(t, int32(1), revenue.Current.Orders)
	assert.Equal(t, []siteapi.SiteOrdersInCurrency{{Currency: "USD", Orders: 1}}, revenue.Current.OtherCurrencyOrders)
	assert.Equal(t, map[string]siteapi.MoneyAmount{fixtureDay(env, 3): "1500", fixtureDay(env, 2): "-125", fixtureDay(env, 1): "250"}, movedDays(revenue.Series))
}

// The same Orders, once the Owner has chosen to report in dollars: each keeps the currency it came in.
func TestAnotherReportingCurrencySelectsOtherOrders(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	// test writes: a sequence under test, the choice of the currency after the Orders came.
	_, err := testhelper.Module[*workspaces.Module](env).SetRevenueSettings(t.Context(), env.DB.Scoped(fixtures.TakingsGinzaID),
		workspaces.SetRevenueSettingsInput{ReportingCurrency: new("USD")})
	require.NoError(t, err)
	wanda := env.SiteActor(t, fixtures.TakingsOwnerWandaEmail)
	params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.TakingsGinzaID)}

	revenue, err := wanda.SiteAnalyticsRevenue(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.MoneyAmount("19.99"), revenue.Current.Total)
	assert.Equal(t, int32(1), revenue.Current.Orders)
	assert.Equal(t, []siteapi.SiteOrdersInCurrency{{Currency: "JPY", Orders: 1}}, revenue.Current.OtherCurrencyOrders)
	assert.Equal(t, map[string]siteapi.MoneyAmount{fixtureDay(env, 4): "19.99"}, movedDays(revenue.Series))
}

// Both Orders of Takings Tokyo came on 10 March in UTC: at 23:00 of that day in Tokyo, and at 01:00 of the next.
func TestRevenueIsBucketedByTheReportDayOfTheWorkspaceTimeZone(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return time.Date(2026, 3, 14, 12, 0, 0, 0, time.UTC) }))
	wanda := env.SiteActor(t, fixtures.TakingsOwnerWandaEmail)
	params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.TakingsTokyoID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)}

	revenue, err := wanda.SiteAnalyticsRevenue(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, map[string]siteapi.MoneyAmount{"2026-03-10": "40.00", "2026-03-11": "100.00"}, movedDays(revenue.Series))
}

func TestRevenueIsUnsetUntilTheFirstOrder(t *testing.T) {
	env := testhelper.Setup(t)
	sam := env.SiteActor(t, fixtures.ShopfrontMemberSamEmail)
	params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.SqShopfrontNewID)}

	revenue, err := sam.SiteAnalyticsRevenue(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, revenue.ReportingCurrency.Null)
	assert.True(t, revenue.FirstOrderAt.Null)
	assert.Equal(t, []siteapi.SiteOrdersInCurrency{}, revenue.Current.OtherCurrencyOrders, "a list, empty, not null")
	assert.Equal(t, []siteapi.SiteOrdersInCurrency{}, revenue.Previous.OtherCurrencyOrders, "a list, empty, not null")
}

func TestTheFirstOrderCountsInItsCurrency(t *testing.T) {
	env := testhelper.Setup(t)
	buyers := newOrderFeed(t, env, fixtures.SqShopfrontNewID)
	firstAt := noonDaysAgo(2)
	buyers.record(orderFact("first", firstAt, "Order Completed", orderIn("A-1", "10.00", "EUR")))
	buyers.record(orderFact("second", noonDaysAgo(1), "Order Completed", orderIn("A-2", "500", "JPY")))
	sam := env.SiteActor(t, fixtures.ShopfrontMemberSamEmail)
	params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.SqShopfrontNewID)}

	revenue, err := sam.SiteAnalyticsRevenue(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilCurrencyCode("EUR"), revenue.ReportingCurrency)
	assert.WithinDuration(t, firstAt, time.Time(revenue.FirstOrderAt.Value), 0)
	assert.Equal(t, siteapi.MoneyAmount("10.00"), revenue.Current.Total)
	assert.Equal(t, int32(1), revenue.Current.Orders)
	assert.Equal(t, []siteapi.SiteOrdersInCurrency{{Currency: "JPY", Orders: 1}}, revenue.Current.OtherCurrencyOrders)
}

// Shopfront reports in dollars and has sold nothing.
func TestACurrencyChosenBeforeAnyOrderLeavesFirstOrderAtNull(t *testing.T) {
	env := testhelper.Setup(t)
	sam := env.SiteActor(t, fixtures.ShopfrontMemberSamEmail)
	params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.ShopfrontID)}

	revenue, err := sam.SiteAnalyticsRevenue(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilCurrencyCode("USD"), revenue.ReportingCurrency)
	assert.Equal(t, siteapi.MoneyAmount("0.00"), revenue.Current.Total)
	assert.True(t, revenue.FirstOrderAt.Null, "a chosen currency is not an Order")
}

func TestOnlyAMemberOfTheWorkspaceReadsItsRevenue(t *testing.T) {
	env := testhelper.Setup(t)
	oscar := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.ShopfrontID)}

	_, err := oscar.SiteAnalyticsRevenue(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// An order of someone new counts and belongs to the Contact its Event claims (ADR 0396).
func TestAnOrderOfAnUnknownContactCountsAndIsTheNewContacts(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ShopfrontID, apitokens.ScopeEventsWrite))
	purchase := orderInput("guest-checkout-1", "Order Completed", orderProps("G-1", "7.25"))
	purchase.Email = externalapi.OptNilEmailAddress{}
	form := &externalapi.RecordEventsInput{Events: []externalapi.EventInput{purchase}}

	// test writes: the intake is the operation under test.
	batch, err := api.EventsCreate(t.Context(), form, externalapi.EventsCreateParams{})

	require.NoError(t, err)
	statuses := lo.Map(batch.Results, func(r externalapi.EventResult, _ int) externalapi.EventResultStatus { return r.Status })
	require.Equal(t, []externalapi.EventResultStatus{externalapi.EventResultStatusAccepted}, statuses)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	guest := env.DB.Scoped(fixtures.ShopfrontID).Contact().Query().Where(contact.SubjectID("guest-checkout-1")).OnlyX(t.Context())
	made := env.DB.Scoped(fixtures.ShopfrontID).Order().Query().Where(order.OrderID("G-1")).OnlyX(t.Context())
	movements := movementsOf(t, env, made)
	assert.Equal(t, new(guest.ID), made.ContactID)
	assert.Equal(t, []string{"completed 7.25 USD"}, movements)
}

func TestErasingTheContactUnlinksItsOrdersAndTheAmountsStay(t *testing.T) {
	env := testhelper.Setup(t)
	wanda := env.SiteActor(t, fixtures.TakingsOwnerWandaEmail)
	params := siteapi.SitePrivacyErasuresCreateParams{WorkspaceID: eid(fixtures.TakingsErasureID)}
	form := &siteapi.SitePrivacyErasureInput{Address: fixtures.ContactTakingsErinEmail}

	err := wanda.SitePrivacyErasuresCreate(t.Context(), form, params)

	require.NoError(t, err)
	erinIsKnown := env.DB.Scoped(fixtures.TakingsErasureID).Contact().Query().Where(contact.Email(fixtures.ContactTakingsErinEmail)).ExistX(t.Context())
	kept := env.DB.Scoped(fixtures.TakingsErasureID).Order().Query().Where(order.OrderID("ERASURE-1")).OnlyX(t.Context())
	movements := movementsOf(t, env, kept)
	assert.False(t, erinIsKnown)
	assert.Nil(t, kept.ContactID)
	assert.Equal(t, []string{"completed 20.00 USD", "updated -12.00 USD"}, movements)
}

// A financial job that waits for its worker survives the erasure. Its identifiers are opaque and its fields cannot expose
// the original subject, destination, arbitrary properties or client ids. Souk's buyer clicked its Broadcast before the
// purchase, and the Order of nobody earns that click nothing.
func TestErasureKeepsTheRevenueOfOrdersStillWaitingForTheirWorker(t *testing.T) {
	env := testhelper.Setup(t)
	buyers := newOrderFeed(t, env, fixtures.SoukID)
	purchase := orderFact("shopper-personal-purchase", time.Time{}, "Order Completed", orderIn("pending-erasure", "20.00", "USD"))
	refund := orderFact("shopper-personal-event", time.Time{}, "Order Refunded", map[string]any{
		"order_id": "pending-erasure", "total": json.Number("5.00"), "currency": "USD", "refund_id": "shopper-personal-refund", "note": "personal note",
	})
	for _, in := range []eventrecording.Input{purchase, refund} {
		in.SubjectID, in.Email, in.Backfill = fixtures.ContactSoukBuyerEmail, new(fixtures.ContactSoukBuyerEmail), false
		buyers.accept(in)
	}
	rita := env.SiteActor(t, fixtures.RevenueOwnerRitaEmail)
	params := siteapi.SitePrivacyErasuresCreateParams{WorkspaceID: eid(fixtures.SoukID)}
	form := &siteapi.SitePrivacyErasureInput{Address: fixtures.ContactSoukBuyerEmail}

	err := rita.SitePrivacyErasuresCreate(t.Context(), form, params)

	require.NoError(t, err)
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
	kept := env.DB.Scoped(fixtures.SoukID).Order().Query().Where(order.OrderID("pending-erasure")).OnlyX(t.Context())
	movements := movementsOf(t, env, kept)
	assert.Nil(t, kept.ContactID)
	assert.Nil(t, kept.BroadcastID)
	assert.Equal(t, []string{"completed 20.00 USD", "refunded -5.00 USD"}, movements)
}
