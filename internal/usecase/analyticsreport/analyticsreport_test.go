package analyticsreport_test

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
)

// newReport is the use case over the Instance's modules on the clock now, with Events kept
// forever.
func newReport(env *testhelper.TestEnv, now func() time.Time) *analyticsreport.UseCase {
	return analyticsreport.New(analyticsreport.Modules{
		Clicks: linkclick.New(), Rates: testhelper.Module[*reputation.Module](env), Split: testhelper.Module[*mailboxproviders.Split](env),
		Broadcasts: testhelper.Module[*broadcasts.Module](env), Automations: testhelper.Module[*automations.Module](env),
	}, now, 0)
}

func overviewAt(t *testing.T, env *testhelper.TestEnv, ws int64, w analyticsreport.Window, now time.Time) *analyticsreport.Overview {
	t.Helper()
	m := newReport(env, func() time.Time { return now })
	ov, err := m.Overview(t.Context(), env.DB.Scoped(ws), w)
	require.NoError(t, err)
	return ov
}

// reportDays are the n Report days that end on last ("2006-01-02"), oldest first, counted in
// calendar days.
func reportDays(t *testing.T, last string, n int) []string {
	t.Helper()
	end, err := time.Parse(time.DateOnly, last)
	require.NoError(t, err)
	days := make([]string, 0, n)
	for i := n - 1; i >= 0; i-- {
		days = append(days, end.AddDate(0, 0, -i).Format(time.DateOnly))
	}
	return days
}

// pointDates is the Date of each point of an Overview series, in order.
func pointDates(series []analyticsreport.Point) []string {
	return lo.Map(series, func(p analyticsreport.Point, _ int) string { return p.Date })
}

func sentPerDay(ov *analyticsreport.Overview) map[string]int {
	days := map[string]int{}
	for _, p := range ov.Series {
		days[p.Date] = p.Sent
	}
	return days
}

func overview(t *testing.T, ws int64, w analyticsreport.Window) *analyticsreport.Overview {
	t.Helper()
	return overviewIn(t, testhelper.Setup(t), ws, w)
}

// overviewIn is the Workspace's overview over env, for a test that reads several Workspaces.
func overviewIn(t *testing.T, env *testhelper.TestEnv, ws int64, w analyticsreport.Window) *analyticsreport.Overview {
	t.Helper()
	ov, err := newReport(env, env.FixturesNow).Overview(t.Context(), env.DB.Scoped(ws), w)
	require.NoError(t, err)
	return ov
}

// Fixtures (outbound_messages.yml): Acme sent 11 Broadcast messages (5 opened, 2 clicked) three
// days ago, 10 (4, 1) nine days ago, 10 (5, 2) sixteen days ago, 9 (4, 1) twenty-four days ago, 10
// (6, 3) forty days ago and 10 (4, 1) seventy days ago. Four more unengaged marketing messages went
// out in the last 30 hours (3 Broadcast ones and 1 Automation one) and are in every window's cohort.
func TestEngagementIsCountedOverTheSendCohortOfTheWindow(t *testing.T) {
	cases := []struct {
		window                analyticsreport.Window
		sent, opened, clicked int
	}{
		{analyticsreport.Window7Days, 15, 5, 2},
		{analyticsreport.Window30Days, 44, 18, 6},
		{analyticsreport.Window90Days, 64, 28, 10},
	}
	for _, c := range cases {
		ov := overview(t, fixtures.AcmeID, c.window)
		assert.Equal(t, c.sent, ov.Current.Email.Sent, c.window)
		assert.Equal(t, c.opened, ov.Current.Email.Opened, c.window)
		assert.Equal(t, c.clicked, ov.Current.Email.Clicked, c.window)
		assert.InDelta(t, float64(c.opened)/float64(c.sent), ov.Current.Email.OpenRate, 1e-6)
		assert.InDelta(t, float64(c.clicked)/float64(c.sent), ov.Current.Email.ClickRate, 1e-6)
		assert.InDelta(t, float64(c.clicked)/float64(c.opened), ov.Current.Email.ClickToOpenRate, 1e-6)
		assert.LessOrEqual(t, ov.Current.Email.Opened, ov.Current.Email.Sent)
		assert.LessOrEqual(t, ov.Current.Email.Clicked, ov.Current.Email.Opened)
		assert.LessOrEqual(t, ov.Current.Email.OpenRate, float32(1))
	}
}

