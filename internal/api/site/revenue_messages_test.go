package site_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/trackingwithdrawal"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Orders and Revenue of a Broadcast and of an Automation (ADR 0064): read from the Movements of
// the Orders credited to it, in the Reporting currency, never stored. Which Order is credited to
// which is the orders module's, tested there; these tests read what the reports sum, over the
// Orders of the revenue tenants (fixtures/orders.yml), one tenant per report.

// fixtureDay is the report day, in a UTC Workspace, of a fixture row dated '{{daysAgo n}}': the date
// n days before the instant the fixtures count from, not before now, which may be past midnight.
func fixtureDay(env *testhelper.TestEnv, n int) string {
	return env.FixturesNow().UTC().Add(-time.Duration(n) * 24 * time.Hour).Format(time.DateOnly)
}

// Of the Orders of the revenue tenants: Bazaar's Broadcast earned B-1, 20.00 refunded by 5.00, and B-2 in EUR; Mercado's earned
// B-1, 20.00, and not U-1, credited to no message; Souk has no Order and no Reporting currency.
func TestABroadcastShowsItsOrdersAndNetRevenue(t *testing.T) {
	for name, tc := range map[string]struct {
		workspace, broadcast int64
		revenue              siteapi.MessageRevenue
	}{
		"a refund is not another order, and an Order in another currency is in no sum": {
			fixtures.BazaarID, fixtures.BroadcastBazaarID,
			siteapi.MessageRevenue{ReportingCurrency: siteapi.NewNilCurrencyCode("USD"), Orders: 1, Amount: "15.00"},
		},
		"an Order credited to no message is not the Broadcast's": {
			fixtures.MercadoID, fixtures.BroadcastMercadoID,
			siteapi.MessageRevenue{ReportingCurrency: siteapi.NewNilCurrencyCode("USD"), Orders: 1, Amount: "20.00"},
		},
		"no figure before the first Order": {
			fixtures.SoukID, fixtures.BroadcastSoukID,
			siteapi.MessageRevenue{ReportingCurrency: siteapi.NilCurrencyCode{Null: true}, Amount: "0"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			rita := env.SiteActor(t, fixtures.RevenueOwnerRitaEmail)
			params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(tc.workspace), BroadcastID: eid(tc.broadcast)}

			report, err := rita.SiteEmailBroadcastsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.revenue, report.Stats.Revenue)
		})
	}
}

// Bazaar's B-1, 20.00, came three days ago and was refunded by 5.00 a day ago.
func TestARefundLowersTheRevenueOnItsOwnDay(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	rita := env.SiteActor(t, fixtures.RevenueOwnerRitaEmail)
	params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.BazaarID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)}

	revenue, err := rita.SiteAnalyticsRevenue(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, map[string]siteapi.MoneyAmount{fixtureDay(env, 3): "20.00", fixtureDay(env, 1): "-5.00"}, movedDays(revenue.Series),
		"the day of the sale is left alone")
	assert.Equal(t, []siteapi.SiteOrdersInCurrency{{Currency: "EUR", Orders: 1}}, revenue.Current.OtherCurrencyOrders)
}

// Emporium's revenue Automation earned A-1, 40.00 cancelled the next day, and A-2, 10.00.
func TestAnAutomationShowsItsOrdersAndNetRevenueOnItsReport(t *testing.T) {
	env := testhelper.Setup(t)
	rita := env.SiteActor(t, fixtures.RevenueOwnerRitaEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.EmporiumID), AutomationID: eid(fixtures.AutomationEmporiumRevenueID)}

	report, err := rita.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.MessageRevenue{ReportingCurrency: siteapi.NewNilCurrencyCode("USD"), Orders: 2, Amount: "10.00"}, report.Revenue)
}

// The overview splits the revenue credited to messages from the total: Mercado's U-1, credited to
// no message, is in the total only.
func TestTheOverviewCountsThePartOfRevenueCreditedToMessages(t *testing.T) {
	env := testhelper.Setup(t)
	rita := env.SiteActor(t, fixtures.RevenueOwnerRitaEmail)
	params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.MercadoID)}

	revenue, err := rita.SiteAnalyticsRevenue(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.MoneyAmount("27.25"), revenue.Current.Total)
	assert.Equal(t, int32(2), revenue.Current.Orders)
	assert.Equal(t, siteapi.MoneyAmount("20.00"), revenue.Current.Credited)
	assert.Equal(t, int32(1), revenue.Current.CreditedOrders)
}

