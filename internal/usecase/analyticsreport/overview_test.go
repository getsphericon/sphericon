package analyticsreport_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

func overviewAt(t *testing.T, env *testhelper.TestEnv, ws int64, p reportday.Period, now time.Time) *analyticsreport.Overview {
	t.Helper()
	m := newReport(env, func() time.Time { return now })
	ov, err := m.Overview(t.Context(), scoped.New(env.DB, ws), p)
	require.NoError(t, err)
	return ov
}

// overviewIn is the Workspace's overview over env on the clock the fixtures count from.
func overviewIn(t *testing.T, env *testhelper.TestEnv, ws int64, p reportday.Period) *analyticsreport.Overview {
	t.Helper()
	return overviewAt(t, env, ws, p, env.FixturesNow())
}

// rowChannels is the Channel of each row of the overview, in order.
func rowChannels(ov *analyticsreport.Overview) []channels.Channel {
	return lo.Map(ov.Channels, func(r analyticsreport.OverviewChannel, _ int) channels.Channel { return r.Channel })
}

// rowOf is the overview's row of ch; the test fails when it has none.
func rowOf(t *testing.T, ov *analyticsreport.Overview, ch channels.Channel) analyticsreport.OverviewChannel {
	t.Helper()
	row, found := lo.Find(ov.Channels, func(r analyticsreport.OverviewChannel) bool { return r.Channel == ch })
	require.True(t, found, "no row of %s", ch)
	return row
}

// countsOf is the figures f without their Revenue per recipient: the counts a test of the sends
// compares, the revenue tested on its own.
func countsOf(f analyticsreport.ChannelFigures) analyticsreport.ChannelFigures {
	f.RevenuePerRecipient = orders.PerRecipient{}
	return f
}

// rowsNow and rowsBefore are each row's counts of a period (countsOf), by its Channel.
func rowsNow(ov *analyticsreport.Overview) map[channels.Channel]analyticsreport.ChannelFigures {
	return lo.SliceToMap(ov.Channels, func(r analyticsreport.OverviewChannel) (channels.Channel, analyticsreport.ChannelFigures) {
		return r.Channel, countsOf(r.Current)
	})
}

func rowsBefore(ov *analyticsreport.Overview) map[channels.Channel]analyticsreport.ChannelFigures {
	return lo.SliceToMap(ov.Channels, func(r analyticsreport.OverviewChannel) (channels.Channel, analyticsreport.ChannelFigures) {
		return r.Channel, countsOf(r.Previous)
	})
}

// pointDates is the Date of each point of a series, in order.
func pointDates(series []analyticsreport.ChannelPoint) []string {
	return lo.Map(series, func(p analyticsreport.ChannelPoint, _ int) string { return p.From })
}

// sentPerDay is a series' sent by Report day.
func sentPerDay(series []analyticsreport.ChannelPoint) map[string]int {
	days := map[string]int{}
	for _, p := range series {
		days[p.From] = p.Sent
	}
	return days
}

// sentOnSomeDay is a series' points that sent anything, by Report day.
func sentOnSomeDay(series []analyticsreport.ChannelPoint) map[string]analyticsreport.ChannelPoint {
	return lo.SliceToMap(lo.Filter(series, func(p analyticsreport.ChannelPoint, _ int) bool { return p.Sent > 0 }),
		func(p analyticsreport.ChannelPoint) (string, analyticsreport.ChannelPoint) { return p.From, p })
}

// Fixtures (Emporium, outbound_messages.yml and events.yml), the last 7 days: seven emails (six
// tracked Broadcast and Automation ones, one of them clicked, and a Transactional one), five
// Telegram messages (three tracked, one clicked, one untracked and a Transactional one) and six
// texts (four tracked, one clicked, one untracked and a Transactional one), and one person who left
// each Channel. Each row counts its own Channel's alone: an SMS or Telegram click is in no email
// figure, and no rate is pooled. Emporium has no Integration: a row is there because its Channel
// sent.
func TestEachChannelRowCountsOnlyItsChannel(t *testing.T) {
	env := testhelper.Setup(t)

	ov := overviewIn(t, env, fixtures.EmporiumID, reportday.Last(7))

	order := rowChannels(ov)
	current := rowsNow(ov)
	assert.Equal(t, []channels.Channel{channels.Email, channels.Telegram, channels.SMS}, order)
	assert.Equal(t, map[channels.Channel]analyticsreport.ChannelFigures{
		channels.Email:    {Sent: 7, Tracked: 6, Clicked: 1, ClickRate: float32(1) / 6, Unsubscribed: 1},
		channels.Telegram: {Sent: 5, Tracked: 3, Clicked: 1, ClickRate: float32(1) / 3, Unsubscribed: 1},
		channels.SMS:      {Sent: 6, Tracked: 4, Clicked: 1, ClickRate: 0.25, Unsubscribed: 1},
	}, current)
}

