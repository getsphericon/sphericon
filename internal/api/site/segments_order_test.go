package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The order test of a Condition (ADR 0162): each test reads a Workspace of its own (SegOrders... in
// workspaces.yml) whose Alice has one Order placed 200 days ago, beside the Orders the test names, as
// the shop's Events leave them.

// orderTest is an order leaf that measures test.
func orderTest(t *testing.T, test siteapi.OrderTestInputSum) string {
	t.Helper()
	return testhelper.JSONOf(t, &siteapi.OrderLeafInput{Kind: siteapi.OrderLeafInputKindOrder, Test: siteapi.OrderTestInput{OneOf: test}})
}

// orderCount is an order test of a count.
func orderCount(t *testing.T, operator siteapi.EventCountOperator, times int32, withinDays siteapi.OptInt32) string {
	t.Helper()
	return orderTest(t, siteapi.NewOrderCountTestInputOrderTestInputSum(siteapi.OrderCountTestInput{
		Measure: siteapi.OrderCountTestInputMeasureCount, Operator: operator, Times: times, WithinDays: withinDays,
	}))
}

// orderLast is an order test of the last Order.
func orderLast(t *testing.T, when siteapi.OrderLastWhenInputSum) string {
	t.Helper()
	return orderTest(t, siteapi.NewOrderLastTestInputOrderTestInputSum(siteapi.OrderLastTestInput{
		Measure: siteapi.OrderLastTestInputMeasureLast, When: siteapi.OrderLastWhenInput{OneOf: when},
	}))
}

// orderRevenue is an order test of the net revenue in currency, bounded by amount.
func orderRevenue(t *testing.T, amount string, currency siteapi.CurrencyCode, withinDays siteapi.OptInt32) string {
	t.Helper()
	return orderTest(t, siteapi.NewOrderRevenueTestInputOrderTestInputSum(siteapi.OrderRevenueTestInput{
		Measure: siteapi.OrderRevenueTestInputMeasureRevenue, Operator: siteapi.EventCountOperatorAtLeast,
		Amount: amount, Currency: currency, WithinDays: withinDays,
	}))
}

// lastOn is whether the last Order is before or after a day.
func lastOn(operator siteapi.MomentOperator, day time.Time) siteapi.OrderLastWhenInputSum {
	return siteapi.NewMomentTestInputOrderLastWhenInputSum(siteapi.MomentTestInput{Kind: siteapi.MomentTestInputKindMoment, Operator: operator, Day: day})
}

// lastWithin is the last Order of the last days.
func lastWithin(days int32) siteapi.OrderLastWhenInputSum {
	return siteapi.NewWithinLastTestInputOrderLastWhenInputSum(siteapi.WithinLastTestInput{Kind: siteapi.WithinLastTestInputKindWithinLast, Days: days})
}

func within(days int32) siteapi.OptInt32 { return siteapi.NewOptInt32(days) }

// The count of the Orders and the day of the last one.
func TestAnOrderTestReadsTheOrdersOfAContact(t *testing.T) {
	env := testhelper.Setup(t)
	sixtyDaysAgo := noonDaysAgo(60)

	for name, tc := range map[string]struct {
		member      string
		workspaceID int64
		leaf        string
		count       int32
	}{
		// Alice's old Order and the two paid ones; the third was cancelled.
		"every paid Order counts":             {fixtures.SegOrdersCancelledMemberEmail, fixtures.SegOrdersCancelledID, orderCount(t, siteapi.EventCountOperatorAtLeast, 3, siteapi.OptInt32{}), 1},
		"a cancelled Order counts in nothing": {fixtures.SegOrdersCancelledMemberEmail, fixtures.SegOrdersCancelledID, orderCount(t, siteapi.EventCountOperatorAtLeast, 4, siteapi.OptInt32{}), 0},

		// Alice's last Order is 200 days old, Bob's 120, Cleo's 5 and Dan never ordered.
		"no Order or more is everyone": {fixtures.SegOrdersLapsedMemberEmail, fixtures.SegOrdersLapsedID, orderCount(t, siteapi.EventCountOperatorAtLeast, 0, siteapi.OptInt32{}), 4},
		"no Order in 90 days is whose last one is older and who never ordered": {
			fixtures.SegOrdersLapsedMemberEmail, fixtures.SegOrdersLapsedID, orderCount(t, siteapi.EventCountOperatorAtMost, 0, within(90)), 3,
		},

		"a fully refunded Order and one in another currency count": {
			fixtures.SegOrdersRefundedEuroMemberEmail, fixtures.SegOrdersRefundedEuroID, orderCount(t, siteapi.EventCountOperatorAtLeast, 3, siteapi.OptInt32{}), 1,
		},
		"an Order in another currency is a last Order": {
			fixtures.SegOrdersRefundedEuroMemberEmail, fixtures.SegOrdersRefundedEuroID, orderLast(t, lastWithin(2)), 1,
		},

		// Recorded today, placed 120 days ago.
		"the last Order is read at its placement": {
			fixtures.SegOrdersRecordedMemberEmail, fixtures.SegOrdersRecordedID, orderLast(t, lastOn(siteapi.MomentOperatorBefore, sixtyDaysAgo)), 1,
		},
		"not after a day between its placement and its recording": {
			fixtures.SegOrdersRecordedMemberEmail, fixtures.SegOrdersRecordedID, orderLast(t, lastOn(siteapi.MomentOperatorAfter, sixtyDaysAgo)), 0,
		},
		"not in the last days it was recorded in": {
			fixtures.SegOrdersRecordedMemberEmail, fixtures.SegOrdersRecordedID, orderLast(t, lastWithin(90)), 0,
		},
	} {
		t.Run(name, func(t *testing.T) {
			member := env.SiteActor(t, tc.member)
			params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(tc.workspaceID)}

			preview, err := member.SiteSegmentsPreview(t.Context(), previewForm(t, tc.leaf), params)

			require.NoError(t, err)
			assert.Equal(t, tc.count, preview.Count)
		})
	}
}

