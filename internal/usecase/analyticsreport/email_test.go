package analyticsreport_test

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
)

func emailAt(t *testing.T, env *testhelper.TestEnv, ws int64, w analyticsreport.Window, now time.Time) *analyticsreport.EmailReport {
	t.Helper()
	report, err := newReport(env, func() time.Time { return now }).Email(t.Context(), env.DB.Scoped(ws), w)
	require.NoError(t, err)
	return report
}

// emailByDay is the report's points by their date.
func emailByDay(report *analyticsreport.EmailReport) map[string]analyticsreport.EmailPoint {
	days := map[string]analyticsreport.EmailPoint{}
	for _, p := range report.Series {
		days[p.Date] = p
	}
	return days
}

// withoutDays is a period with its first and last Report day blanked, for a test of its figures.
func withoutDays(p analyticsreport.EmailPeriod) analyticsreport.EmailPeriod {
	p.From, p.To = "", ""
	return p
}

// Fixtures (Emporium, outbound_messages.yml), the last 7 days: five tracked Automation emails five
// days ago (one opened and clicked), a tracked Broadcast email three days ago and a Transactional
// one two days ago. Beside them the Workspace sent tracked SMS and Telegram messages that were
// clicked, texts that were delivered and undelivered, and Telegram messages: none of them counts
// here, so the click-to-open rate stays within 1. No privacy proxy opened its emails.
func TestTheEmailReportCountsOnlyTheWorkspacesEmails(t *testing.T) {
	env := testhelper.Setup(t)

	report := emailAt(t, env, fixtures.EmporiumID, analyticsreport.Window7Days, env.FixturesNow())

	assert.Equal(t, analyticsreport.EmailPeriod{
		Sent:            7,
		Surfaces:        analyticsreport.Surfaces{Broadcast: 1, Automation: 5, Transactional: 1},
		Cohort:          analyticsreport.ClickCohort{Tracked: 6, Clicked: 1, ClickRate: float32(1) / 6},
		Opened:          1,
		MachineOpened:   new(0),
		OpenRate:        float32(1) / 6,
		ClickToOpenRate: 1,
	}, withoutDays(report.Current))
}

// Fixtures (Acme, outbound_messages.yml): of the Broadcast emails sent three days ago, one was
// bounced and one marked as spam.
func TestTheEmailReportCountsBouncedAndComplainedEmails(t *testing.T) {
	env := testhelper.Setup(t)

	report := emailAt(t, env, fixtures.AcmeID, analyticsreport.Window7Days, env.FixturesNow())

	assert.Equal(t, 1, report.Current.Bounced)
	assert.Equal(t, 1, report.Current.Complained)
}

// Fixtures (outbound_messages.yml), Umbrella's tracking mix Broadcast three hours ago: one tracked
// email, opened and clicked; one opened and clicked before its tracking was withdrawn; one sent
// untracked. The rates are over the tracked one (ADR 0120), the two others are counted beside them,
// and the machine opens (events.yml) are counted over the tracked one too (ADR 0189).
func TestTheEmailRatesCountTrackedEmailsAndTheUntrackedOnesBeside(t *testing.T) {
	env := testhelper.Setup(t)

	report := emailAt(t, env, fixtures.UmbrellaID, analyticsreport.Window7Days, env.FixturesNow())

	assert.Equal(t, analyticsreport.EmailPeriod{
		Sent:            3,
		Surfaces:        analyticsreport.Surfaces{Broadcast: 3},
		Cohort:          analyticsreport.ClickCohort{Tracked: 1, Clicked: 1, Untracked: 2, ClickRate: 1},
		Opened:          1,
		MachineOpened:   new(1),
		OpenRate:        1,
		ClickToOpenRate: 1,
	}, withoutDays(report.Current))
}

// A confirmation email (ADR 0013) is no surface of the Workspace's own, so it is in no figure of
// the email report but its bounces and complaints, which list hygiene counts on every email: of
// Lumon's two, sent two days and a day ago, one was delivered and marked as spam and one bounced.
func TestAConfirmationEmailCountsOnlyInTheEmailReportsBouncedAndComplained(t *testing.T) {
	env := testhelper.Setup(t)

	report := emailAt(t, env, fixtures.LumonID, analyticsreport.Window7Days, env.FixturesNow())

	assert.Equal(t, analyticsreport.EmailPeriod{MachineOpened: new(0), Bounced: 1, Complained: 1}, withoutDays(report.Current))
}