// Fixtures (outbound_messages.yml), Acme over the last 7 days: 14 Broadcast messages (11 three days
// ago, of which 3 delivered, 1 of them bounced and 1 complained, and 3 in the last 30 hours), 1
// Automation message 20 hours ago and 6 Transactional ones one to four days ago. The send of 8 days
// ago and the older ones are outside it, as are the messages never sent (pending, skipped, failed).
func TestSendingCountsEveryMessageSentInTheWindowBySurface(t *testing.T) {
	ov := overview(t, fixtures.AcmeID, analyticsreport.Window7Days)

	assert.Equal(t, analyticsreport.Sending{
		Broadcast: 14, Automation: 1, Transactional: 6,
		Delivered: 3, Bounced: 1, Complained: 1,
	}, ov.Current.Sending)
}

// The report reads the clock the fixtures count from, so "three days ago" is the day the fixtures
// fell on even when the package runs past midnight after loading them.
func TestTimeSeriesIsOneZeroFilledUTCDayPerDayEndingToday(t *testing.T) {
	env := testhelper.Setup(t)
	now := env.FixturesNow()
	ov := overviewAt(t, env, fixtures.AcmeID, analyticsreport.Window7Days, now)

	days := reportDays(t, now.UTC().Format(time.DateOnly), 7)
	dates := pointDates(ov.Series)
	require.Equal(t, days, dates)
	sent := 0
	for _, p := range ov.Series {
		sent += p.Sent
	}
	assert.Equal(t, ov.Current.Email.Sent, sent, "the series reconciles with the cards")

	threeDaysAgo := ov.Series[3]
	assert.Equal(t, 11, threeDaysAgo.Sent)
	assert.Equal(t, 5, threeDaysAgo.Opened)
	assert.Equal(t, 2, threeDaysAgo.Clicked)
	assert.Equal(t, analyticsreport.Point{Date: ov.Series[0].Date}, ov.Series[0], "an empty day is all zeros")
}

// An Automation message is in the engagement cohort like a Broadcast one (ADR 0053): its first
// human open and click, stamped on the message, reach the cards and the series. A Transactional
// message is not in the cohort, tracked or not.
func TestAnAutomationMessageIsCountedAndATransactionalOneIsNot(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	out := testhelper.Module[*outboundmessages.Module](env)
	for _, id := range []int64{fixtures.OutboundMessageAutomationSentRecentlyID, fixtures.OutboundMessageWelcomeID} {
		for _, record := range []func(context.Context, *ent.Scoped, int64, time.Time) (bool, error){out.StampOpened, out.StampClicked} {
			set, err := record(ctx, acme, id, env.FixturesNow())
			require.NoError(t, err)
			require.True(t, set)
		}
	}
	after := overviewIn(t, env, fixtures.AcmeID, analyticsreport.Window7Days)

	// The week's cohort is 15 messages, 5 opened and 2 clicked (the fixtures above
	// TestEngagementIsCountedOverTheSendCohortOfTheWindow): the Automation's open and click are
	// added, the Transactional one's are not.
	email := after.Current.Email
	assert.Equal(t, 15, email.Sent)
	assert.Equal(t, 6, email.Opened, "only the Automation open")
	assert.Equal(t, 3, email.Clicked, "only the Automation click")
	seriesOpened := lo.SumBy(after.Series, func(p analyticsreport.Point) int { return p.Opened })
	seriesClicked := lo.SumBy(after.Series, func(p analyticsreport.Point) int { return p.Clicked })
	assert.Equal(t, 6, seriesOpened, "the series carries the Automation open")
	assert.Equal(t, 3, seriesClicked, "the series carries the Automation click")
}

func TestSeriesLengthFollowsTheWindow(t *testing.T) {
	env := testhelper.Setup(t)
	now := env.FixturesNow()
	today := now.UTC().Format(time.DateOnly)

	month := overviewAt(t, env, fixtures.AcmeID, analyticsreport.Window30Days, now)
	monthDates := pointDates(month.Series)
	wantMonth := reportDays(t, today, 30)
	assert.Equal(t, wantMonth, monthDates)
	quarter := overviewAt(t, env, fixtures.AcmeID, analyticsreport.Window90Days, now)
	quarterDates := pointDates(quarter.Series)
	wantQuarter := reportDays(t, today, 90)
	assert.Equal(t, wantQuarter, quarterDates)
}

