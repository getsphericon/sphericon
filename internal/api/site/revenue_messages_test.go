package site_test

import (
	"crypto/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Orders and Revenue of a Broadcast and of an Automation (ADR 0064): read from the Movements of
// the Orders credited to it, in the Reporting currency, never stored. Which Order is credited to
// which is the orders module's, tested there; these tests read what the reports sum, over the
// Orders of the revenue tenants (fixtures/orders.yml), one tenant per report.

// broadcastRevenue reads an email Broadcast's Revenue on email's own read.
func broadcastRevenue(t *testing.T, c *siteapi.Client, ws siteapi.EntityID, id int64) siteapi.MessageRevenue {
	t.Helper()
	res, err := c.SiteEmailBroadcastsGet(t.Context(), siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: ws, BroadcastID: idStr(id)})
	require.NoError(t, err)
	return res.Stats.Revenue
}

func automationRevenue(t *testing.T, c *siteapi.Client, ws siteapi.EntityID, id int64) siteapi.MessageRevenue {
	t.Helper()
	rep, err := c.SiteAutomationReportsGet(t.Context(), siteapi.SiteAutomationReportsGetParams{WorkspaceID: ws, AutomationID: idStr(id)})
	require.NoError(t, err)
	return rep.Revenue
}

// fixtureDay is the report day, in a UTC Workspace, of a fixture row dated '{{daysAgo n}}': the date
// n days before the instant the fixtures count from, not before now, which may be past midnight.
func fixtureDay(env *testhelper.TestEnv, n int) string {
	return env.FixturesNow().UTC().Add(-time.Duration(n) * 24 * time.Hour).Format(time.DateOnly)
}

// Bazaar's Broadcast earned B-1, 20.00 three days ago, refunded 5.00 a day ago, and B-2 in EUR.
func TestABroadcastShowsItsOrdersAndNetRevenueAndARefundLowersItOnItsDay(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.RevenueOwnerRitaEmail)
	id := int64(fixtures.BroadcastBazaarID)

	got := broadcastRevenue(t, c, testhelper.EID[siteapi.EntityID](fixtures.BazaarID), id)

	assert.Equal(t, siteapi.NewNilCurrencyCode("USD"), got.ReportingCurrency)
	assert.EqualValues(t, 1, got.Orders, "a refund is not another order, and the Order in EUR is counted in no sum")
	assert.EqualValues(t, "15.00", got.Amount)
	_, days := byDayOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.BazaarID))
	assert.EqualValues(t, "20.00", days[fixtureDay(env, 3)], "the day of the sale is left alone")
	assert.EqualValues(t, "-5.00", days[fixtureDay(env, 1)])
}

// Emporium's revenue Automation earned A-1, 40.00 cancelled the next day, and A-2, 10.00.
func TestAnAutomationShowsItsOrdersAndNetRevenueOnItsReport(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.RevenueOwnerRitaEmail)

	report := automationRevenue(t, c, testhelper.EID[siteapi.EntityID](fixtures.EmporiumID), fixtures.AutomationEmporiumRevenueID)

	assert.EqualValues(t, 2, report.Orders)
	assert.EqualValues(t, "10.00", report.Amount)
}

// Souk has no Order and no Reporting currency; its Contact clicked its Broadcast four days ago.
func TestBeforeTheFirstOrderThereIsNoFigureAndItsOrderCountsAtOnce(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.RevenueOwnerRitaEmail)
	unset := broadcastRevenue(t, c, testhelper.EID[siteapi.EntityID](fixtures.SoukID), fixtures.BroadcastSoukID)

	in := orderInput(fixtures.ContactSoukBuyerEmail, "Order Completed", orderProps("S-1", "20.00"))
	in.Email = externalapi.NewOptNilEmailAddress(fixtures.ContactSoukBuyerEmail)
	in.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(noonDaysAgo(3)))
	in.ClientEventID = externalapi.NewOptNilClientEventID(externalapi.ClientEventID(rand.Text()))
	shop := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SoukID, apitokens.ScopeEventsWrite))
	// test writes: the backfilled order is the operation under test: it counts at once
	_, err := shop.EventsCreate(t.Context(), &externalapi.RecordEventsInput{Backfill: externalapi.NewOptBool(true), Events: []externalapi.EventInput{in}}, externalapi.EventsCreateParams{})
	require.NoError(t, err)

	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	set := broadcastRevenue(t, c, testhelper.EID[siteapi.EntityID](fixtures.SoukID), fixtures.BroadcastSoukID)
	assert.True(t, unset.ReportingCurrency.Null)
	assert.Zero(t, unset.Orders)
	assert.Equal(t, siteapi.NewNilCurrencyCode("USD"), set.ReportingCurrency)
	assert.EqualValues(t, 1, set.Orders)
	assert.EqualValues(t, "20.00", set.Amount)
}

