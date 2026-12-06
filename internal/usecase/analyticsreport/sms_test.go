package analyticsreport_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
)

func smsAt(t *testing.T, env *testhelper.TestEnv, ws int64, w analyticsreport.Window, now time.Time) *analyticsreport.SMSReport {
	t.Helper()
	report, err := newReport(env, func() time.Time { return now }).SMS(t.Context(), env.DB.Scoped(ws), w)
	require.NoError(t, err)
	return report
}

// smsByDay is the report's points by their date.
func smsByDay(report *analyticsreport.SMSReport) map[string]analyticsreport.SMSPoint {
	days := map[string]analyticsreport.SMSPoint{}
	for _, p := range report.Series {
		days[p.Date] = p
	}
	return days
}

// Fixtures (Emporium, outbound_messages.yml and events.yml), the last 7 days: six texts sent through
// its Automation and a Transactional one. Of the Automation's, four are tracked (one clicked) and
// one is not. Delivered are the clicked one and the Transactional one; undelivered two with Twilio's
// 30003, one with 30006 and one with no code. Two texts came in and one STOP. Beside them the
// Workspace sent tracked emails and Telegram messages that were clicked, a delivered email, an
// email unsubscribe and a Telegram message in: none of them counts here.
func TestTheSMSReportCountsOnlyTheWorkspacesTexts(t *testing.T) {
	env := testhelper.Setup(t)

	report := smsAt(t, env, fixtures.EmporiumID, analyticsreport.Window7Days, env.FixturesNow())

	got := report.Current
	got.From, got.To = "", ""
	assert.Equal(t, analyticsreport.SMSPeriod{
		Sent:            6,
		Surfaces:        analyticsreport.Surfaces{Automation: 5, Transactional: 1},
		Cohort:          analyticsreport.ClickCohort{Tracked: 4, Clicked: 1, Untracked: 1, ClickRate: 0.25},
		Delivered:       2,
		Undelivered:     4,
		UndeliveredRate: float32(4) / 6,
		UndeliveredCodes: []analyticsreport.UndeliveredCode{
			{Code: new("30003"), Messages: 2},
			{Code: new("30006"), Messages: 1},
			{Code: nil, Messages: 1},
		},
		Unsubscribed: 1,
		Received:     2,
	}, got)
}

// The period before the last 7 days has one delivered tracked text and one STOP.
func TestTheSMSReportReadsThePeriodJustBeforeTheWindowToo(t *testing.T) {
	env := testhelper.Setup(t)

	report := smsAt(t, env, fixtures.EmporiumID, analyticsreport.Window7Days, env.FixturesNow())

	got := report.Previous
	got.From, got.To = "", ""
	assert.Equal(t, analyticsreport.SMSPeriod{
		Sent:             1,
		Surfaces:         analyticsreport.Surfaces{Automation: 1},
		Cohort:           analyticsreport.ClickCohort{Tracked: 1},
		Delivered:        1,
		UndeliveredCodes: []analyticsreport.UndeliveredCode{},
		Unsubscribed:     1,
	}, got)
}

// Each figure of the series sums to its card: sent to sent, clicked to the cohort's clicked and
// undelivered to undelivered, on the day each text was sent.
func TestTheSMSSeriesReconcilesWithItsCards(t *testing.T) {
	env := testhelper.Setup(t)
	now := env.FixturesNow()

	report := smsAt(t, env, fixtures.EmporiumID, analyticsreport.Window7Days, now)

	var sum analyticsreport.SMSPoint
	for _, p := range report.Series {
		sum.Sent += p.Sent
		sum.Clicked += p.Clicked
		sum.Undelivered += p.Undelivered
	}
	assert.Equal(t, analyticsreport.SMSPoint{Sent: 6, Clicked: 1, Undelivered: 4}, sum)
	dates := pointDatesOf(report.Series)
	days := reportDays(t, now.UTC().Format(time.DateOnly), 7)
	assert.Equal(t, days, dates, "one point per Report day, zero-filled")
}

// Fixtures (Gotham, America/New_York): a delivered Transactional text at 23:30 EDT on 14 April and
// an undelivered one at 00:30 EDT on 15 April, both on 15 April in UTC. Every other day of the
// window is a zero point.
func TestTheSMSSeriesIsCutInTheWorkspaceTimeZone(t *testing.T) {
	env := testhelper.Setup(t)

	report := smsAt(t, env, fixtures.GothamID, analyticsreport.Window7Days, time.Date(2026, 4, 16, 12, 0, 0, 0, time.UTC))

	assert.Equal(t, map[string]analyticsreport.SMSPoint{
		"2026-04-10": {Date: "2026-04-10"},
		"2026-04-11": {Date: "2026-04-11"},
		"2026-04-12": {Date: "2026-04-12"},
		"2026-04-13": {Date: "2026-04-13"},
		"2026-04-14": {Date: "2026-04-14", Sent: 1},
		"2026-04-15": {Date: "2026-04-15", Sent: 1, Undelivered: 1},
		"2026-04-16": {Date: "2026-04-16"},
	}, smsByDay(report))
	assert.Equal(t, "2026-04-10", report.Current.From)
	assert.Equal(t, "2026-04-16", report.Current.To)
}

func pointDatesOf(series []analyticsreport.SMSPoint) []string {
	dates := make([]string, 0, len(series))
	for _, p := range series {
		dates = append(dates, p.Date)
	}
	return dates
}