// The period before Emporium's last 7 days has one tracked Telegram message and one tracked text,
// neither clicked, a person who left the bot and one who sent STOP.
func TestEachChannelRowHasThePeriodJustBeforeTheWindow(t *testing.T) {
	env := testhelper.Setup(t)

	ov := overviewIn(t, env, fixtures.EmporiumID, reportday.Last(7))

	previous := rowsBefore(ov)
	assert.Equal(t, map[channels.Channel]analyticsreport.ChannelFigures{
		channels.Email:    {},
		channels.Telegram: {Sent: 1, Tracked: 1, Unsubscribed: 1},
		channels.SMS:      {Sent: 1, Tracked: 1, Unsubscribed: 1},
	}, previous)
}

// The totals row sums the rows' counts, every message sent through every surface on every Channel
// among them, and has no rate: a rate over the mix of Channels would move with the mix.
func TestTheTotalsRowSumsTheCountsOfTheRows(t *testing.T) {
	env := testhelper.Setup(t)

	ov := overviewIn(t, env, fixtures.EmporiumID, reportday.Last(7))

	assert.Equal(t, analyticsreport.Totals{
		Current:  analyticsreport.TotalFigures{Sent: 18, Tracked: 13, Clicked: 3, Unsubscribed: 3},
		Previous: analyticsreport.TotalFigures{Sent: 2, Tracked: 2, Unsubscribed: 2},
	}, ov.Totals)
}

// Quiet has email and Telegram Integrations and no SMS one (integrations.yml), and in the last 7
// days sent one email and nothing on Telegram or SMS: Telegram has a row of zeros, SMS none.
func TestAChannelWithAnIntegrationAndNothingSentHasARowOfZeros(t *testing.T) {
	env := testhelper.Setup(t)

	ov := overviewIn(t, env, fixtures.QuietID, reportday.Last(7))

	order := rowChannels(ov)
	assert.Equal(t, []channels.Channel{channels.Email, channels.Telegram}, order)
	telegram := rowOf(t, ov, channels.Telegram)
	assert.Equal(t, analyticsreport.ChannelFigures{}, telegram.Current)
	assert.Equal(t, analyticsreport.ChannelFigures{}, telegram.Previous)
	sent := sentOnSomeDay(telegram.Series)
	dates := pointDates(telegram.Series)
	assert.Empty(t, sent, "a zero point for every day")
	assert.Equal(t, testhelper.TrailingDays(env.FixturesNow().UTC(), 7), dates)
}

// Read on 20 April in New York over 7 days, Gotham's current period is 14-20 April and the previous
// one 7-13 April. Its two Telegram messages went out on 12 and 13 April and its two texts on 14 and
// 15 April (outbound_messages.yml), and it has no Integration: Telegram stopped sending and keeps
// its row, with zeros now and its sends in the previous period and in the previous totals.
func TestAChannelThatSentOnlyInThePeriodBeforeKeepsItsRow(t *testing.T) {
	env := testhelper.Setup(t)

	ov := overviewAt(t, env, fixtures.GothamID, reportday.Last(7), time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC))

	order := rowChannels(ov)
	telegram := rowOf(t, ov, channels.Telegram)
	assert.Equal(t, []channels.Channel{channels.Telegram, channels.SMS}, order)
	assert.Equal(t, analyticsreport.ChannelFigures{}, countsOf(telegram.Current))
	assert.Equal(t, analyticsreport.ChannelFigures{Sent: 2}, countsOf(telegram.Previous))
	assert.Equal(t, analyticsreport.Totals{
		Current:  analyticsreport.TotalFigures{Sent: 2},
		Previous: analyticsreport.TotalFigures{Sent: 2},
	}, ov.Totals)
}

