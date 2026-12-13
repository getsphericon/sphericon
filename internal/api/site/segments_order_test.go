package site_test

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The order test of a Condition (ADR 0162), measures count and last: in Acme, Alice has one Order
// from the fixtures, placed 200 days ago; no other Contact of Acme has one. The shop's Events make
// the Orders, performed by the orders job.

// orderCount is an order test of a count.
func orderCount(operator string, times int, withinDays string) string {
	return `{"kind":"order","test":{"measure":"count","operator":"` + operator + `","times":` + strconv.Itoa(times) + withinDays + `}}`
}

// orderLast is an order test of the last Order.
func orderLast(when string) string {
	return `{"kind":"order","test":{"measure":"last","when":` + when + `}}`
}

func within(days int) string { return `,"withinDays":` + strconv.Itoa(days) }

func placed(s shop, id, total string, daysAgo int, extra ...string) {
	s.t.Helper()
	s.at(noonDaysAgo(daysAgo), "Order Completed", orderProps(id, total, extra...))
}

func TestAnOrderCountSkipsACancelledOrderAndCountsEveryPaidOne(t *testing.T) {
	env, s := setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	placed(s, "P-1", "100", 3)
	placed(s, "P-2", "50", 2)
	placed(s, "P-3", "500", 1)
	s.at(noonDaysAgo(1).Add(time.Hour), "Order Cancelled", map[string]string{"order_id": `"P-3"`})
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	// Alice's fixture Order and the two paid ones.
	three := previewCountIn(t, c, fixtures.AcmeID, orderCount("atLeast", 3, ""))
	four := previewCountIn(t, c, fixtures.AcmeID, orderCount("atLeast", 4, ""))

	assert.Equal(t, int32(1), three)
	assert.Equal(t, int32(0), four, "the cancelled Order counts in nothing")
}

func TestNoOrderInNinetyDaysMatchesWhoseLastOrderIsOlderAndWhoNeverOrdered(t *testing.T) {
	env, s := setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	everyone := previewCountIn(t, c, fixtures.AcmeID, orderCount("atLeast", 0, ""))
	lapsed := previewCountIn(t, c, fixtures.AcmeID, orderCount("atMost", 0, within(90)))
	placed(s, "L-1", "10", 120)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	stillLapsed := previewCountIn(t, c, fixtures.AcmeID, orderCount("atMost", 0, within(90)))
	placed(s, "L-2", "10", 5)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	bought := previewCountIn(t, c, fixtures.AcmeID, orderCount("atMost", 0, within(90)))

	assert.Equal(t, everyone, lapsed, "Alice's Order is 200 days old and the others never ordered")
	assert.Equal(t, everyone, stillLapsed, "an Order 120 days old is outside the window")
	assert.Equal(t, everyone-1, bought)
}

func TestAFullyRefundedOrderAndAnOrderInAnotherCurrencyStillCount(t *testing.T) {
	env, s := setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	placed(s, "R-1", "100", 3)
	s.at(noonDaysAgo(2), "Order Refunded", map[string]string{"order_id": `"R-1"`, "refund_id": `"rf-1"`, "total": "100"})
	s.at(noonDaysAgo(1), "Order Completed", map[string]string{"order_id": `"R-2"`, "total": "20", "currency": `"EUR"`})
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	atLeastThree := previewCountIn(t, c, fixtures.AcmeID, orderCount("atLeast", 3, ""))
	lastWithin := previewCountIn(t, c, fixtures.AcmeID, orderLast(`{"kind":"withinLast","days":2}`))

	assert.Equal(t, int32(1), atLeastThree, "the fixture Order, the refunded one and the euro one")
	assert.Equal(t, int32(1), lastWithin, "the euro Order was placed a day ago")
}

func TestTheLastOrderIsReadAtItsPlacementNotWhenItWasRecorded(t *testing.T) {
	env, s := setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	placed(s, "T-1", "10", 120)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	sixtyDaysAgo := noonDaysAgo(60).Format(time.RFC3339)

	before := previewCountIn(t, c, fixtures.AcmeID, orderLast(`{"kind":"moment","operator":"before","at":"`+sixtyDaysAgo+`"}`))
	after := previewCountIn(t, c, fixtures.AcmeID, orderLast(`{"kind":"moment","operator":"after","at":"`+sixtyDaysAgo+`"}`))
	within := previewCountIn(t, c, fixtures.AcmeID, orderLast(`{"kind":"withinLast","days":90}`))

	assert.Equal(t, int32(1), before)
	assert.Equal(t, int32(0), after, "recorded today, placed 120 days ago")
	assert.Equal(t, int32(0), within)
}

func TestAnOrderTestIsStoredAndListsItsMembers(t *testing.T) {
	env, s := setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	placed(s, "S-1", "10", 3)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	seg, err := c.SiteSegmentsCreate(t.Context(), &siteapi.CreateSegmentInput{
		Name: "Repeat buyers", Condition: oneLeaf(t, orderCount("atLeast", 2, "")),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	page, err := c.SiteSegmentContactsList(t.Context(), siteapi.SiteSegmentContactsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), SegmentId: seg.ID})
	require.NoError(t, err)

	emails := lo.Map(page.Items, func(ct siteapi.SiteContactResource, _ int) string { return ct.Email })
	assert.Equal(t, []string{fixtures.ContactAliceEmail}, emails)
}

