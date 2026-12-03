package site_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Revenue per recipient of an Automation's periods by send cohort (ADR 0191): the revenue credited
// to clicks of the messages sent in the period, over the tracked messages sent in it, beside the
// period's revenue dated by its Movements. Lacuna's cart Automation texts the four texters on one
// day; a week later Bea follows her text's link and the shop reports her Order, so her Order is
// earned by last period's texts and dated this period.

// lastWeeksTextsEarnToday has Lacuna's cart Automation text the four texters at the clock's moment,
// moves the clock 8 days on, into the next 7-day period, and has Bea follow her text's link and
// order 20.00 there. It returns when the texts went out.
func lastWeeksTextsEarnToday(t *testing.T, env *testhelper.TestEnv, clock *testhelper.Clock) time.Time {
	t.Helper()
	sent := clock.Now()
	textCarts(t, env, "cart_abandoned",
		fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaBeaPhone, fixtures.ContactLacunaCydPhone, fixtures.ContactLacunaDotPhone)
	clock.Advance(8 * 24 * time.Hour)
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	clock.Advance(time.Minute)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed", shopOrder("B-1", "20.00", "USD"))
	return sent
}

// lacunaCartWeeks reads the current and the previous 7-day period of Lacuna's cart Automation on its
// report.
func lacunaCartWeeks(t *testing.T, env *testhelper.TestEnv) siteapi.AutomationResults {
	t.Helper()
	lena := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	report, err := lena.SiteAutomationReportsGet(t.Context(), siteapi.SiteAutomationReportsGetParams{
		WorkspaceId:  fixtures.LacunaID,
		AutomationId: idStr(fixtures.AutomationLacunaSmsCartID),
		Period:       siteapi.NewOptSiteAutomationReportsGetPeriod(siteapi.SiteAutomationReportsGetPeriod7d),
	})
	require.NoError(t, err)
	return report.Results
}

// Bea's Order counts in last week's figure, over the four texts sent then, and not in this week's,
// which sent nothing; this week's revenue, dated by the Order's Movement, counts it.
func TestAnOrderOfLastPeriodsTextCountsInLastPeriodsFigureAndInThisPeriodsRevenue(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	env.LacunaTwilio(t)
	sent := lastWeeksTextsEarnToday(t, env, clock)

	got := lacunaCartWeeks(t, env)

	assert.Equal(t, siteapi.NewNilCurrencyCode("USD"), got.Previous.RevenuePerRecipient.ReportingCurrency)
	assert.EqualValues(t, 2000, got.Previous.RevenuePerRecipient.Amount)
	assert.EqualValues(t, 4, got.Previous.RevenuePerRecipient.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(500), got.Previous.RevenuePerRecipient.Value)
	// The contract's timestamp is to the second.
	assert.Equal(t, sent.Add(attributionWindow).Truncate(time.Second).UTC(), time.Time(got.Previous.RevenuePerRecipient.CreditClosesAt.Value).UTC())
	assert.Zero(t, got.Previous.Revenue.Amount, "the Order's Movement is dated this period")
	assert.Zero(t, got.Current.RevenuePerRecipient.Amount)
	assert.Zero(t, got.Current.RevenuePerRecipient.TrackedMessages)
	assert.True(t, got.Current.RevenuePerRecipient.Value.Null)
	assert.True(t, got.Current.RevenuePerRecipient.CreditClosesAt.Null)
	assert.EqualValues(t, 2000, got.Current.Revenue.Amount)
}

// The shop refunds 5.00 of Bea's Order this week: last week's figure loses it with her Order, while
// this week's revenue, dated by the Movements, nets the two.
func TestARefundThisPeriodOfAnOrderOfLastPeriodsTextLowersLastPeriodsFigure(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	env.LacunaTwilio(t)
	lastWeeksTextsEarnToday(t, env, clock)
	clock.Advance(time.Hour)

	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Refunded", shopOrder("B-1", "5.00", "USD"))

	got := lacunaCartWeeks(t, env)
	assert.EqualValues(t, 1500, got.Previous.RevenuePerRecipient.Amount)
	assert.Equal(t, siteapi.NewNilFloat64(375), got.Previous.RevenuePerRecipient.Value)
	assert.Zero(t, got.Current.RevenuePerRecipient.Amount)
	assert.EqualValues(t, 1500, got.Current.Revenue.Amount)
}