// Read on 14 March over 7 days, Gotham's current period is 8-14 March in New York and the previous
// one 1-7 March. Send A at 23:59 EST on 7 March (8 March in UTC) falls in the previous period;
// sends B (opened and clicked), C and D in the current one.
func TestTheEmailReportReadsThePeriodJustBeforeTheWindowToo(t *testing.T) {
	env := testhelper.Setup(t)

	report := emailAt(t, env, fixtures.GothamID, analyticsreport.Window7Days, time.Date(2026, 3, 14, 12, 0, 0, 0, time.UTC))

	assert.Equal(t, analyticsreport.EmailPeriod{
		From: "2026-03-08", To: "2026-03-14",
		Sent:            3,
		Surfaces:        analyticsreport.Surfaces{Broadcast: 3},
		Cohort:          analyticsreport.ClickCohort{Tracked: 3, Clicked: 1, ClickRate: float32(1) / 3},
		Opened:          1,
		MachineOpened:   new(0),
		OpenRate:        float32(1) / 3,
		ClickToOpenRate: 1,
	}, report.Current)
	assert.Equal(t, analyticsreport.EmailPeriod{
		From: "2026-03-01", To: "2026-03-07",
		Sent:          1,
		Surfaces:      analyticsreport.Surfaces{Broadcast: 1},
		Cohort:        analyticsreport.ClickCohort{Tracked: 1},
		MachineOpened: new(0),
	}, report.Previous)
}

// Fixtures (Gotham, America/New_York): sends at 2026-03-08 04:59Z (23:59 EST on 7 March), 05:00Z
// (midnight EST, opened and clicked), 2026-03-09 03:59Z (23:59 EDT on 8 March) and 04:00Z (9
// March). The spring-forward day is one 23-hour bucket, and every other day a zero point.
func TestTheEmailSeriesIsCutInTheWorkspaceTimeZone(t *testing.T) {
	env := testhelper.Setup(t)

	report := emailAt(t, env, fixtures.GothamID, analyticsreport.Window7Days, time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC))

	assert.Equal(t, map[string]analyticsreport.EmailPoint{
		"2026-03-04": {Date: "2026-03-04"},
		"2026-03-05": {Date: "2026-03-05"},
		"2026-03-06": {Date: "2026-03-06"},
		"2026-03-07": {Date: "2026-03-07", Sent: 1},
		"2026-03-08": {Date: "2026-03-08", Sent: 2, Opened: 1, Clicked: 1},
		"2026-03-09": {Date: "2026-03-09", Sent: 1},
		"2026-03-10": {Date: "2026-03-10"},
	}, emailByDay(report))
}

// Each figure of the series sums to its card: sent to sent, opened and clicked to the cohort's,
// one point per Report day ending today.
func TestTheEmailSeriesReconcilesWithItsCards(t *testing.T) {
	env := testhelper.Setup(t)
	now := env.FixturesNow()

	report := emailAt(t, env, fixtures.EmporiumID, analyticsreport.Window7Days, now)

	var sum analyticsreport.EmailPoint
	dates := make([]string, 0, len(report.Series))
	for _, p := range report.Series {
		sum.Sent += p.Sent
		sum.Opened += p.Opened
		sum.Clicked += p.Clicked
		dates = append(dates, p.Date)
	}
	assert.Equal(t, analyticsreport.EmailPoint{Sent: 7, Opened: 1, Clicked: 1}, sum)
	days := reportDays(t, now.UTC().Format(time.DateOnly), 7)
	assert.Equal(t, days, dates, "one point per Report day, zero-filled")
}

// Machine opens are Events: with Events kept for a day, the week began before the retention
// cutoff, so the machine opens of the period are unknown rather than undercounted, and the report
// says how long Events are kept.
func TestTheEmailReportLeavesMachineOpensUnknownPastTheEventRetention(t *testing.T) {
	env := testhelper.Setup(t)
	m := analyticsreport.New(analyticsreport.Modules{
		Clicks: linkclick.New(), Rates: testhelper.Module[*reputation.Module](env), Split: testhelper.Module[*mailboxproviders.Split](env),
		Broadcasts: testhelper.Module[*broadcasts.Module](env), Automations: testhelper.Module[*automations.Module](env),
	}, env.FixturesNow, 24*time.Hour)

	report, err := m.Email(t.Context(), env.DB.Scoped(fixtures.UmbrellaID), analyticsreport.Window7Days)
	require.NoError(t, err)

	assert.Nil(t, report.Current.MachineOpened)
	assert.Nil(t, report.Previous.MachineOpened)
	assert.Equal(t, 1, report.EventsRetentionDays)
}

// emailIn is the Workspace's email report over env on the clock the fixtures count from.
func emailIn(t *testing.T, env *testhelper.TestEnv, ws int64, w analyticsreport.Window) *analyticsreport.EmailReport {
	t.Helper()
	return emailAt(t, env, ws, w, env.FixturesNow())
}