// Fixtures (outbound_messages.yml): of Mailroom's emails, 5 Broadcast ones (1 clicked) went out three days ago. Each row has one point per Report day ending today, and each figure of its series sums
// to the row's.
func TestEachRowsSeriesIsOneZeroFilledPointPerDayEndingToday(t *testing.T) {
	env := testhelper.Setup(t)
	now := env.FixturesNow()

	email := rowOf(t, overviewAt(t, env, fixtures.MailroomID, reportday.Last(7), now), channels.Email)

	dates := pointDates(email.Series)
	assert.Equal(t, testhelper.TrailingDays(now.UTC(), 7), dates)
	sent := lo.SumBy(email.Series, func(p analyticsreport.ChannelPoint) int { return p.Sent })
	clicked := lo.SumBy(email.Series, func(p analyticsreport.ChannelPoint) int { return p.Clicked })
	assert.Equal(t, email.Current.Sent, sent, "the series reconciles with the row")
	assert.Equal(t, email.Current.Clicked, clicked, "the series reconciles with the row")
	threeDaysAgo := email.Series[3]
	assert.Equal(t, 5, threeDaysAgo.Sent)
	assert.Equal(t, 1, threeDaysAgo.Clicked)
	assert.Equal(t, analyticsreport.ChannelPoint{From: email.Series[0].From, To: email.Series[0].To}, email.Series[0], "an empty day is all zeros")
}

func TestSeriesLengthFollowsTheWindow(t *testing.T) {
	env := testhelper.Setup(t)
	now := env.FixturesNow()

	month := rowOf(t, overviewAt(t, env, fixtures.MailroomID, reportday.Last(30), now), channels.Email)
	quarter := rowOf(t, overviewAt(t, env, fixtures.MailroomID, reportday.Last(90), now), channels.Email)

	monthDates := pointDates(month.Series)
	quarterDates := pointDates(quarter.Series)
	assert.Equal(t, testhelper.TrailingDays(now.UTC(), 30), monthDates)
	assert.Equal(t, testhelper.TrailingDays(now.UTC(), 90), quarterDates)
}

// The snapshot of the Contacts is their number now, whatever they opted out of: Tally's Bea is
// suppressed after a bounce, its Una opted out of Broadcasts and its Ria refused everything.
func TestContactsAreTheirTotal(t *testing.T) {
	env := testhelper.Setup(t)

	tally := overviewIn(t, env, fixtures.TallyID, reportday.Last(30))

	assert.Equal(t, analyticsreport.Contacts{Total: 4}, tally.Contacts)
}

// The snapshot counts the Automations, the active ones among them, and the runs still active or
// completed: Quiet has one active Automation of three, and Gotham's one Automation has a run in
// every state, of which one is active and three completed.
func TestAutomationsSnapshot(t *testing.T) {
	env := testhelper.Setup(t)
	quiet := overviewIn(t, env, fixtures.QuietID, reportday.Last(30))
	gotham := overviewIn(t, env, fixtures.GothamID, reportday.Last(30))

	assert.Equal(t, analyticsreport.Automations{Total: 3, Active: 1}, quiet.Automations)
	assert.Equal(t, analyticsreport.Automations{Total: 1, Active: 0, RunsActive: 1, RunsCompleted: 3}, gotham.Automations,
		"a run that reached its goal, exited or failed is not counted")
}

// An archived Automation is out of the counts, active or not: InQuietArchived is Quiet with its active
// and its inactive Automation archived, so only the draft is left.
func TestArchivedAutomationsAreNotCounted(t *testing.T) {
	env := testhelper.Setup(t)

	after := overviewIn(t, env, fixtures.InQuietArchivedID, reportday.Last(30))

	assert.Equal(t, analyticsreport.Automations{Total: 1, Active: 0}, after.Automations)
}

// Read on 14 March over 7 days, Gotham's current period is 8-14 March in New York and the previous
// one 1-7 March. Send A and the manual sign-up at 23:59 EST on 7 March (8 March in UTC) fall in the
// previous period; sends B (clicked), C and D and the six later sign-ups (one imported) in the
// current one, and two people unsubscribed from email on 8 and 9 March (events.yml). Gotham has no
// Integration and sent nothing else in the window: email is its one row.
func TestEachPeriodFigureIsReadForThePeriodJustBeforeTheWindowToo(t *testing.T) {
	env := testhelper.Setup(t)

	ov := overviewAt(t, env, fixtures.GothamID, reportday.Last(7), time.Date(2026, 3, 14, 12, 0, 0, 0, time.UTC))

	assert.Equal(t, analyticsreport.Period{From: "2026-03-08", To: "2026-03-14", NewContacts: 6}, ov.Current)
	assert.Equal(t, analyticsreport.Period{From: "2026-03-01", To: "2026-03-07", NewContacts: 1}, ov.Previous)
	order := rowChannels(ov)
	require.Equal(t, []channels.Channel{channels.Email}, order)
	email := ov.Channels[0]
	assert.Equal(t, analyticsreport.ChannelFigures{Sent: 3, Tracked: 3, Clicked: 1, ClickRate: float32(1) / 3, Unsubscribed: 2}, countsOf(email.Current))
	assert.Equal(t, analyticsreport.ChannelFigures{Sent: 1, Tracked: 1}, countsOf(email.Previous))
	assert.Equal(t, testhelper.TrailingDays(time.Date(2026, 3, 14, 0, 0, 0, 0, time.UTC), 7), pointDates(email.Series), "the series is the current period's")
}

