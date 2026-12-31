package site_test

import (
	"net/http"
	"strconv"
	"testing"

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

// orderCount is an order test of a count.
func orderCount(operator string, times int, withinDays string) string {
	return `{"kind":"order","test":{"measure":"count","operator":"` + operator + `","times":` + strconv.Itoa(times) + withinDays + `}}`
}

// orderLast is an order test of the last Order.
func orderLast(when string) string {
	return `{"kind":"order","test":{"measure":"last","when":` + when + `}}`
}

// orderRevenue is an order test of the net revenue in currency, bounded by amount.
func orderRevenue(operator, amount, currency, withinDays string) string {
	return `{"kind":"order","test":{"measure":"revenue","operator":"` + operator + `","amount":"` + amount +
		`","currency":"` + currency + `"` + withinDays + `}}`
}

func within(days int) string { return `,"withinDays":` + strconv.Itoa(days) }

// The count of the Orders and the day of the last one.
func TestAnOrderTestReadsTheOrdersOfAContact(t *testing.T) {
	env := testhelper.Setup(t)
	sixtyDaysAgo := reportDay(60)

	for name, tc := range map[string]struct {
		member      string
		workspaceID int64
		leaf        string
		count       int32
	}{
		// Alice's old Order and the two paid ones; the third was cancelled.
		"every paid Order counts":             {fixtures.SegOrdersCancelledMemberEmail, fixtures.SegOrdersCancelledID, orderCount("atLeast", 3, ""), 1},
		"a cancelled Order counts in nothing": {fixtures.SegOrdersCancelledMemberEmail, fixtures.SegOrdersCancelledID, orderCount("atLeast", 4, ""), 0},

		// Alice's last Order is 200 days old, Bob's 120, Cleo's 5 and Dan never ordered.
		"no Order or more is everyone": {fixtures.SegOrdersLapsedMemberEmail, fixtures.SegOrdersLapsedID, orderCount("atLeast", 0, ""), 4},
		"no Order in 90 days is whose last one is older and who never ordered": {
			fixtures.SegOrdersLapsedMemberEmail, fixtures.SegOrdersLapsedID, orderCount("atMost", 0, within(90)), 3,
		},

		"a fully refunded Order and one in another currency count": {
			fixtures.SegOrdersRefundedEuroMemberEmail, fixtures.SegOrdersRefundedEuroID, orderCount("atLeast", 3, ""), 1,
		},
		"an Order in another currency is a last Order": {
			fixtures.SegOrdersRefundedEuroMemberEmail, fixtures.SegOrdersRefundedEuroID, orderLast(`{"kind":"withinLast","days":2}`), 1,
		},

		// Recorded today, placed 120 days ago.
		"the last Order is read at its placement": {
			fixtures.SegOrdersRecordedMemberEmail, fixtures.SegOrdersRecordedID, orderLast(`{"kind":"moment","operator":"before","day":"` + sixtyDaysAgo + `"}`), 1,
		},
		"not after a day between its placement and its recording": {
			fixtures.SegOrdersRecordedMemberEmail, fixtures.SegOrdersRecordedID, orderLast(`{"kind":"moment","operator":"after","day":"` + sixtyDaysAgo + `"}`), 0,
		},
		"not in the last days it was recorded in": {
			fixtures.SegOrdersRecordedMemberEmail, fixtures.SegOrdersRecordedID, orderLast(`{"kind":"withinLast","days":90}`), 0,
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
		"the paid Orders":                  {fixtures.SegOrdersRevenueMemberEmail, fixtures.SegOrdersRevenueID, orderRevenue("atLeast", "150.00", "USD", within(30)), 1},
		"a cancelled Order adds nothing":   {fixtures.SegOrdersRevenueMemberEmail, fixtures.SegOrdersRevenueID, orderRevenue("atLeast", "200.00", "USD", within(30)), 0},
		"the dollars":                      {fixtures.SegOrdersCurrenciesMemberEmail, fixtures.SegOrdersCurrenciesID, orderRevenue("atLeast", "100.00", "USD", within(30)), 1},
		"a euro Order is in no dollar sum": {fixtures.SegOrdersCurrenciesMemberEmail, fixtures.SegOrdersCurrenciesID, orderRevenue("atLeast", "170.00", "USD", within(30)), 0},
		"the euros":                        {fixtures.SegOrdersCurrenciesMemberEmail, fixtures.SegOrdersCurrenciesID, orderRevenue("atLeast", "70.00", "EUR", within(30)), 1},
		"a cent more than the euros":       {fixtures.SegOrdersCurrenciesMemberEmail, fixtures.SegOrdersCurrenciesID, orderRevenue("atLeast", "70.01", "EUR", within(30)), 0},

		// The Order of 100 was placed 20 days ago and refunded 40 yesterday.
		"a refund lowers the Order it is of":       {fixtures.SegOrdersLateRefundMemberEmail, fixtures.SegOrdersLateRefundID, orderRevenue("atLeast", "60.01", "USD", within(30)), 0},
		"what the refund left of it":               {fixtures.SegOrdersLateRefundMemberEmail, fixtures.SegOrdersLateRefundID, orderRevenue("atLeast", "60.00", "USD", within(30)), 1},
		"an Order placed before the window is out": {fixtures.SegOrdersLateRefundMemberEmail, fixtures.SegOrdersLateRefundID, orderRevenue("atLeast", "100.00", "USD", within(10)), 0},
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
	form := previewForm(t, orderRevenue("atLeast", "100.00", "USD", within(30)))

	preview, err := member.SiteSegmentsPreview(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, int32(1), preview.Count)
}

func TestASaveTakesARevenueTest(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteSegmentsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewSegmentForm(t, gofakeit.New(1))
	form.Condition = oneLeaf(t, orderRevenue("atLeast", "0.00", "USD", within(7)))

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
		"an unknown currency":           orderRevenue("atLeast", "1", "QQQ", ""),
		"a withdrawn currency":          orderRevenue("atLeast", "1", "HRK", ""),
		"more places than a dollar has": orderRevenue("atLeast", "1.001", "USD", ""),
		"decimals of a yen":             orderRevenue("atLeast", "1.5", "JPY", ""),
	} {
		t.Run(name, func(t *testing.T) {
			form := fakeNewSegmentForm(t, gofakeit.New(1))
			form.Condition = oneLeaf(t, leaf)

			_, err := mary.SiteSegmentsCreate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		})
	}
}
