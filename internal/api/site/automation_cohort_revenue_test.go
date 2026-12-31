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
// period's revenue dated by its Movements. The texts, the clicks and the Orders are fixture rows.

// automationWeekParams are the params of the report of an Automation's current and previous 7-day periods.
func automationWeekParams(workspaceID, automationID int64) siteapi.SiteAutomationReportsGetParams {
	return siteapi.SiteAutomationReportsGetParams{
		WorkspaceID: eid(workspaceID), AutomationID: eid(automationID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	}
}

// Cartwheel's last-week cart Automation texted the four texters 10 days before the fixtures load; 2
// days before, Bea followed her text's link and the shop reported her Order. The Order counts in last
// week's figure, over the four texts sent then, and not in this week's, which sent nothing; this
// week's revenue, dated by the Order's Movement, counts it.
func TestAnOrderOfLastPeriodsTextCountsInLastPeriodsFigureAndInThisPeriodsRevenue(t *testing.T) {
	env := testhelper.Setup(t)
	cleo := env.SiteActor(t, fixtures.CartwheelOwnerCleoEmail)
	params := automationWeekParams(fixtures.CartwheelID, fixtures.AutomationCartwheelCartLastWeekID)

	report, err := cleo.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	previous, current := report.Results.Previous, report.Results.Current
	// The contract's timestamp is to the second.
	closes := env.FixturesNow().Add(-10 * 24 * time.Hour).Add(attributionWindow).Truncate(time.Second).UTC()
	assert.Equal(t, siteapi.NewNilCurrencyCode("USD"), previous.RevenuePerRecipient.ReportingCurrency)
	assert.Equal(t, siteapi.MoneyAmount("20.00"), previous.RevenuePerRecipient.Amount)
	assert.Equal(t, int32(4), previous.RevenuePerRecipient.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(5), previous.RevenuePerRecipient.Value)
	assert.Equal(t, closes, time.Time(previous.RevenuePerRecipient.CreditClosesAt.Value).UTC())
	assert.Equal(t, siteapi.MoneyAmount("0.00"), previous.Revenue.Amount, "the Order's Movement is dated this period")
	assert.Equal(t, siteapi.MoneyAmount("0.00"), current.RevenuePerRecipient.Amount)
	assert.Equal(t, int32(0), current.RevenuePerRecipient.TrackedMessages)
	assert.True(t, current.RevenuePerRecipient.Value.Null)
	assert.True(t, current.RevenuePerRecipient.CreditClosesAt.Null)
	assert.Equal(t, siteapi.MoneyAmount("20.00"), current.Revenue.Amount)
}

// Draftery's cart Automation of 10 days ago earned Omar's Order of 20.00, of which 5.00 was refunded
// yesterday: last week's figure, over its four texts, loses the refund with the Order, while this
// week's revenue, dated by the Movements, nets the two.
func TestARefundThisPeriodOfAnOrderOfLastPeriodsTextLowersLastPeriodsFigure(t *testing.T) {
	env := testhelper.Setup(t)
	dora := env.SiteActor(t, fixtures.DrafteryOwnerDoraEmail)
	params := automationWeekParams(fixtures.DrafteryID, fixtures.AutomationDrafteryCartRefundedID)

	report, err := dora.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	previous, current := report.Results.Previous, report.Results.Current
	assert.Equal(t, siteapi.MoneyAmount("15.00"), previous.RevenuePerRecipient.Amount)
	assert.Equal(t, siteapi.NewNilFloat64(3.75), previous.RevenuePerRecipient.Value)
	assert.Equal(t, siteapi.MoneyAmount("0.00"), current.RevenuePerRecipient.Amount)
	assert.Equal(t, siteapi.MoneyAmount("15.00"), current.Revenue.Amount)
}

// The cart Automation texted Ada and Bea today, and Ada followed her link and ordered: this week's
// figure is their two texts, its credit closing 5 days after them, so still accruing.
func TestThisPeriodsFigureIsItsOwnTextsWithTheirCreditStillOpen(t *testing.T) {
	env := testhelper.Setup(t)
	cleo := env.SiteActor(t, fixtures.CartwheelOwnerCleoEmail)
	params := automationWeekParams(fixtures.CartwheelID, fixtures.AutomationCartwheelCartTodayID)

	report, err := cleo.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	previous, current := report.Results.Previous.RevenuePerRecipient, report.Results.Current.RevenuePerRecipient
	closes := cartTextsWentOut(env).Add(attributionWindow).Truncate(time.Second).UTC()
	assert.Equal(t, siteapi.MoneyAmount("30.00"), current.Amount)
	assert.Equal(t, int32(2), current.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(15), current.Value)
	assert.Equal(t, closes, time.Time(current.CreditClosesAt.Value).UTC())
	assert.Equal(t, int32(0), previous.TrackedMessages)
}

// Draftery's cart Automation texted four people today; Pat's text went out untracked, and Omar's lost
// its tracking after his Order (ADR 0120): this week's figure is Nia's and Quinn's 40.00 over their
// two texts, while its revenue keeps Omar's Order.
func TestAWithdrawnCreditedTextCountsOnNeitherSideOfItsPeriod(t *testing.T) {
	env := testhelper.Setup(t)
	dora := env.SiteActor(t, fixtures.DrafteryOwnerDoraEmail)
	params := automationWeekParams(fixtures.DrafteryID, fixtures.AutomationDrafteryCartID)

	report, err := dora.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	current := report.Results.Current
	assert.Equal(t, siteapi.MoneyAmount("40.00"), current.RevenuePerRecipient.Amount)
	assert.Equal(t, int32(2), current.RevenuePerRecipient.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(20), current.RevenuePerRecipient.Value)
	assert.Equal(t, siteapi.MoneyAmount("60.00"), current.Revenue.Amount)
}
