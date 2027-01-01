package analyticsreport_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

func resultsAt(t *testing.T, env *testhelper.TestEnv, ws int64, in analyticsreport.ResultsInput, now time.Time) *analyticsreport.Results {
	t.Helper()
	results, err := newReport(env, func() time.Time { return now }).Results(t.Context(), scoped.New(env.DB, ws), in)
	require.NoError(t, err)
	return results
}

// resultsRow is the row of ch; the test fails when there is none.
func resultsRow(t *testing.T, results *analyticsreport.Results, ch channels.Channel) *analyticsreport.ChannelResults {
	t.Helper()
	row, found := lo.Find(results.Channels, func(r *analyticsreport.ChannelResults) bool { return r.Channel == ch })
	require.True(t, found, "no row of %s", ch)
	return row
}

func day(y int, m time.Month, d int) *time.Time {
	return new(time.Date(y, m, d, 0, 0, 0, 0, time.UTC))
}

// lastWeek is the frontend's shortest window, which its reports are compared over.
var lastWeek = analyticsreport.ResultsInput{Period: reportday.Last(7)}

// An agent and the frontend never disagree (ADR 0370): over the same days Emporium's rows hold the
// figures of the frontend's email, SMS and Telegram reports, but for the codes of undelivered texts.
func TestTheResultsHoldTheFiguresOfTheFrontendsReports(t *testing.T) {
	env := testhelper.Setup(t)
	now := env.FixturesNow()
	m := newReport(env, func() time.Time { return now })
	s := scoped.New(env.DB, fixtures.EmporiumID)
	sms, err := m.SMS(t.Context(), s, reportday.Last(7))
	require.NoError(t, err)
	telegram, err := m.Telegram(t.Context(), s, reportday.Last(7))
	require.NoError(t, err)
	email := emailAt(t, env, fixtures.EmporiumID, reportday.Last(7), now)
	overview := overviewAt(t, env, fixtures.EmporiumID, reportday.Last(7), now)

	results := resultsAt(t, env, fixtures.EmporiumID, lastWeek, now)

	frontendEmails := rowOf(t, overview, channels.Email)
	emails, texts, chats := resultsRow(t, results, channels.Email), resultsRow(t, results, channels.SMS), resultsRow(t, results, channels.Telegram)
	assert.Equal(t, email.Current, emails.Email.Current.EmailPeriod)
	assert.Equal(t, email.Previous, emails.Email.Previous.EmailPeriod)
	sms.Current.UndeliveredCodes, sms.Previous.UndeliveredCodes = nil, nil
	assert.Equal(t, sms.Current, texts.SMS.Current.SMSPeriod)
	assert.Equal(t, sms.Previous, texts.SMS.Previous.SMSPeriod)
	assert.Equal(t, telegram.Current, chats.Telegram.Current.TelegramPeriod)
	assert.Equal(t, telegram.Previous, chats.Telegram.Previous.TelegramPeriod)
	assert.Equal(t, frontendEmails.Current.RevenuePerRecipient, emails.RevenuePerRecipient)
	assert.Equal(t, overview.Current, results.Current)
	assert.Equal(t, overview.Previous, results.Previous)
	assert.Equal(t, overview.Contacts, results.Contacts)
}

// Who came and who left, and who can be reached now, are Subscribed people's.
func TestTheResultsCountSubscriptionsAsSubscribedPeopleDoes(t *testing.T) {
	env := testhelper.Setup(t)
	now := env.FixturesNow()
	people, err := newReport(env, func() time.Time { return now }).SubscribedPeople(t.Context(), scoped.New(env.DB, fixtures.EmporiumID), reportday.Last(7))
	require.NoError(t, err)
	frontend, found := lo.Find(people.Channels, func(c analyticsreport.ChannelSubscribers) bool { return c.Channel == channels.Telegram })
	require.True(t, found)

	row := resultsRow(t, resultsAt(t, env, fixtures.EmporiumID, lastWeek, now), channels.Telegram)

	assert.Equal(t, frontend.Current, row.Reachable)
	assert.Equal(t, 1, row.Telegram.Current.Flow.Unsubscribed)
	assert.Equal(t, lo.SumBy(frontend.Series, func(p analyticsreport.SubscribedPoint) int { return p.Subscribed }), row.Telegram.Current.Flow.Subscribed)
}

