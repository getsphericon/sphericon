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
)

func telegramAt(t *testing.T, env *testhelper.TestEnv, ws int64, p reportday.Period, now time.Time) *analyticsreport.TelegramReport {
	t.Helper()
	report, err := newReport(env, func() time.Time { return now }).Telegram(t.Context(), scoped.New(env.DB, ws), p)
	require.NoError(t, err)
	return report
}

// Fixtures (Emporium, outbound_messages.yml and events.yml), the last 7 days: four Telegram
// messages sent through its Automation and a Transactional one. Of the Automation's, three are
// tracked (one clicked) and one is not. Two messages came in and one person left the bot. Beside
// them the Workspace sent tracked emails and texts that were clicked, texts in and a STOP: none of
// them counts here.
func TestTheTelegramReportCountsOnlyTheWorkspacesTelegramMessages(t *testing.T) {
	env := testhelper.Setup(t)

	report := telegramAt(t, env, fixtures.EmporiumID, reportday.Last(7), env.FixturesNow())

	got := report.Current
	got.From, got.To = "", ""
	assert.Equal(t, analyticsreport.TelegramPeriod{
		Sent:         5,
		Surfaces:     analyticsreport.Surfaces{Automation: 4, Transactional: 1},
		Cohort:       analyticsreport.ClickCohort{Tracked: 3, Clicked: 1, Untracked: 1, ClickRate: float32(1) / 3},
		Unsubscribed: 1,
		Received:     2,
	}, got)
}

// The period before the last 7 days has one tracked Telegram message, unclicked, and one person who
// left the bot.
func TestTheTelegramReportReadsThePeriodJustBeforeTheWindowToo(t *testing.T) {
	env := testhelper.Setup(t)

	report := telegramAt(t, env, fixtures.EmporiumID, reportday.Last(7), env.FixturesNow())

	got := report.Previous
	got.From, got.To = "", ""
	assert.Equal(t, analyticsreport.TelegramPeriod{
		Sent:         1,
		Surfaces:     analyticsreport.Surfaces{Automation: 1},
		Cohort:       analyticsreport.ClickCohort{Tracked: 1},
		Unsubscribed: 1,
	}, got)
}

// Each figure of the series sums to its card: sent to sent and clicked to the cohort's clicked, on
// the day each message was sent, one point per Report day.
func TestTheTelegramSeriesReconcilesWithItsCards(t *testing.T) {
	env := testhelper.Setup(t)
	now := env.FixturesNow()

	report := telegramAt(t, env, fixtures.EmporiumID, reportday.Last(7), now)

	sum := analyticsreport.TelegramPoint{
		Sent:    lo.SumBy(report.Series, func(p analyticsreport.TelegramPoint) int { return p.Sent }),
		Clicked: lo.SumBy(report.Series, func(p analyticsreport.TelegramPoint) int { return p.Clicked }),
	}
	assert.Equal(t, analyticsreport.TelegramPoint{Sent: 5, Clicked: 1}, sum)
	dates := lo.Map(report.Series, func(p analyticsreport.TelegramPoint, _ int) string { return p.From })
	days := testhelper.TrailingDays(now.UTC(), 7)
	assert.Equal(t, days, dates, "one point per Report day, zero-filled")
}

// Fixtures (Gotham, America/New_York): a Transactional Telegram message at 23:30 EDT on 12 April
// and one at 00:30 EDT on 13 April, both on 13 April in UTC. Every other day of the window is a
// zero point.
func TestTheTelegramSeriesIsCutInTheWorkspaceTimeZone(t *testing.T) {
	env := testhelper.Setup(t)

	report := telegramAt(t, env, fixtures.GothamID, reportday.Last(7), time.Date(2026, 4, 16, 12, 0, 0, 0, time.UTC))

	assert.Equal(t, []analyticsreport.TelegramPoint{
		{From: "2026-04-10", To: "2026-04-10"},
		{From: "2026-04-11", To: "2026-04-11"},
		{From: "2026-04-12", To: "2026-04-12", Sent: 1},
		{From: "2026-04-13", To: "2026-04-13", Sent: 1},
		{From: "2026-04-14", To: "2026-04-14"},
		{From: "2026-04-15", To: "2026-04-15"},
		{From: "2026-04-16", To: "2026-04-16"},
	}, report.Series)
	assert.Equal(t, "2026-04-10", report.Current.From)
	assert.Equal(t, "2026-04-16", report.Current.To)
}
