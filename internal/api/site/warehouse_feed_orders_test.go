package site_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	integrationwarehouse "github.com/getsphericon/integrations/warehouse"
	"github.com/samber/lo"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/analyticsremoval"
	"github.com/getsphericon/sphericon/ent/contact"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

// startFeedOf turns the feed of the Workspace on as its Owner and runs the first load.
func (d *feedDriver) startFeedOf(ownerEmail string, workspaceID int64) {
	d.t.Helper()
	d.settleOrders(workspaceID)
	owner := d.env.SiteActor(d.t, ownerEmail)
	workspace := testhelper.EID[siteapi.EntityID](workspaceID)
	_, err := turnOnFeed(d.t, owner, workspace, connectDatabase(d.t, owner, workspace, feedDatabase))
	require.NoError(d.t, err)
	d.work()
}

// nextLoadOfOrders is nextLoad for what was written of the Orders of the Workspace.
func (d *feedDriver) nextLoadOfOrders(workspaceID int64) {
	d.t.Helper()
	d.settleOrders(workspaceID)
	d.sweep(feedInterval)
}

// settleOrders is settle for the Orders of the Workspace, their movements, its ad spend and its removals. The Events
// they were read from are written before them.
func (d *feedDriver) settleOrders(workspaceID int64) {
	d.t.Helper()
	s := d.env.DB.Scoped(workspaceID)
	orders, err := s.Order().Query().All(d.t.Context())
	require.NoError(d.t, err)
	movements, err := s.OrderMovement().Query().All(d.t.Context())
	require.NoError(d.t, err)
	removals, err := d.env.Unscoped.AnalyticsRemoval.Query().Where(analyticsremoval.WorkspaceID(workspaceID)).All(d.t.Context())
	require.NoError(d.t, err)
	spent, err := s.AdSpend().Query().All(d.t.Context())
	require.NoError(d.t, err)
	stamps := lo.Map(orders, func(o *ent.Order, _ int) uint64 { return o.WrittenXid })
	stamps = append(stamps, lo.Map(movements, func(m *ent.OrderMovement, _ int) uint64 { return m.WrittenXid })...)
	stamps = append(stamps, lo.Map(spent, func(row *ent.AdSpend, _ int) uint64 { return row.WrittenXid })...)
	stamps = append(stamps, lo.Map(removals, func(r *ent.AnalyticsRemoval, _ int) uint64 { return r.WrittenXid })...)
	require.EventuallyWithT(d.t, func(c *assert.CollectT) {
		horizon, err := postgres.SafeHorizon(d.t.Context(), d.env.Unscoped)
		require.NoError(c, err)
		assert.Less(c, lo.Max(stamps), horizon)
	}, 10*time.Second, 10*time.Millisecond)
}

// orderRow is the Order of the shop's id in the customer's database.
func (d *feedDriver) orderRow(externalID string) map[string]any {
	d.t.Helper()
	row, found := lo.Find(d.database().Rows("orders"), func(row map[string]any) bool { return row["external_id"] == externalID })
	require.True(d.t, found, externalID)
	return row
}

func rowIDs(rows []map[string]any) []int64 {
	return lo.Map(rows, func(row map[string]any, _ int) int64 {
		id, _ := row["id"].(int64)
		return id
	})
}

// shopFeed is the feed of Shopfront, whose figures are the Orders a test sends.
type shopFeed struct {
	*feedDriver

	shop   shop
	member *siteapi.Client
}

func newShopFeed(t *testing.T) shopFeed {
	t.Helper()
	d := newFeedDriver(t)
	return shopFeed{feedDriver: d, shop: newShopfront(t, d.env), member: d.env.SiteActor(t, fixtures.ShopfrontMemberSamEmail)}
}

// send backfills an order Event dated days ago and works it into the Orders.
func (f shopFeed) send(days int, action string, props map[string]string) {
	f.t.Helper()
	f.shop.at(noonDaysAgo(days), action, props)
	f.env.PerformEnqueuedJobs(f.t, jobs.OrderEventArgs{})
}

func (f shopFeed) start() {
	f.t.Helper()
	f.startFeedOf(fixtures.ShopfrontOwnerSheilaEmail, fixtures.ShopfrontID)
}

func (f shopFeed) load() {
	f.t.Helper()
	f.nextLoadOfOrders(fixtures.ShopfrontID)
}