// A Contact counts as unsubscribed when its address is suppressed or opted out of everything
// (eligibility.GloballyOptedOut): Initech's Erin is suppressed after a bounce, while Globex's Pat
// opted out of Broadcasts only, and its Suppression is of another address, so Pat is still active.
func TestContactsSplitByTheGlobalOptOutPredicate(t *testing.T) {
	env := testhelper.Setup(t)
	initech := overviewIn(t, env, fixtures.InitechID, analyticsreport.Window30Days)
	globex := overviewIn(t, env, fixtures.GlobexID, analyticsreport.Window30Days)

	assert.Equal(t, analyticsreport.Contacts{Total: 2, Active: 1, Unsubscribed: 1}, initech.Contacts)
	assert.Equal(t, analyticsreport.Contacts{Total: 2, Active: 2, Unsubscribed: 0}, globex.Contacts,
		"an opt-out of one source leaves the Contact active")
}

// The snapshot counts the Automations, the active ones among them, and the runs still active or
// completed: Duff has one active Automation of three, and Gotham's one Automation has a run in
// every state, of which one is active and three completed.
func TestAutomationsSnapshot(t *testing.T) {
	env := testhelper.Setup(t)
	duff := overviewIn(t, env, fixtures.DuffID, analyticsreport.Window30Days)
	gotham := overviewIn(t, env, fixtures.GothamID, analyticsreport.Window30Days)

	assert.Equal(t, analyticsreport.Automations{Total: 3, Active: 1}, duff.Automations)
	assert.Equal(t, analyticsreport.Automations{Total: 1, Active: 0, RunsActive: 1, RunsCompleted: 3}, gotham.Automations,
		"a run that reached its goal, exited or failed is not counted")
}

// A cohort with nothing sent, or nothing opened, has zero rates: Tyrell sent nothing in the
// window, and Globex's one marketing message in it (a usage fixture) was never opened.
func TestACohortWithNothingSentOrOpenedHasZeroRates(t *testing.T) {
	env := testhelper.Setup(t)
	empty := overviewIn(t, env, fixtures.TyrellID, analyticsreport.Window7Days).Current.Email
	unopened := overviewIn(t, env, fixtures.GlobexID, analyticsreport.Window7Days).Current.Email

	assert.Zero(t, empty.Sent)
	assert.Zero(t, empty.OpenRate)
	assert.Zero(t, empty.ClickRate)
	assert.Zero(t, empty.ClickToOpenRate)
	assert.Equal(t, 1, unopened.Sent)
	assert.Zero(t, unopened.Opened)
	assert.Zero(t, unopened.OpenRate)
	assert.Zero(t, unopened.ClickToOpenRate)
}

// An archived Automation is out of the counts, active or not: of Duff's three (automations.yml:
// AutomationDuffDraft, AutomationDuffActive, AutomationDuffInactive), the active one and the
// inactive one are archived, and only the draft is left.
func TestArchivedAutomationsAreNotCounted(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	duff := env.DB.Scoped(fixtures.DuffID)
	require.NoError(t, duff.Automation().Archive(ctx, fixtures.AutomationDuffActiveID, env.FixturesNow()))
	require.NoError(t, duff.Automation().Archive(ctx, fixtures.AutomationDuffInactiveID, env.FixturesNow()))

	after := overviewIn(t, env, fixtures.DuffID, analyticsreport.Window30Days)

	assert.Equal(t, analyticsreport.Automations{Total: 1, Active: 0}, after.Automations)
}

// Fixtures (Gotham, America/New_York): sends at 2026-03-08 04:59Z (23:59 EST on 7 March), 05:00Z
// (midnight EST, opened and clicked), 2026-03-09 03:59Z (23:59 EDT on 8 March) and 04:00Z (9 March);
// and at 2026-11-01 03:59Z (23:59 EDT on 31 October), 04:00Z (opened), 2026-11-02 04:59Z (23:59 EST
// on 1 November, opened and clicked) and 05:00Z (2 November).
func TestTheSpringForwardDayIsOneTwentyThreeHourBucket(t *testing.T) {
	env := testhelper.Setup(t)
	ov := overviewAt(t, env, fixtures.GothamID, analyticsreport.Window7Days, time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC))

	want := map[string]int{
		"2026-03-04": 0, "2026-03-05": 0, "2026-03-06": 0, "2026-03-07": 1,
		"2026-03-08": 2, "2026-03-09": 1, "2026-03-10": 0,
	}
	assert.Equal(t, want, sentPerDay(ov))
	dates := pointDates(ov.Series)
	wantDays := reportDays(t, "2026-03-10", 7)
	assert.Equal(t, wantDays, dates, "no day is skipped or doubled")
	assert.Equal(t, 4, ov.Current.Email.Sent, "the cards and the series agree on the window")
}