// Fixtures (outbound_messages.yml): Acme sent 11 Broadcast emails (5 opened, 2 clicked) three days
// ago, 10 (4, 1) nine days ago, 10 (5, 2) sixteen days ago, 9 (4, 1) twenty-four days ago, 10 (6, 3)
// forty days ago and 10 (4, 1) seventy days ago. Four more unengaged marketing emails went out in
// the last 30 hours (3 Broadcast ones and 1 Automation one) and are in every window's cohort.
func TestTheEmailCohortIsTheTrackedEmailsOfTheWindow(t *testing.T) {
	cases := []struct {
		window                   analyticsreport.Window
		tracked, opened, clicked int
	}{
		{analyticsreport.Window7Days, 15, 5, 2},
		{analyticsreport.Window30Days, 44, 18, 6},
		{analyticsreport.Window90Days, 64, 28, 10},
	}
	for _, c := range cases {
		report := emailIn(t, testhelper.Setup(t), fixtures.AcmeID, c.window).Current
		assert.Equal(t, c.tracked, report.Cohort.Tracked, c.window)
		assert.Equal(t, c.opened, report.Opened, c.window)
		assert.Equal(t, c.clicked, report.Cohort.Clicked, c.window)
		assert.InDelta(t, float64(c.opened)/float64(c.tracked), report.OpenRate, 1e-6)
		assert.InDelta(t, float64(c.clicked)/float64(c.tracked), report.Cohort.ClickRate, 1e-6)
		assert.InDelta(t, float64(c.clicked)/float64(c.opened), report.ClickToOpenRate, 1e-6)
	}
}

// Fixtures (outbound_messages.yml), Acme's emails over the last 7 days: 14 Broadcast ones (11 three
// days ago and 3 in the last 30 hours), 1 Automation one 20 hours ago and 6 Transactional ones one
// to four days ago. The send of 8 days ago and the older ones are outside it, as are the messages
// never sent (pending, skipped, failed).
func TestTheEmailReportSplitsEveryEmailSentBySurface(t *testing.T) {
	env := testhelper.Setup(t)

	report := emailIn(t, env, fixtures.AcmeID, analyticsreport.Window7Days)

	assert.Equal(t, analyticsreport.Surfaces{Broadcast: 14, Automation: 1, Transactional: 6}, report.Current.Surfaces)
}

// An Automation email is in the send cohort like a Broadcast one (ADR 0053): its first human open
// and click, stamped on the message, reach the figures and the series. A Transactional email is not
// in the cohort, tracked or not.
func TestAnAutomationEmailIsInTheCohortAndATransactionalOneIsNot(t *testing.T) {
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

	after := emailIn(t, env, fixtures.AcmeID, analyticsreport.Window7Days)

	// The week's cohort is 15 emails, 5 opened and 2 clicked (the fixtures above
	// TestTheEmailCohortIsTheTrackedEmailsOfTheWindow): the Automation's open and click are added,
	// the Transactional one's are not.
	assert.Equal(t, 15, after.Current.Cohort.Tracked)
	assert.Equal(t, 6, after.Current.Opened, "only the Automation open")
	assert.Equal(t, 3, after.Current.Cohort.Clicked, "only the Automation click")
	seriesOpened := lo.SumBy(after.Series, func(p analyticsreport.EmailPoint) int { return p.Opened })
	seriesClicked := lo.SumBy(after.Series, func(p analyticsreport.EmailPoint) int { return p.Clicked })
	assert.Equal(t, 6, seriesOpened, "the series carries the Automation open")
	assert.Equal(t, 3, seriesClicked, "the series carries the Automation click")
}

// A cohort with nothing sent, or nothing opened, has zero rates: Tyrell sent nothing in the
// window, and Globex's one marketing email in it (a usage fixture) was never opened.
func TestAnEmailCohortWithNothingSentOrOpenedHasZeroRates(t *testing.T) {
	env := testhelper.Setup(t)
	empty := emailIn(t, env, fixtures.TyrellID, analyticsreport.Window7Days).Current
	unopened := emailIn(t, env, fixtures.GlobexID, analyticsreport.Window7Days).Current

	assert.Zero(t, empty.Cohort.Tracked)
	assert.Zero(t, empty.OpenRate)
	assert.Zero(t, empty.Cohort.ClickRate)
	assert.Zero(t, empty.ClickToOpenRate)
	assert.Equal(t, 1, unopened.Cohort.Tracked)
	assert.Zero(t, unopened.Opened)
	assert.Zero(t, unopened.OpenRate)
	assert.Zero(t, unopened.ClickToOpenRate)
}