// Fixtures (Gotham, America/New_York): sends at 2026-03-08 04:59Z (23:59 EST on 7 March), 05:00Z
// (midnight EST, clicked), 2026-03-09 03:59Z (23:59 EDT on 8 March) and 04:00Z (9 March); and at
// 2026-11-01 03:59Z (23:59 EDT on 31 October), 04:00Z, 2026-11-02 04:59Z (23:59 EST on 1 November,
// clicked) and 05:00Z (2 November). The spring-forward day is one 23-hour bucket and the fall-back
// day a 25-hour one.
func TestADaylightSavingDayIsOneBucket(t *testing.T) {
	cases := map[string]struct {
		now  time.Time
		sent map[string]int
	}{
		"spring forward": {time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC), map[string]int{
			"2026-03-04": 0, "2026-03-05": 0, "2026-03-06": 0, "2026-03-07": 1,
			"2026-03-08": 2, "2026-03-09": 1, "2026-03-10": 0,
		}},
		"fall back": {time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC), map[string]int{
			"2026-10-28": 0, "2026-10-29": 0, "2026-10-30": 0, "2026-10-31": 1,
			"2026-11-01": 2, "2026-11-02": 1, "2026-11-03": 0,
		}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			email := rowOf(t, overviewAt(t, env, fixtures.GothamID, reportday.Last(7), tc.now), channels.Email)

			assert.Equal(t, tc.sent, sentPerDay(email.Series))
			assert.Equal(t, testhelper.TrailingDays(tc.now, 7), pointDates(email.Series), "no day is skipped or doubled")
			assert.Equal(t, 4, email.Current.Sent, "the row and the series agree on the window")
			assert.Equal(t, 1, email.Series[4].Clicked)
		})
	}
}

func TestAZoneChangeMovesTheSameSendsToOtherDays(t *testing.T) {
	env := testhelper.Setup(t)
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	inNewYork := sentPerDay(rowOf(t, overviewAt(t, env, fixtures.GothamID, reportday.Last(7), now), channels.Email).Series)

	// The zone change is the transition under test: the report re-buckets its whole history the moment the zone changes.
	// test writes: the zone change is the operation under test: it must move the sends to other days
	_, err := testhelper.Module[*workspaces.Module](env).SetTimezone(t.Context(), scoped.New(env.DB, fixtures.GothamID), nil, "UTC")
	require.NoError(t, err)
	inUTC := sentPerDay(rowOf(t, overviewAt(t, env, fixtures.GothamID, reportday.Last(7), now), channels.Email).Series)

	assert.Equal(t, 1, inNewYork["2026-03-07"])
	assert.Equal(t, 0, inUTC["2026-03-07"])
	assert.Equal(t, 2, inUTC["2026-03-08"])
	assert.Equal(t, 2, inUTC["2026-03-09"])
}

func TestTodayIsTheLocalDayNotTheUTCDay(t *testing.T) {
	env := testhelper.Setup(t)
	// 02:00 UTC on 9 March is still 8 March (22:00 EDT) in New York.
	email := rowOf(t, overviewAt(t, env, fixtures.GothamID, reportday.Last(7), time.Date(2026, 3, 9, 2, 0, 0, 0, time.UTC)), channels.Email)

	assert.Equal(t, "2026-03-08", email.Series[6].From)
	assert.Equal(t, 2, email.Series[6].Sent)
}