// Read on 14 March 2026 over 7 days, Gotham's credited revenue of each period is split by the
// Channel of the click it is credited to (ADR 0211): its USD Orders were credited through email
// clicks, 40.00 net in the current period and 25.00 in the previous one, and every other Channel is
// there at zero, so the split sums to the credited figures of both periods.
func TestTheRevenueSplitsWhatIsCreditedOfEachPeriodByTheChannelOfTheClick(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return time.Date(2026, 3, 14, 12, 0, 0, 0, time.UTC) }))
	gus := env.SiteActor(t, fixtures.GothamOwnerGusEmail)
	params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.GothamID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)}

	revenue, err := gus.SiteAnalyticsRevenue(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.MoneyAmount("40.00"), revenue.Current.Credited)
	assert.Equal(t, int32(1), revenue.Current.CreditedOrders)
	assert.Equal(t, []siteapi.SiteAnalyticsChannelCredit{
		{Channel: siteapi.SiteAnalyticsChannelEmail, Credited: "40.00", CreditedOrders: 1},
		{Channel: siteapi.SiteAnalyticsChannelTelegram, Credited: "0.00"},
		{Channel: siteapi.SiteAnalyticsChannelSMS, Credited: "0.00"},
		{Channel: siteapi.SiteAnalyticsChannelWhatsapp, Credited: "0.00"},
	}, revenue.Current.CreditedByChannel)
	assert.Equal(t, siteapi.MoneyAmount("25.00"), revenue.Previous.Credited)
	assert.Equal(t, int32(1), revenue.Previous.CreditedOrders)
	assert.Equal(t, []siteapi.SiteAnalyticsChannelCredit{
		{Channel: siteapi.SiteAnalyticsChannelEmail, Credited: "25.00", CreditedOrders: 1},
		{Channel: siteapi.SiteAnalyticsChannelTelegram, Credited: "0.00"},
		{Channel: siteapi.SiteAnalyticsChannelSMS, Credited: "0.00"},
		{Channel: siteapi.SiteAnalyticsChannelWhatsapp, Credited: "0.00"},
	}, revenue.Previous.CreditedByChannel)
}

// soukFact is a past order Event of Souk's buyer, who clicked its Broadcast four days ago, that is age old.
func soukFact(env *testhelper.TestEnv, id string, age time.Duration, action, total string) eventrecording.Input {
	in := orderFact(id, env.FixturesNow().Add(-age), action, orderIn("checkout", total, "USD"))
	in.SubjectID, in.Email = fixtures.ContactSoukBuyerEmail, new(fixtures.ContactSoukBuyerEmail)
	return in
}

// The first Order of Souk sets its currency and counts at once for the Broadcast its buyer clicked. Two completions of one
// purchase are one, whichever id its first report had: the ids sort on opposite sides of an update of the same moment.
func TestABroadcastEarnsTheOrderThatFollowsItsClick(t *testing.T) {
	const threeDays = 72 * time.Hour
	for name, tc := range map[string]struct {
		facts  func(env *testhelper.TestEnv) []eventrecording.Input
		amount siteapi.MoneyAmount
	}{
		"the first Order of the Workspace": {func(env *testhelper.TestEnv) []eventrecording.Input {
			return []eventrecording.Input{soukFact(env, "first", threeDays, "Order Completed", "20.00")}
		}, "20.00"},
		"completed twice around its update, the later id first": {func(env *testhelper.TestEnv) []eventrecording.Input {
			return []eventrecording.Input{
				soukFact(env, "alias-e", threeDays, "Order Completed", "100"),
				soukFact(env, "alias-a", threeDays, "Order Updated", "130"),
				soukFact(env, "alias-b", threeDays, "Order Completed", "100"),
			}
		}, "130.00"},
		"completed twice around its update, the earlier id first": {func(env *testhelper.TestEnv) []eventrecording.Input {
			return []eventrecording.Input{
				soukFact(env, "alias-b", threeDays, "Order Completed", "100"),
				soukFact(env, "alias-a", threeDays, "Order Updated", "130"),
				soukFact(env, "alias-e", threeDays, "Order Completed", "100"),
			}
		}, "130.00"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			buyers := newOrderFeed(t, env, fixtures.SoukID)
			for _, in := range tc.facts(env) {
				buyers.record(in)
			}
			rita := env.SiteActor(t, fixtures.RevenueOwnerRitaEmail)
			params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.SoukID), BroadcastID: eid(fixtures.BroadcastSoukID)}

			report, err := rita.SiteEmailBroadcastsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.MessageRevenue{ReportingCurrency: siteapi.NewNilCurrencyCode("USD"), Orders: 1, Amount: tc.amount}, report.Stats.Revenue)
		})
	}
}