func TestAStoredOrderTestListsItsMembers(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.SegOrdersStoredMemberEmail)
	params := siteapi.SiteSegmentContactsListParams{WorkspaceID: eid(fixtures.SegOrdersStoredID), SegmentID: eid(fixtures.SegmentStoredRepeatBuyersID)}

	page, err := member.SiteSegmentContactsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []string{fixtures.ContactSegOrdersStoredAliceEmail}, memberEmails(page.Items))
}

// The revenue measure (ADR 0162): the net revenue of the Orders in one currency. Alice's fixture
// Order is 49.99 USD placed 200 days ago, so the tests of a window leave it out.
func TestARevenueTestSumsTheNetRevenueOfTheOrders(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		member      string
		workspaceID int64
		leaf        string
		count       int32
	}{
		"the paid Orders":                  {fixtures.SegOrdersRevenueMemberEmail, fixtures.SegOrdersRevenueID, orderRevenue(t, "150.00", "USD", within(30)), 1},
		"a cancelled Order adds nothing":   {fixtures.SegOrdersRevenueMemberEmail, fixtures.SegOrdersRevenueID, orderRevenue(t, "200.00", "USD", within(30)), 0},
		"the dollars":                      {fixtures.SegOrdersCurrenciesMemberEmail, fixtures.SegOrdersCurrenciesID, orderRevenue(t, "100.00", "USD", within(30)), 1},
		"a euro Order is in no dollar sum": {fixtures.SegOrdersCurrenciesMemberEmail, fixtures.SegOrdersCurrenciesID, orderRevenue(t, "170.00", "USD", within(30)), 0},
		"the euros":                        {fixtures.SegOrdersCurrenciesMemberEmail, fixtures.SegOrdersCurrenciesID, orderRevenue(t, "70.00", "EUR", within(30)), 1},
		"a cent more than the euros":       {fixtures.SegOrdersCurrenciesMemberEmail, fixtures.SegOrdersCurrenciesID, orderRevenue(t, "70.01", "EUR", within(30)), 0},

		// The Order of 100 was placed 20 days ago and refunded 40 yesterday.
		"a refund lowers the Order it is of":       {fixtures.SegOrdersLateRefundMemberEmail, fixtures.SegOrdersLateRefundID, orderRevenue(t, "60.01", "USD", within(30)), 0},
		"what the refund left of it":               {fixtures.SegOrdersLateRefundMemberEmail, fixtures.SegOrdersLateRefundID, orderRevenue(t, "60.00", "USD", within(30)), 1},
		"an Order placed before the window is out": {fixtures.SegOrdersLateRefundMemberEmail, fixtures.SegOrdersLateRefundID, orderRevenue(t, "100.00", "USD", within(10)), 0},
	} {
		t.Run(name, func(t *testing.T) {
			member := env.SiteActor(t, tc.member)
			params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(tc.workspaceID)}

			preview, err := member.SiteSegmentsPreview(t.Context(), previewForm(t, tc.leaf), params)

			require.NoError(t, err)
			assert.Equal(t, tc.count, preview.Count)
		})
	}
}

// SegOrdersCurrencySwitch reports in euros, and the Order was placed in dollars.
func TestARevenueTestReadsItsOwnCurrencyWhateverTheReportingOne(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.SegOrdersCurrencySwitchMemberEmail)
	params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.SegOrdersCurrencySwitchID)}
	form := previewForm(t, orderRevenue(t, "100.00", "USD", within(30)))

	preview, err := member.SiteSegmentsPreview(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, int32(1), preview.Count)
}

func TestASaveTakesARevenueTest(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteSegmentsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewSegmentForm(t, gofakeit.New(1))
	form.Condition = oneLeaf(t, orderRevenue(t, "0.00", "USD", within(7)))

	created, err := mary.SiteSegmentsCreate(t.Context(), form, params)

	require.NoError(t, err)
	sent, stored := testhelper.JSONOf(t, &form.Condition), testhelper.JSONOf(t, &created.Condition)
	assert.JSONEq(t, sent, stored)
}

// The bound of a revenue test is an amount of a currency in use, to the places the currency has.
func TestASaveRefusesARevenueBoundThatIsNoAmountOfItsCurrency(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteSegmentsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}

	for name, leaf := range map[string]string{
		"an unknown currency":           orderRevenue(t, "1", "QQQ", siteapi.OptInt32{}),
		"a withdrawn currency":          orderRevenue(t, "1", "HRK", siteapi.OptInt32{}),
		"more places than a dollar has": orderRevenue(t, "1.001", "USD", siteapi.OptInt32{}),
		"decimals of a yen":             orderRevenue(t, "1.5", "JPY", siteapi.OptInt32{}),
	} {
		t.Run(name, func(t *testing.T) {
			form := fakeNewSegmentForm(t, gofakeit.New(1))
			form.Condition = oneLeaf(t, leaf)

			_, err := mary.SiteSegmentsCreate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		})
	}
}