// assertRevenue fails unless the app reports want for its period, and the movements in the customer's
// database add up to what the app reports, in its currency and over its days.
func (f shopFeed) assertRevenue(want string) {
	f.t.Helper()
	reported := revenue(f.t, f.member, siteapi.OptSiteAnalyticsRange{})
	require.EqualValues(f.t, want, reported.Current.Total)
	sum := decimal.Zero
	for _, row := range f.database().Rows("order_movements") {
		at, _ := row["occurred_at"].(time.Time)
		day := at.Format(time.DateOnly)
		if row["currency"] != string(reported.ReportingCurrency.Value) || day < reported.Current.From || day > reported.Current.To {
			continue
		}
		amount, _ := row["amount"].(string)
		sum = sum.Add(decimal.RequireFromString(amount))
	}
	assert.Equal(f.t, string(reported.Current.Total), sum.StringFixed(2))

	stored, err := f.env.DB.Scoped(fixtures.ShopfrontID).OrderMovement().Query().All(f.t.Context())
	require.NoError(f.t, err)
	assert.ElementsMatch(f.t, lo.Map(stored, func(m *ent.OrderMovement, _ int) int64 { return m.ID }),
		rowIDs(f.database().Rows("order_movements")))
}

func TestSiteWarehouseFeedRevenueAgreesWithTheApps(t *testing.T) {
	f := newShopFeed(t)
	f.send(5, "Order Completed", orderProps("A-1", "100.10", "products", `[{"product_id":"sku-1","price":50.05,"quantity":2}]`))
	f.send(5, "Order Completed", orderProps("B-1", "0.20"))
	// The largest amount the app takes, which a binary float would not add up.
	f.send(4, "Order Completed", orderProps("C-1", "1234567890123.45"))
	f.send(4, "Order Completed", orderProps("Y-1", "500", "currency", `"JPY"`))
	f.start()
	f.assertRevenue("1234567890223.75")

	order := f.orderRow("A-1")
	assert.Equal(t, "USD", order["currency"])
	assert.NotNil(t, order["contact_id"])
	assert.Nil(t, order["broadcast_id"])
	assert.Nil(t, order["credited_click_at"])
	lines, _ := order["lines"].([]json.RawMessage)
	listed, err := json.Marshal(lines)
	require.NoError(t, err)
	assert.JSONEq(t, `[{"product_id":"sku-1","price":50.05,"quantity":2}]`, string(listed))
	large := f.orderRow("C-1")
	movement, found := lo.Find(f.database().Rows("order_movements"), func(row map[string]any) bool { return row["order_id"] == large["id"] })
	require.True(t, found)
	assert.Equal(t, "1234567890123.45", movement["amount"])

	f.send(3, "Order Updated", orderProps("A-1", "130.20"))
	f.load()
	f.assertRevenue("1234567890253.85")

	f.send(2, "Order Refunded", orderProps("A-1", "10.05"))
	f.load()
	f.assertRevenue("1234567890243.80")

	f.send(2, "Order Cancelled", orderProps("B-1", "0.20"))
	f.load()
	f.assertRevenue("1234567890243.60")

	// A refund that arrives late restates the Order: the movements after it are deleted and written anew.
	before := rowIDs(f.database().Rows("order_movements"))
	f.send(4, "Order Refunded", orderProps("A-1", "0.10"))
	f.load()
	f.assertRevenue("1234567890243.50")
	gone, _ := lo.Difference(before, rowIDs(f.database().Rows("order_movements")))
	assert.NotEmpty(t, gone)
}