// Gotham in New York: its two Telegram messages went out on 12 and 13 April and its two texts on 14
// and 15 April (outbound_messages.yml).
func TestTheResultsAreOfTheDatesNamed(t *testing.T) {
	env := testhelper.Setup(t)
	in := analyticsreport.ResultsInput{Period: reportday.Between(day(2026, 4, 13), day(2026, 4, 14))}

	results := resultsAt(t, env, fixtures.GothamID, in, time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC))

	assert.Equal(t, "2026-04-13", results.Current.From)
	assert.Equal(t, "2026-04-14", results.Current.To)
	assert.Equal(t, "2026-04-11", results.Previous.From)
	assert.Equal(t, "2026-04-12", results.Previous.To)
	telegram, sms := resultsRow(t, results, channels.Telegram), resultsRow(t, results, channels.SMS)
	assert.Equal(t, 1, telegram.Telegram.Current.Sent)
	assert.Equal(t, 1, telegram.Telegram.Previous.Sent)
	assert.Equal(t, 1, sms.SMS.Current.Sent)
	assert.Zero(t, sms.SMS.Previous.Sent)
}

func TestTheResultsHaveNoSeriesUnlessAsked(t *testing.T) {
	env := testhelper.Setup(t)

	results := resultsAt(t, env, fixtures.EmporiumID, lastWeek, env.FixturesNow())
	emails := resultsRow(t, results, channels.Email)

	assert.Nil(t, results.Revenue.Series)
	assert.Nil(t, emails.Email.Series)
}

// Gotham's Movements in New York (order_movements.yml): the USD Order of 5 March for 25.00, refunded
// 10.00 on 15 March, and the one of 12 March for 50.00, refunded 10.00 on 13 March, all of them
// credited; the Order in EUR is in no sum.
func TestTheRevenueSeriesHasTheAttributedPartOfEachWeek(t *testing.T) {
	env := testhelper.Setup(t)
	in := analyticsreport.ResultsInput{
		Period:   reportday.Between(day(2026, 3, 4), day(2026, 3, 14)),
		Interval: new(reportday.IntervalWeek),
	}

	revenue := resultsAt(t, env, fixtures.GothamID, in, time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)).Revenue

	assert.Equal(t, "USD", lo.FromPtr(revenue.Currency))
	assert.Equal(t, []analyticsreport.RevenueFigures{
		{From: "2026-03-04", To: "2026-03-08", Total: testhelper.USD("25.00"), Credited: testhelper.USD("25.00"), Orders: 1, CreditedOrders: 1},
		{From: "2026-03-09", To: "2026-03-14", Total: testhelper.USD("40.00"), Credited: testhelper.USD("40.00"), Orders: 1, CreditedOrders: 1},
	}, revenue.Series)
	assert.Equal(t, analyticsreport.RevenueFigures{
		From: "2026-03-04", To: "2026-03-14", Total: testhelper.USD("65.00"), Credited: testhelper.USD("65.00"), Orders: 2, CreditedOrders: 2,
	}, revenue.Current)
}

// Mailroom's Broadcast emails went out three days ago: they are in that day's point alone, with its
// own rates, and the points sum to the row.
func TestAPointOfASeriesHasTheFiguresOfItsDays(t *testing.T) {
	env := testhelper.Setup(t)
	in := analyticsreport.ResultsInput{Period: reportday.Last(7), Interval: new(reportday.IntervalDay)}

	email := resultsRow(t, resultsAt(t, env, fixtures.MailroomID, in, env.FixturesNow()), channels.Email).Email

	days := lo.Map(email.Series, func(p analyticsreport.EmailFigures, _ int) string { return p.From })
	assert.Equal(t, testhelper.TrailingDays(env.FixturesNow().UTC(), 7), days)
	assert.Equal(t, 5, email.Series[3].Surfaces.Broadcast)
	assert.Equal(t, 1, email.Series[3].Cohort.Clicked)
	assert.InDelta(t, float64(email.Series[3].Cohort.Clicked)/float64(email.Series[3].Cohort.Tracked), email.Series[3].Cohort.ClickRate, 0.0001)
	assert.Equal(t, email.Current.Sent, lo.SumBy(email.Series, func(p analyticsreport.EmailFigures) int { return p.Sent }))
	assert.Equal(t, email.Current.Bounced, lo.SumBy(email.Series, func(p analyticsreport.EmailFigures) int { return p.Bounced }))
}

func TestASeriesByDayOverAYearIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	in := analyticsreport.ResultsInput{Period: reportday.Last(365), Interval: new(reportday.IntervalDay)}

	_, err := newReport(env, env.FixturesNow).Results(t.Context(), scoped.New(env.DB, fixtures.EmporiumID), in)

	require.ErrorIs(t, err, reportday.ErrIntervalTooFine)
}
