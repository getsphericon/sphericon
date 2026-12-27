package site_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The order test of a Condition (ADR 0162), measures count and last: each test reads a Workspace of
// its own (SegOrders... in workspaces.yml) whose Alice has one Order placed 200 days ago, beside the
// Orders the test names, as the shop's Events leave them.

// orderCount is an order test of a count.
func orderCount(operator string, times int, withinDays string) string {
	return `{"kind":"order","test":{"measure":"count","operator":"` + operator + `","times":` + strconv.Itoa(times) + withinDays + `}}`
}

// orderLast is an order test of the last Order.
func orderLast(when string) string {
	return `{"kind":"order","test":{"measure":"last","when":` + when + `}}`
}

func within(days int) string { return `,"withinDays":` + strconv.Itoa(days) }

func TestAnOrderCountSkipsACancelledOrderAndCountsEveryPaidOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SegOrdersCancelledMemberEmail)
	const ws = fixtures.SegOrdersCancelledID

	// Alice's old Order and the two paid ones; the third was cancelled.
	three := previewCountIn(t, c, ws, orderCount("atLeast", 3, ""))
	four := previewCountIn(t, c, ws, orderCount("atLeast", 4, ""))

	assert.Equal(t, int32(1), three)
	assert.Equal(t, int32(0), four, "the cancelled Order counts in nothing")
}

func TestNoOrderInNinetyDaysMatchesWhoseLastOrderIsOlderAndWhoNeverOrdered(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SegOrdersLapsedMemberEmail)
	const ws = fixtures.SegOrdersLapsedID

	// Alice's last Order is 200 days old, Bob's 120, Cleo's 5 and Dan never ordered.
	everyone := previewCountIn(t, c, ws, orderCount("atLeast", 0, ""))
	lapsed := previewCountIn(t, c, ws, orderCount("atMost", 0, within(90)))

	assert.Equal(t, int32(4), everyone)
	assert.Equal(t, int32(3), lapsed, "only Cleo's Order is inside the window: 200 and 120 days are outside it, and Dan never ordered")
}

func TestAFullyRefundedOrderAndAnOrderInAnotherCurrencyStillCount(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SegOrdersRefundedEuroMemberEmail)
	const ws = fixtures.SegOrdersRefundedEuroID

	atLeastThree := previewCountIn(t, c, ws, orderCount("atLeast", 3, ""))
	lastWithin := previewCountIn(t, c, ws, orderLast(`{"kind":"withinLast","days":2}`))

	assert.Equal(t, int32(1), atLeastThree, "the old Order, the refunded one and the euro one")
	assert.Equal(t, int32(1), lastWithin, "the euro Order was placed a day ago")
}

func TestTheLastOrderIsReadAtItsPlacementNotWhenItWasRecorded(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SegOrdersRecordedMemberEmail)
	const ws = fixtures.SegOrdersRecordedID
	sixtyDaysAgo := reportDay(60)

	before := previewCountIn(t, c, ws, orderLast(`{"kind":"moment","operator":"before","day":"`+sixtyDaysAgo+`"}`))
	after := previewCountIn(t, c, ws, orderLast(`{"kind":"moment","operator":"after","day":"`+sixtyDaysAgo+`"}`))
	within := previewCountIn(t, c, ws, orderLast(`{"kind":"withinLast","days":90}`))

	assert.Equal(t, int32(1), before)
	assert.Equal(t, int32(0), after, "recorded today, placed 120 days ago")
	assert.Equal(t, int32(0), within)
}

func TestAnOrderTestIsStoredAndListsItsMembers(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SegOrdersStoredMemberEmail)
	const ws = fixtures.SegOrdersStoredID

	seg, err := c.SiteSegmentsCreate(t.Context(), &siteapi.CreateSegmentInput{
		Name: "Repeat buyers", Condition: oneLeaf(t, orderCount("atLeast", 2, "")),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](ws)})
	require.NoError(t, err)
	page, err := c.SiteSegmentContactsList(t.Context(), siteapi.SiteSegmentContactsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](ws), SegmentID: seg.ID})
	require.NoError(t, err)

	emails := lo.Map(page.Items, func(ct siteapi.SiteContactResource, _ int) string { return ct.Email })
	assert.Equal(t, []string{fixtures.ContactSegOrdersStoredAliceEmail}, emails)
}

// The revenue measure (ADR 0162): the net revenue of the Orders in one currency.
// Alice's fixture Order is 49.99 USD placed 200 days ago, so the tests of a window leave it out.