func TestCompletionAliasesGiveTheSameCreditedRevenueAtAnUpdatesTime(t *testing.T) {
	for _, ids := range [][2]string{{"alias-e", "alias-b"}, {"alias-b", "alias-e"}} {
		t.Run(ids[0]+" first", func(t *testing.T) {
			env := testhelper.Setup(t)
			s := shop{t: t, api: env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SoukID, apitokens.ScopeEventsWrite))}
			at := env.FixturesNow().Add(-72 * time.Hour)
			send := func(id, action, amount string) {
				in := orderInput(fixtures.ContactSoukBuyerEmail, action, orderProps("checkout", amount))
				in.Email = externalapi.NewOptNilEmailAddress(fixtures.ContactSoukBuyerEmail)
				in.ClientEventID = externalapi.NewOptNilClientEventID(externalapi.ClientEventID(id))
				in.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(at))
				s.backfill(in)
			}
			// The two completion aliases sort on opposite sides of this update as source Event keys.
			send(ids[0], "Order Completed", "100")
			send("alias-a", "Order Updated", "130")
			send(ids[1], "Order Completed", "100")
			env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

			got := broadcastRevenue(t, env.SiteActor(t, fixtures.RevenueOwnerRitaEmail), testhelper.EID[siteapi.EntityID](fixtures.SoukID), fixtures.BroadcastSoukID)
			assert.EqualValues(t, "130.00", got.Amount)
		})
	}
}

func TestAnUnattributedOrderIsCreditedToNoBroadcastAndNoAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	newShop(t, env).at(noonDaysAgo(3), "Order Completed", orderProps("U-1", "20.00"))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	revenue := broadcastRevenue(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), int64(fixtures.BroadcastSentUntrackedID))
	assert.EqualValues(t, "0.00", revenue.Amount)
	report := automationRevenue(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), int64(fixtures.AutomationWelcomeSeriesID))
	assert.EqualValues(t, "0.00", report.Amount)
}

// The overview splits the revenue credited to messages from the total: Mercado's U-1, credited to
// no message, is in the total only.
func TestTheOverviewCountsThePartOfRevenueCreditedToMessages(t *testing.T) {
	env := testhelper.Setup(t)

	got := revenueOf(t, env.SiteActor(t, fixtures.RevenueOwnerRitaEmail), testhelper.EID[siteapi.EntityID](fixtures.MercadoID), siteapi.OptSiteAnalyticsRange{})

	assert.EqualValues(t, "27.25", got.Current.Total)
	assert.EqualValues(t, 2, got.Current.Orders)
	assert.EqualValues(t, "20.00", got.Current.Credited)
	assert.EqualValues(t, 1, got.Current.CreditedOrders)
}