func TestTheFallBackDayIsOneTwentyFiveHourBucket(t *testing.T) {
	env := testhelper.Setup(t)
	ov := overviewAt(t, env, fixtures.GothamID, analyticsreport.Window7Days, time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC))

	want := map[string]int{
		"2026-10-28": 0, "2026-10-29": 0, "2026-10-30": 0, "2026-10-31": 1,
		"2026-11-01": 2, "2026-11-02": 1, "2026-11-03": 0,
	}
	assert.Equal(t, want, sentPerDay(ov))
	dates := pointDates(ov.Series)
	wantDays := reportDays(t, "2026-11-03", 7)
	assert.Equal(t, wantDays, dates, "no day is skipped or doubled")
	assert.Equal(t, 2, ov.Series[4].Opened)
	assert.Equal(t, 1, ov.Series[4].Clicked)
}

func TestAZoneChangeMovesTheSameSendsToOtherDays(t *testing.T) {
	env := testhelper.Setup(t)
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	inNewYork := sentPerDay(overviewAt(t, env, fixtures.GothamID, analyticsreport.Window7Days, now))

	require.NoError(t, env.DB.Workspace.UpdateOneID(fixtures.GothamID).SetTimezone("UTC").Exec(t.Context()))
	inUTC := sentPerDay(overviewAt(t, env, fixtures.GothamID, analyticsreport.Window7Days, now))

	assert.Equal(t, 1, inNewYork["2026-03-07"])
	assert.Equal(t, 0, inUTC["2026-03-07"])
	assert.Equal(t, 2, inUTC["2026-03-08"])
	assert.Equal(t, 2, inUTC["2026-03-09"])
}

func TestTodayIsTheLocalDayNotTheUTCDay(t *testing.T) {
	env := testhelper.Setup(t)
	// 02:00 UTC on 9 March is still 8 March (22:00 EDT) in New York.
	ov := overviewAt(t, env, fixtures.GothamID, analyticsreport.Window7Days, time.Date(2026, 3, 9, 2, 0, 0, 0, time.UTC))

	assert.Equal(t, "2026-03-08", ov.Series[6].Date)
	assert.Equal(t, 2, ov.Series[6].Sent)
}

// Read on 14 March over 7 days, Gotham's current period is 8-14 March in New York and the previous
// one 1-7 March. Send A and the manual sign-up at 23:59 EST on 7 March (8 March in UTC) fall in the
// previous period; sends B (opened and clicked), C and D and the five later sign-ups (one imported)
// in the current one.
func TestEachPeriodFigureIsReadForThePeriodJustBeforeTheWindowToo(t *testing.T) {
	env := testhelper.Setup(t)

	ov := overviewAt(t, env, fixtures.GothamID, analyticsreport.Window7Days, time.Date(2026, 3, 14, 12, 0, 0, 0, time.UTC))

	assert.Equal(t, analyticsreport.Period{
		From: "2026-03-08", To: "2026-03-14",
		Sending:     analyticsreport.Sending{Broadcast: 3},
		Email:       analyticsreport.Email{MachineOpened: new(int), Sent: 3, Opened: 1, Clicked: 1, OpenRate: 1.0 / 3, ClickRate: 1.0 / 3, ClickToOpenRate: 1},
		NewContacts: 5,
	}, ov.Current)
	assert.Equal(t, analyticsreport.Period{
		From: "2026-03-01", To: "2026-03-07",
		Sending:     analyticsreport.Sending{Broadcast: 1},
		Email:       analyticsreport.Email{MachineOpened: new(int), Sent: 1},
		NewContacts: 1,
	}, ov.Previous)
	dates := pointDates(ov.Series)
	wantDays := reportDays(t, "2026-03-14", 7)
	assert.Equal(t, wantDays, dates, "the series is the current period's")
}

// Read on 14 March over 7 days (Gotham, USD): the current period has the USD Order completed on 12
// March (50.00), its 10.00 refund of 13 March and an Order in EUR the same day, counted in no sum; the
// previous one the Order of 5 March (25.00), whose refund of 15 March is after both. Every one of
// them is credited to Gotham results, through a click on email.
func TestRevenueIsReadForThePeriodJustBeforeTheWindowToo(t *testing.T) {
	env := testhelper.Setup(t)
	m := newReport(env, func() time.Time { return time.Date(2026, 3, 14, 12, 0, 0, 0, time.UTC) })

	report, err := m.Revenue(t.Context(), env.DB.Scoped(fixtures.GothamID), analyticsreport.Window7Days)
	require.NoError(t, err)

	assert.Equal(t, orders.RevenuePeriod{
		From: "2026-03-08", To: "2026-03-14",
		Total: 4000, Credited: 4000, Orders: 1, CreditedOrders: 1,
		CreditedByChannel: []orders.ChannelCredit{
			{Channel: channels.Email, Credited: 4000, CreditedOrders: 1}, {Channel: channels.Telegram}, {Channel: channels.SMS},
		},
		OtherCurrencyOrders: []orders.CurrencyOrders{{Currency: "EUR", Orders: 1}},
	}, report.Current)
	assert.Equal(t, orders.RevenuePeriod{
		From: "2026-03-01", To: "2026-03-07",
		Total: 2500, Credited: 2500, Orders: 1, CreditedOrders: 1,
		CreditedByChannel: []orders.ChannelCredit{
			{Channel: channels.Email, Credited: 2500, CreditedOrders: 1}, {Channel: channels.Telegram}, {Channel: channels.SMS},
		},
		OtherCurrencyOrders: []orders.CurrencyOrders{},
	}, report.Previous)
	dates := lo.Map(report.Series, func(day orders.RevenueDay, _ int) string { return day.Date })
	wantDays := reportDays(t, "2026-03-14", 7)
	assert.Equal(t, wantDays, dates, "the series is the current period's")
}