// The purchase of 100.00 followed a click of two days before it, and the window is narrowed to a day after that: the refund of
// 80.00 and the correction to 130.00 restate the Order's credit and do not look for one again.
func TestARestatementKeepsTheOrdersOriginalCredit(t *testing.T) {
	env := testhelper.Setup(t)
	buyers := newOrderFeed(t, env, fixtures.SoukID)
	buyers.record(soukFact(env, "purchase", 48*time.Hour, "Order Completed", "100"))
	buyers.record(soukFact(env, "correction", 12*time.Hour, "Order Updated", "130"))
	// test writes: a sequence under test, the window narrowed after the credit was given.
	_, err := testhelper.Module[*workspaces.Module](env).SetRevenueSettings(t.Context(), scoped.New(env.DB, fixtures.SoukID),
		workspaces.SetRevenueSettingsInput{AttributionWindowDays: new(1)})
	require.NoError(t, err)
	buyers.record(soukFact(env, "refund", 36*time.Hour, "Order Refunded", "80"))
	rita := env.SiteActor(t, fixtures.RevenueOwnerRitaEmail)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.SoukID), BroadcastID: eid(fixtures.BroadcastSoukID)}

	report, err := rita.SiteEmailBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.MessageRevenue{ReportingCurrency: siteapi.NewNilCurrencyCode("USD"), Orders: 1, Amount: "50.00"}, report.Stats.Revenue)
}

// soukBuyerRefusesTrackingBetweenRefunds records a purchase of 130.00 that followed a click, the refusal of tracking by its
// buyer, and a refund of 90.00 after that.
func soukBuyerRefusesTrackingBetweenRefunds(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	buyers := newOrderFeed(t, env, fixtures.SoukID)
	buyers.record(soukFact(env, "purchase", 48*time.Hour, "Order Completed", "130"))
	// test writes: a sequence under test, the refusal of tracking that takes the credit of the click away.
	err := testhelper.Module[*trackingwithdrawal.UseCase](env).Withdraw(t.Context(), scoped.New(env.DB, fixtures.SoukID),
		trackingwithdrawal.Refusal{Channel: channels.Email, Destination: fixtures.ContactSoukBuyerEmail})
	require.NoError(t, err)
	buyers.record(soukFact(env, "refund", 30*time.Hour, "Order Refunded", "90"))
}

func TestARestatementGivesNoWithdrawnCreditBackToTheBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	soukBuyerRefusesTrackingBetweenRefunds(t, env)
	rita := env.SiteActor(t, fixtures.RevenueOwnerRitaEmail)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.SoukID), BroadcastID: eid(fixtures.BroadcastSoukID)}

	report, err := rita.SiteEmailBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.MessageRevenue{ReportingCurrency: siteapi.NewNilCurrencyCode("USD"), Amount: "0.00"}, report.Stats.Revenue)
}

func TestAWithdrawnCreditLeavesTheOrderInTheTotalOfTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	soukBuyerRefusesTrackingBetweenRefunds(t, env)
	rita := env.SiteActor(t, fixtures.RevenueOwnerRitaEmail)
	params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.SoukID)}

	revenue, err := rita.SiteAnalyticsRevenue(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.MoneyAmount("40.00"), revenue.Current.Total)
	assert.Equal(t, siteapi.MoneyAmount("0.00"), revenue.Current.Credited)
	assert.Equal(t, int32(0), revenue.Current.CreditedOrders)
}