// Read on 14 March 2026 over 7 days, Gotham's credited revenue of each period is split by the
// Channel of the click it is credited to (ADR 0211): its USD Orders were credited through email
// clicks, 40.00 net in the current period and 25.00 in the previous one, and every other Channel is
// there at zero, so the split sums to the credited figures of both periods.
func TestTheRevenueSplitsWhatIsCreditedOfEachPeriodByTheChannelOfTheClick(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return time.Date(2026, 3, 14, 12, 0, 0, 0, time.UTC) }))

	got := revenueOf(t, env.SiteActor(t, fixtures.GothamOwnerGusEmail), testhelper.EID[siteapi.EntityID](fixtures.GothamID),
		siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))

	assert.EqualValues(t, "40.00", got.Current.Credited)
	assert.EqualValues(t, 1, got.Current.CreditedOrders)
	assert.Equal(t, []siteapi.SiteAnalyticsChannelCredit{
		{Channel: siteapi.SiteAnalyticsChannelEmail, Credited: "40.00", CreditedOrders: 1},
		{Channel: siteapi.SiteAnalyticsChannelTelegram, Credited: "0.00"},
		{Channel: siteapi.SiteAnalyticsChannelSMS, Credited: "0.00"},
		{Channel: siteapi.SiteAnalyticsChannelWhatsapp, Credited: "0.00"},
	}, got.Current.CreditedByChannel)
	assert.EqualValues(t, "25.00", got.Previous.Credited)
	assert.EqualValues(t, 1, got.Previous.CreditedOrders)
	assert.Equal(t, []siteapi.SiteAnalyticsChannelCredit{
		{Channel: siteapi.SiteAnalyticsChannelEmail, Credited: "25.00", CreditedOrders: 1},
		{Channel: siteapi.SiteAnalyticsChannelTelegram, Credited: "0.00"},
		{Channel: siteapi.SiteAnalyticsChannelSMS, Credited: "0.00"},
		{Channel: siteapi.SiteAnalyticsChannelWhatsapp, Credited: "0.00"},
	}, got.Previous.CreditedByChannel)
}

// Souk's buyer clicked the Broadcast four days ago. Its Order keeps that source as new facts
// arrive, until an explicit tracking refusal withdraws the credit from the message.
func TestRestatementKeepsTheOrdersOriginalCreditAndHonorsItsWithdrawal(t *testing.T) {
	env := testhelper.Setup(t)
	rita := env.SiteActor(t, fixtures.RevenueOwnerRitaEmail)
	api := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SoukID, apitokens.ScopeEventsWrite, apitokens.ScopeContactsWrite))
	s := shop{t: t, api: api}
	const buyer = fixtures.ContactSoukBuyerEmail
	send := func(age time.Duration, action, total string) {
		in := orderInput(buyer, action, orderProps("S-1", total))
		in.Email = externalapi.NewOptNilEmailAddress(buyer)
		in.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(env.FixturesNow().Add(-age)))
		s.backfill(in)
		env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	}
	send(48*time.Hour, "Order Completed", "100")
	send(12*time.Hour, "Order Updated", "130")
	original := broadcastRevenue(t, rita, testhelper.EID[siteapi.EntityID](fixtures.SoukID), fixtures.BroadcastSoukID)
	require.EqualValues(t, "130.00", original.Amount)

	// That click would no longer qualify if the correction looked for credit again.
	// test writes: the window narrowed after the credit was given: the refund must correct the credit and not look for one again
	_, err := rita.SiteWorkspacesUpdateRevenueSettings(t.Context(),
		&siteapi.SiteUpdateRevenueSettingsInput{AttributionWindowDays: siteapi.NewOptAttributionWindowDays(1)},
		siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.SoukID)})
	require.NoError(t, err)
	send(36*time.Hour, "Order Refunded", "80")
	credited := broadcastRevenue(t, rita, testhelper.EID[siteapi.EntityID](fixtures.SoukID), fixtures.BroadcastSoukID)
	assert.EqualValues(t, "50.00", credited.Amount)
	assert.EqualValues(t, 1, credited.Orders)

	// test writes: the refusal of tracking recorded over the API is the withdrawal under test: the credit of the click leaves with it, and the refund restates over what is left
	_, err = testhelper.RecordTracking(t.Context(), api, externalapi.EngagementTrackingStateDenied, &externalapi.RecordEngagementTrackingInput{
		Channel: externalapi.EngagementTrackingChannelEmail, Destination: buyer,
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})
	send(30*time.Hour, "Order Refunded", "10")
	withdrawn := broadcastRevenue(t, rita, testhelper.EID[siteapi.EntityID](fixtures.SoukID), fixtures.BroadcastSoukID)
	assert.EqualValues(t, "0.00", withdrawn.Amount)
	assert.Zero(t, withdrawn.Orders)
	workspace := revenueOf(t, rita, testhelper.EID[siteapi.EntityID](fixtures.SoukID), siteapi.OptSiteAnalyticsRange{})
	assert.EqualValues(t, "40.00", workspace.Current.Total)
	assert.EqualValues(t, "0.00", workspace.Current.Credited)
}