func TestSiteWarehouseFeedKeepsTheRevenueOfAnErasedBuyer(t *testing.T) {
	f := newShopFeed(t)
	f.send(3, "Order Completed", orderProps("A-1", "100.00"))
	f.send(2, "Order Completed", orderProps("B-1", "40.50"))
	f.send(1, "Order Refunded", orderProps("A-1", "10.00"))
	f.start()
	f.assertRevenue("130.50")
	scope := f.env.DB.Scoped(fixtures.ShopfrontID)
	buyer, err := scope.Contact().Query().Where(contact.Email(fixtures.ContactAliceEmail)).OnlyID(t.Context())
	require.NoError(t, err)
	before := f.database().Rows("orders")
	require.ElementsMatch(t, []any{"A-1", "B-1"}, lo.Map(before, func(row map[string]any, _ int) any { return row["external_id"] }))
	for _, row := range before {
		require.Equal(t, buyer, row["contact_id"])
	}

	// test writes: the Erasure of a buyer is the subject
	err = testhelper.Module[*contacterasure.UseCase](f.env).Erase(t.Context(), scope,
		contacterasure.Identifier{ContactID: buyer}, contacterasure.Requester{Kind: contactevents.RequestedByAPIToken, ID: 1})
	require.NoError(t, err)
	f.load()

	f.assertRevenue("130.50")
	// The removal by Contact took the Orders out, and they arrived again without the person.
	after := f.database().Rows("orders")
	assert.Equal(t, rowIDs(before), rowIDs(after))
	for i, row := range after {
		assert.Nil(t, row["contact_id"])
		assert.Greater(t, row["version"], before[i]["version"])
	}
	// No table of the database names the person, whichever the feed has.
	for _, table := range lo.Filter(integrationwarehouse.Tables(), func(table *v1.WarehouseTable, _ int) bool {
		return table.GetContactColumn() != ""
	}) {
		for _, row := range f.database().Rows(table.GetName()) {
			assert.NotEqual(t, buyer, row[table.GetContactColumn()], table.GetName())
		}
	}
}

// Numbers no float64 holds, through the whole way in: an id above 2^53 among an Event's own properties,
// and a price of more than 17 digits in a line.
func TestSiteWarehouseFeedSendsNumbersAsTheyWereSent(t *testing.T) {
	const id, price = "9007199254740993", "1234567890.123456789"
	// A json.Number keeps every digit of the price.
	line := func(sku string) string {
		return testhelper.Document(t, []any{map[string]any{"product_id": sku, "price": json.Number(price)}})
	}
	f := newShopFeed(t)
	f.send(2, "Order Completed", orderProps("A-1", "10.00",
		"external_ref", id, "products", line("sku-1")))
	// An update that arrives before its completion waits, with its lines, until the Order is there.
	f.send(1, "Order Updated", orderProps("H-1", "10.00", "products", line("sku-2")))
	f.send(2, "Order Completed", orderProps("H-1", "10.00"))
	f.start()

	for _, externalID := range []string{"A-1", "H-1"} {
		lines, _ := f.orderRow(externalID)["lines"].([]json.RawMessage)
		listed, err := json.Marshal(lines)
		require.NoError(t, err)
		assert.Contains(t, string(listed), `"price":`+price, externalID)
	}
	sent := lo.Map(f.database().Rows("events"), func(row map[string]any, _ int) string {
		properties, _ := row["properties"].(json.RawMessage)
		return string(properties)
	})
	assert.Contains(t, strings.Join(sent, "\n"), `"external_ref":`+id)
}

// Souk's buyer clicked the Broadcast before ordering, so the Order is credited to it until the buyer
// refuses tracking.
func TestSiteWarehouseFeedDropsACreditThatARefusalOfTrackingWithdrew(t *testing.T) {
	d := newFeedDriver(t)
	api := d.env.ExternalWithToken(t, d.env.ScopedBearerFor(t, fixtures.SoukID, apitokens.ScopeEventsWrite, apitokens.ScopeContactsWrite))
	const buyer = fixtures.ContactSoukBuyerEmail
	in := orderInput(buyer, "Order Completed", orderProps("S-1", "100"))
	in.Email = externalapi.NewOptNilEmailAddress(buyer)
	in.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(d.env.FixturesNow().Add(-48 * time.Hour)))
	shop{t: t, api: api}.backfill(in)
	d.env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	d.startFeedOf(fixtures.RevenueOwnerRitaEmail, fixtures.SoukID)
	credited := d.orderRow("S-1")
	require.EqualValues(t, fixtures.BroadcastSoukID, credited["broadcast_id"])
	require.Equal(t, "email", credited["credited_channel"])
	require.NotNil(t, credited["credited_click_at"])

	// test writes: the refusal of tracking recorded over the API is the withdrawal under test
	_, err := testhelper.RecordTracking(t.Context(), api, externalapi.EngagementTrackingStateDenied, &externalapi.RecordEngagementTrackingInput{
		Channel: externalapi.EngagementTrackingChannelEmail, Destination: buyer,
	})
	require.NoError(t, err)
	d.env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})
	d.nextLoadOfOrders(fixtures.SoukID)

	row := d.orderRow("S-1")
	assert.Equal(t, credited["id"], row["id"])
	for _, column := range []string{"broadcast_id", "automation_id", "credited_channel", "credited_click_at"} {
		assert.Nil(t, row[column], column)
	}
}