// Fixtures (outbound_messages.yml), Umbrella's tracking mix Broadcast three hours ago: one tracked
// message, opened and clicked; one opened and clicked before its tracking was withdrawn; one sent
// untracked. The rates are over the tracked one (ADR 0120), and the two others are counted beside
// them, for the window and on the Report day they were sent; Sending still counts all three. A
// privacy proxy opened the tracked message and the withdrawn one (events.yml): the machine count is
// over the tracked one too (ADR 0189).
func TestEngagementRatesCountTrackedMessagesAndTheUntrackedOnesBeside(t *testing.T) {
	ov := overview(t, fixtures.UmbrellaID, analyticsreport.Window7Days)

	assert.Equal(t, analyticsreport.Email{
		Sent: 1, Opened: 1, Clicked: 1, Untracked: 2, MachineOpened: new(1),
		OpenRate: 1, ClickRate: 1, ClickToOpenRate: 1,
	}, ov.Current.Email)
	assert.Equal(t, 3, ov.Current.Sending.Broadcast, "every message sent counts as a send")
	untracked, sent := 0, 0
	for _, p := range ov.Series {
		untracked += p.Untracked
		sent += p.Sent
	}
	assert.Equal(t, 2, untracked, "the series reconciles with the cards")
	assert.Equal(t, 1, sent)
}

// A confirmation email is no surface of the Workspace's own: Lumon's one, delivered two days ago
// (OutboundMessageLumonConfirmation), counts only in what became of its messages and is in no send
// cohort.
func TestAConfirmationEmailCountsOnlyInWhatBecameOfIt(t *testing.T) {
	env := testhelper.Setup(t)

	lumon := overviewIn(t, env, fixtures.LumonID, analyticsreport.Window7Days)

	assert.Equal(t, analyticsreport.Sending{Delivered: 1}, lumon.Current.Sending)
	assert.Zero(t, lumon.Current.Email.Sent)
	assert.Zero(t, lumon.Current.Email.Untracked, "untracked, and still no marketing message")
}

// Fixtures (outbound_messages.yml), Emporium over the last 7 days: six tracked marketing emails
// (five Automation ones five days ago, one of them opened and clicked, and a Broadcast one three
// days ago), and beside them three tracked Telegram and three tracked SMS messages of the same
// Automation, one of each clicked, the SMS report's further texts (two through the Automation and a
// Transactional one) and the Telegram report's (one through the Automation and a Transactional
// one). The email figures and the series are the emails' alone: an SMS or
// Telegram click has no open, so counting it would push the click-to-open rate past 1. Sending
// still counts every message sent, and its delivered the email and the two texts delivered.
func TestTheEmailFiguresCountOnlyEmailMessages(t *testing.T) {
	ov := overview(t, fixtures.EmporiumID, analyticsreport.Window7Days)

	assert.Equal(t, analyticsreport.Email{
		Sent: 6, Opened: 1, Clicked: 1, MachineOpened: new(0),
		OpenRate: float32(1) / 6, ClickRate: float32(1) / 6, ClickToOpenRate: 1,
	}, ov.Current.Email)
	var series analyticsreport.Point
	for _, p := range ov.Series {
		series.Sent += p.Sent
		series.Opened += p.Opened
		series.Clicked += p.Clicked
		series.Untracked += p.Untracked
	}
	assert.Equal(t, analyticsreport.Point{Sent: 6, Opened: 1, Clicked: 1}, series, "the series reconciles with the cards")
	assert.Equal(t, analyticsreport.Sending{Broadcast: 1, Automation: 14, Transactional: 3, Delivered: 3}, ov.Current.Sending)
}
