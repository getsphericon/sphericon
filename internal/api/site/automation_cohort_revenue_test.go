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
// period's revenue dated by its Movements. Cartwheel's last-week cart Automation texted the four
// texters 10 days before the fixtures load; 2 days before, Bea followed her text's link and the shop
// reported her Order, so her Order is earned by last period's texts and dated this period. The texts,
// the click and the Order are fixture rows.

// cartWeeks reads the current and the previous 7-day period of a Cartwheel Automation on its report.
func cartWeeks(t *testing.T, env *testhelper.TestEnv, id int64) siteapi.AutomationResults {
	t.Helper()
	cleo := env.SiteActor(t, fixtures.CartwheelOwnerCleoEmail)
	report, err := cleo.SiteAutomationReportsGet(t.Context(), siteapi.SiteAutomationReportsGetParams{
		WorkspaceId:  testhelper.EID[siteapi.EntityId](fixtures.CartwheelID),
		AutomationId: idStr(id),
		Period:       siteapi.NewOptAutomationReportPeriod(siteapi.AutomationReportPeriod7d),
	})
	require.NoError(t, err)
	return report.Results
}

// Bea's Order counts in last week's figure, over the four texts sent then, and not in this week's,
// which sent nothing; this week's revenue, dated by the Order's Movement, counts it.
func TestAnOrderOfLastPeriodsTextCountsInLastPeriodsFigureAndInThisPeriodsRevenue(t *testing.T) {
	env := testhelper.Setup(t)

	got := cartWeeks(t, env, fixtures.AutomationCartwheelCartLastWeekID)

	assert.Equal(t, siteapi.NewNilCurrencyCode("USD"), got.Previous.RevenuePerRecipient.ReportingCurrency)
	assert.EqualValues(t, 2000, got.Previous.RevenuePerRecipient.Amount)
	assert.EqualValues(t, 4, got.Previous.RevenuePerRecipient.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(500), got.Previous.RevenuePerRecipient.Value)
	sent := env.FixturesNow().Add(-10 * 24 * time.Hour)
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
	env := testhelper.Setup(t)

	// test writes: the refund reported through the shop path is what lowers last period's figure
	env.ShopOrder(t, fixtures.CartwheelID, fixtures.ContactCartwheelBeaPhone, "Order Refunded", shopOrder("CB-6", "5.00", "USD"))

	got := cartWeeks(t, env, fixtures.AutomationCartwheelCartLastWeekID)
	assert.EqualValues(t, 1500, got.Previous.RevenuePerRecipient.Amount)
	assert.Equal(t, siteapi.NewNilFloat64(375), got.Previous.RevenuePerRecipient.Value)
	assert.Zero(t, got.Current.RevenuePerRecipient.Amount)
	assert.EqualValues(t, 1500, got.Current.Revenue.Amount)
}

// The cart Automation texted Ada and Bea today, and Ada followed her link and ordered: this week's
// figure is their two texts, its credit closing 5 days after them, so still accruing.
func TestThisPeriodsFigureIsItsOwnTextsWithTheirCreditStillOpen(t *testing.T) {
	env := testhelper.Setup(t)

	got := cartWeeks(t, env, fixtures.AutomationCartwheelCartTodayID)

	assert.EqualValues(t, 3000, got.Current.RevenuePerRecipient.Amount)
	assert.EqualValues(t, 2, got.Current.RevenuePerRecipient.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(1500), got.Current.RevenuePerRecipient.Value)
	assert.Equal(t, cartTextsWentOut(env).Add(attributionWindow).Truncate(time.Second).UTC(), time.Time(got.Current.RevenuePerRecipient.CreditClosesAt.Value).UTC())
	assert.Zero(t, got.Previous.RevenuePerRecipient.TrackedMessages)
}

// Ada and Dot granted the tracking of Cartwheel's texts; Ada and Bea followed their texts' links and
// ordered, and Cartwheel then turns its default to dont_track, which withdraws Bea's and Cyd's texts
// (ADR 0120): this week's figure is Ada's 30.00 over Ada's and Dot's two texts, while its revenue
// keeps Bea's Order.
func TestADefaultsWithdrawalTakesACreditedTextOutOfBothSidesOfItsPeriod(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the default turned off is the withdrawal under test: the credited text leaves both sides of the period's figure
	env.TurnTrackingDefaultOff(t, fixtures.CartwheelOwnerCleoEmail, fixtures.CartwheelID)

	got := cartWeeks(t, env, fixtures.AutomationCartwheelCartTwoOrdersID)
	assert.EqualValues(t, 3000, got.Current.RevenuePerRecipient.Amount, "Bea's credit counts no more")
	assert.EqualValues(t, 2, got.Current.RevenuePerRecipient.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(1500), got.Current.RevenuePerRecipient.Value)
	assert.EqualValues(t, 5000, got.Current.Revenue.Amount, "the revenue keeps Bea's Order")
}