// The cart Automation texts Ada and Bea today, and Ada follows her link and orders: this week's figure
// is their two texts, its credit closing 5 days after them, so still accruing.
func TestThisPeriodsFigureIsItsOwnTextsWithTheirCreditStillOpen(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	env.LacunaTwilio(t)
	sent := clock.Now()
	textCarts(t, env, "cart_abandoned", fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaBeaPhone)
	clock.Advance(time.Hour)
	env.FollowTextLink(t, fixtures.ContactLacunaAdaPhone)
	clock.Advance(time.Minute)

	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaAdaPhone, "Order Completed", shopOrder("A-1", "30.00", "USD"))

	got := lacunaCartWeeks(t, env)
	assert.EqualValues(t, 3000, got.Current.RevenuePerRecipient.Amount)
	assert.EqualValues(t, 2, got.Current.RevenuePerRecipient.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(1500), got.Current.RevenuePerRecipient.Value)
	assert.Equal(t, sent.Add(attributionWindow).Truncate(time.Second).UTC(), time.Time(got.Current.RevenuePerRecipient.CreditClosesAt.Value).UTC())
	assert.Zero(t, got.Previous.RevenuePerRecipient.TrackedMessages)
}

// Ada and Dot granted the tracking of Lacuna's texts; Ada and Bea follow their texts' links and order,
// and Lacuna then turns its default to dont_track, which withdraws Bea's and Cyd's texts (ADR 0120):
// this week's figure is Ada's 30.00 over Ada's and Dot's two texts, while its revenue keeps Bea's
// Order.
func TestADefaultsWithdrawalTakesACreditedTextOutOfBothSidesOfItsPeriod(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	env.LacunaTwilio(t)
	env.GrantTextTracking(t, fixtures.LacunaID, fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaDotPhone)
	textCarts(t, env, "cart_abandoned",
		fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaBeaPhone, fixtures.ContactLacunaCydPhone, fixtures.ContactLacunaDotPhone)
	clock.Advance(time.Hour)
	env.FollowTextLink(t, fixtures.ContactLacunaAdaPhone)
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	clock.Advance(time.Minute)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaAdaPhone, "Order Completed", shopOrder("A-1", "30.00", "USD"))
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed", shopOrder("B-1", "20.00", "USD"))

	env.TurnTrackingDefaultOff(t, fixtures.LacunaOwnerLenaEmail, fixtures.LacunaID)

	got := lacunaCartWeeks(t, env)
	assert.EqualValues(t, 3000, got.Current.RevenuePerRecipient.Amount, "Bea's credit counts no more")
	assert.EqualValues(t, 2, got.Current.RevenuePerRecipient.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(1500), got.Current.RevenuePerRecipient.Value)
	assert.EqualValues(t, 5000, got.Current.Revenue.Amount, "the revenue keeps Bea's Order")
}

// Message retention deletes Ada's and Bea's texts after Bea's text earned her Order its credit,
// while Cyd's and Dot's, sent after them, stay. The week's figure reads its live texts on both sides
// (ADR 0191): Dot's 30.00 over Cyd's and Dot's two texts, Bea's credit leaving with her text, while
// the week's revenue keeps her Order.
func TestACreditLeavesItsPeriodWithTheTextRetentionDeletes(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	textCarts(t, env, "cart_abandoned", fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaBeaPhone)
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed", shopOrder("B-1", "20.00", "USD"))
	between := time.Now()
	textCarts(t, env, "cart_abandoned", fixtures.ContactLacunaCydPhone, fixtures.ContactLacunaDotPhone)
	env.FollowTextLink(t, fixtures.ContactLacunaDotPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaDotPhone, "Order Completed", shopOrder("D-1", "30.00", "USD"))
	later := time.Now().Add(500 * 24 * time.Hour)
	pruned := pruneLacuna(t, env, later, later.Sub(between))

	got := lacunaCartWeeks(t, env)

	assert.Equal(t, 2, pruned, "Ada's and Bea's texts are gone")
	assert.EqualValues(t, 3000, got.Current.RevenuePerRecipient.Amount, "Bea's credit leaves with her text")
	assert.EqualValues(t, 2, got.Current.RevenuePerRecipient.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(1500), got.Current.RevenuePerRecipient.Value)
	assert.EqualValues(t, 5000, got.Current.Revenue.Amount, "the revenue keeps Bea's Order")
}