// The revenue measure (ADR 0162): the net revenue of the Orders in one currency, in its minor unit.
// Alice's fixture Order is 49.99 USD placed 200 days ago, so the tests of a window leave it out.

// orderRevenue is an order test of the revenue in currency, bounded by amount minor units.
func orderRevenue(operator string, amount int, currency, withinDays string) string {
	return `{"kind":"order","test":{"measure":"revenue","operator":"` + operator + `","amount":` + strconv.Itoa(amount) +
		`,"currency":"` + currency + `"` + withinDays + `}}`
}

func TestARevenueTestSumsThePaidOrdersAndSkipsTheCancelledOne(t *testing.T) {
	env, s := setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	placed(s, "V-1", "100", 3)
	placed(s, "V-2", "50", 2)
	placed(s, "V-3", "500", 1)
	s.at(noonDaysAgo(1).Add(time.Hour), "Order Cancelled", map[string]string{"order_id": `"V-3"`})
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	enough := previewCountIn(t, c, fixtures.AcmeID, orderRevenue("atLeast", 15000, "USD", within(30)))
	tooMuch := previewCountIn(t, c, fixtures.AcmeID, orderRevenue("atLeast", 20000, "USD", within(30)))

	assert.Equal(t, int32(1), enough)
	assert.Equal(t, int32(0), tooMuch, "the cancelled Order adds nothing")
}

func TestARevenueTestSumsOnlyTheOrdersInItsCurrency(t *testing.T) {
	env, s := setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	placed(s, "C-1", "100", 3)
	s.at(noonDaysAgo(2), "Order Completed", map[string]string{"order_id": `"C-2"`, "total": "70", "currency": `"EUR"`})
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	usdTooMuch := previewCountIn(t, c, fixtures.AcmeID, orderRevenue("atLeast", 17000, "USD", within(30)))
	usd := previewCountIn(t, c, fixtures.AcmeID, orderRevenue("atLeast", 10000, "USD", within(30)))
	eur := previewCountIn(t, c, fixtures.AcmeID, orderRevenue("atLeast", 7000, "EUR", within(30)))
	eurTooMuch := previewCountIn(t, c, fixtures.AcmeID, orderRevenue("atLeast", 7001, "EUR", within(30)))

	assert.Equal(t, int32(0), usdTooMuch, "the euro Order is in no USD sum")
	assert.Equal(t, int32(1), usd)
	assert.Equal(t, int32(1), eur)
	assert.Equal(t, int32(0), eurTooMuch)
}

func TestARefundAfterTheWindowLowersTheRevenueOfAnOrderPlacedInIt(t *testing.T) {
	env, s := setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	placed(s, "W-1", "100", 20)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	before := previewCountIn(t, c, fixtures.AcmeID, orderRevenue("atLeast", 10000, "USD", within(10)))
	s.at(noonDaysAgo(1), "Order Refunded", map[string]string{"order_id": `"W-1"`, "refund_id": `"rf-w"`, "total": "40"})
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	full := previewCountIn(t, c, fixtures.AcmeID, orderRevenue("atLeast", 6001, "USD", within(30)))
	net := previewCountIn(t, c, fixtures.AcmeID, orderRevenue("atLeast", 6000, "USD", within(30)))

	assert.Equal(t, int32(0), before, "the Order was placed outside 10 days")
	assert.Equal(t, int32(0), full, "the refund took 40 off, which leaves 60")
	assert.Equal(t, int32(1), net)
}

func TestARevenueTestKeepsItsMembersWhenTheReportingCurrencyChanges(t *testing.T) {
	env, s := setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	placed(s, "K-1", "100", 3)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	before := previewCountIn(t, c, fixtures.AcmeID, orderRevenue("atLeast", 10000, "USD", within(30)))

	// test writes: the switch of the Reporting currency from the one the first Order set is what the Segment must survive.
	chooseCurrency(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "EUR")
	after := previewCountIn(t, c, fixtures.AcmeID, orderRevenue("atLeast", 10000, "USD", within(30)))

	assert.Equal(t, int32(1), before)
	assert.Equal(t, before, after)
}

func TestASaveRefusesARevenueBoundWithoutACurrencyANegativeOneAndAMalformedCurrency(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	save := func(leaf string) error {
		_, err := c.SiteSegmentsCreate(t.Context(), &siteapi.CreateSegmentInput{Name: "Big spenders", Condition: oneLeaf(t, leaf)},
			siteapi.SiteSegmentsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
		return err
	}

	for name, leaf := range map[string]string{
		"empty currency": orderRevenue("atLeast", 100, "", ""), "negative": orderRevenue("atLeast", -1, "USD", ""),
		"lowercase": orderRevenue("atLeast", 1, "usd", ""), "long": orderRevenue("atLeast", 1, "USDX", ""),
	} {
		t.Run(name, func(t *testing.T) { testhelper.SiteRefusal(t, save(leaf), http.StatusBadRequest) })
	}
	assert.NoError(t, save(orderRevenue("atLeast", 0, "USD", within(7))))
}