// orderRevenue is an order test of the revenue in currency, bounded by amount.
func orderRevenue(operator, amount, currency, withinDays string) string {
	return `{"kind":"order","test":{"measure":"revenue","operator":"` + operator + `","amount":"` + amount +
		`","currency":"` + currency + `"` + withinDays + `}}`
}

func TestARevenueTestSumsThePaidOrdersAndSkipsTheCancelledOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SegOrdersRevenueMemberEmail)
	const ws = fixtures.SegOrdersRevenueID

	enough := previewCountIn(t, c, ws, orderRevenue("atLeast", "150.00", "USD", within(30)))
	tooMuch := previewCountIn(t, c, ws, orderRevenue("atLeast", "200.00", "USD", within(30)))

	assert.Equal(t, int32(1), enough)
	assert.Equal(t, int32(0), tooMuch, "the cancelled Order adds nothing")
}

func TestARevenueTestSumsOnlyTheOrdersInItsCurrency(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SegOrdersCurrenciesMemberEmail)
	const ws = fixtures.SegOrdersCurrenciesID

	usdTooMuch := previewCountIn(t, c, ws, orderRevenue("atLeast", "170.00", "USD", within(30)))
	usd := previewCountIn(t, c, ws, orderRevenue("atLeast", "100.00", "USD", within(30)))
	eur := previewCountIn(t, c, ws, orderRevenue("atLeast", "70.00", "EUR", within(30)))
	eurTooMuch := previewCountIn(t, c, ws, orderRevenue("atLeast", "70.01", "EUR", within(30)))

	assert.Equal(t, int32(0), usdTooMuch, "the euro Order is in no USD sum")
	assert.Equal(t, int32(1), usd)
	assert.Equal(t, int32(1), eur)
	assert.Equal(t, int32(0), eurTooMuch)
}

func TestARefundAfterTheWindowLowersTheRevenueOfAnOrderPlacedInIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SegOrdersLateRefundMemberEmail)
	const ws = fixtures.SegOrdersLateRefundID
	// The Order was placed 20 days ago and refunded 40 yesterday.
	before := previewCountIn(t, c, ws, orderRevenue("atLeast", "100.00", "USD", within(10)))

	full := previewCountIn(t, c, ws, orderRevenue("atLeast", "60.01", "USD", within(30)))
	net := previewCountIn(t, c, ws, orderRevenue("atLeast", "60.00", "USD", within(30)))

	assert.Equal(t, int32(0), before, "the Order was placed outside 10 days")
	assert.Equal(t, int32(0), full, "the refund took 40 off, which leaves 60")
	assert.Equal(t, int32(1), net)
}

func TestARevenueTestKeepsItsMembersWhenTheReportingCurrencyChanges(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SegOrdersCurrencySwitchMemberEmail)
	const ws = fixtures.SegOrdersCurrencySwitchID
	before := previewCountIn(t, c, ws, orderRevenue("atLeast", "100.00", "USD", within(30)))

	// test writes: the switch of the Reporting currency from USD, the one its Order is in, is what the Segment must survive.
	chooseCurrencyOf(t, env.SiteActor(t, fixtures.SegOrdersCurrencySwitchOwnerEmail), ws, "EUR")
	after := previewCountIn(t, c, ws, orderRevenue("atLeast", "100.00", "USD", within(30)))

	assert.Equal(t, int32(1), before)
	assert.Equal(t, before, after)
}

func TestASaveRefusesARevenueBoundWithoutACurrencyANegativeOneAndAMalformedCurrency(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	save := func(leaf string) error {
		_, err := c.SiteSegmentsCreate(t.Context(), &siteapi.CreateSegmentInput{Name: "Big spenders", Condition: oneLeaf(t, leaf)},
			siteapi.SiteSegmentsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
		return err
	}

	for name, leaf := range map[string]string{
		"empty currency": orderRevenue("atLeast", "1.00", "", ""), "negative": orderRevenue("atLeast", "-0.01", "USD", ""),
		"lowercase": orderRevenue("atLeast", "0.01", "usd", ""), "long": orderRevenue("atLeast", "0.01", "USDX", ""),
		"unknown currency": orderRevenue("atLeast", "1", "QQQ", ""), "withdrawn currency": orderRevenue("atLeast", "1", "HRK", ""),
		"more places than USD has": orderRevenue("atLeast", "1.001", "USD", ""), "decimals of a yen": orderRevenue("atLeast", "1.5", "JPY", ""),
		"no decimal": orderRevenue("atLeast", "1e3", "USD", ""),
	} {
		t.Run(name, func(t *testing.T) { testhelper.SiteRefusal(t, save(leaf), http.StatusBadRequest) })
	}
	assert.NoError(t, save(orderRevenue("atLeast", "0.00", "USD", within(7))))
}