// Read on 16 April in New York, Gotham's Telegram messages went out at 23:30 EDT on 12 April and
// half past midnight on 13 April, and its texts at 23:30 EDT on 14 April and half past midnight on
// 15 April (outbound_messages.yml): each Channel's series is cut in the Workspace time zone.
func TestEveryChannelsSeriesIsCutInTheWorkspaceTimeZone(t *testing.T) {
	env := testhelper.Setup(t)

	ov := overviewAt(t, env, fixtures.GothamID, reportday.Last(7), time.Date(2026, 4, 16, 12, 0, 0, 0, time.UTC))

	order := rowChannels(ov)
	telegram := sentOnSomeDay(rowOf(t, ov, channels.Telegram).Series)
	sms := sentOnSomeDay(rowOf(t, ov, channels.SMS).Series)
	assert.Equal(t, []channels.Channel{channels.Telegram, channels.SMS}, order)
	assert.Equal(t, map[string]analyticsreport.ChannelPoint{
		"2026-04-12": {From: "2026-04-12", To: "2026-04-12", Sent: 1},
		"2026-04-13": {From: "2026-04-13", To: "2026-04-13", Sent: 1},
	}, telegram)
	assert.Equal(t, map[string]analyticsreport.ChannelPoint{
		"2026-04-14": {From: "2026-04-14", To: "2026-04-14", Sent: 1},
		"2026-04-15": {From: "2026-04-15", To: "2026-04-15", Sent: 1},
	}, sms)
}

// Fixtures (Brightpath, orders.yml): Orders credited to clicks of its email Broadcasts, of an SMS
// and of two Telegram messages. Of the email ones, two clicked messages were sent 796 hours ago, in
// the previous 30 days (99 and 69 USD), and eight in the current ones (77 200 cents net: one of them
// is partly refunded); one Order is credited to none. Each row's Revenue per recipient is what its
// send cohort earned over the same messages, its Tracked.
func TestEachChannelRowHasTheRevenuePerRecipientOfItsSendCohort(t *testing.T) {
	env := testhelper.Setup(t)

	ov := overviewIn(t, env, fixtures.BrightpathID, reportday.Last(30))

	email, sms, telegram := rowOf(t, ov, channels.Email), rowOf(t, ov, channels.SMS), rowOf(t, ov, channels.Telegram)
	assert.Equal(t, []money.Amount{
		testhelper.USD("772.00"), testhelper.USD("168.00"), testhelper.USD("79.00"), testhelper.USD("158.00"), testhelper.USD("0"),
	}, []money.Amount{
		email.Current.RevenuePerRecipient.Amount, email.Previous.RevenuePerRecipient.Amount,
		sms.Current.RevenuePerRecipient.Amount, telegram.Current.RevenuePerRecipient.Amount,
		sms.Previous.RevenuePerRecipient.Amount,
	})
	// The denominator is the row's send cohort.
	assert.Equal(t,
		[]int{email.Current.Tracked, email.Previous.Tracked, sms.Current.Tracked, telegram.Current.Tracked},
		[]int{
			email.Current.RevenuePerRecipient.TrackedMessages, email.Previous.RevenuePerRecipient.TrackedMessages,
			sms.Current.RevenuePerRecipient.TrackedMessages, telegram.Current.RevenuePerRecipient.TrackedMessages,
		})
	assert.Equal(t, "USD", lo.FromPtr(email.Current.RevenuePerRecipient.Currency))
	assert.InDelta(t, 772.0/float64(email.Current.Tracked), lo.FromPtr(email.Current.RevenuePerRecipient.Value), 1e-9)
	assert.InDelta(t, 79.0/float64(sms.Current.Tracked), lo.FromPtr(sms.Current.RevenuePerRecipient.Value), 1e-9)
	// SMS sent nothing in the period before: no figure, never a zero.
	assert.Nil(t, sms.Previous.RevenuePerRecipient.Value)
}

// Mailroom has no Reporting currency: its email row's Revenue per recipient has no value, never a
// zero it did not count, over its send cohort all the same.
func TestARowsRevenuePerRecipientHasNoValueWithoutAReportingCurrency(t *testing.T) {
	env := testhelper.Setup(t)

	email := rowOf(t, overviewIn(t, env, fixtures.MailroomID, reportday.Last(7)), channels.Email)

	require.Positive(t, email.Current.Tracked)
	assert.Nil(t, email.Current.RevenuePerRecipient.Currency)
	assert.Nil(t, email.Current.RevenuePerRecipient.Value)
	assert.Equal(t, email.Current.Tracked, email.Current.RevenuePerRecipient.TrackedMessages)
}
