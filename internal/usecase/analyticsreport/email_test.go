package analyticsreport_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func emailAt(t *testing.T, env *testhelper.TestEnv, ws int64, p reportday.Period, now time.Time) *analyticsreport.EmailReport {
	t.Helper()
	report, err := newReport(env, func() time.Time { return now }).Email(t.Context(), scoped.New(env.DB, ws), p)
	require.NoError(t, err)
	return report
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

	report := emailAt(t, env, fixtures.EmporiumID, reportday.Last(7), env.FixturesNow())

	assert.Equal(t, analyticsreport.EmailPeriod{
		Sent:            7,
		Surfaces:        analyticsreport.Surfaces{Broadcast: 1, Automation: 5, Transactional: 1},
		Cohort:          analyticsreport.ClickCohort{Tracked: 6, Clicked: 1, ClickRate: float32(1) / 6},
		Opened:          1,
		OpenRate:        float32(1) / 6,
		ClickToOpenRate: 1,
	}, withoutDays(report.Current))
}

// Fixtures (Mailroom, outbound_messages.yml): of the Broadcast emails sent three days ago, one was
// bounced and one marked as spam.
func TestTheEmailReportCountsBouncedAndComplainedEmails(t *testing.T) {
	env := testhelper.Setup(t)

	report := emailAt(t, env, fixtures.MailroomID, reportday.Last(7), env.FixturesNow())

	assert.Equal(t, 1, report.Current.Bounced)
	assert.Equal(t, 1, report.Current.Complained)
}

// Fixtures (outbound_messages.yml), Umbrella's tracking mix Broadcast three hours ago: one tracked
// email, opened and clicked; one opened and clicked before its tracking was withdrawn; one sent
// untracked. The rates are over the tracked one (ADR 0120), the two others are counted beside them,
// and the machine opens (events.yml) are counted over the tracked one too (ADR 0189).
func TestTheEmailRatesCountTrackedEmailsAndTheUntrackedOnesBeside(t *testing.T) {
	env := testhelper.Setup(t)

	report := emailAt(t, env, fixtures.UmbrellaID, reportday.Last(7), env.FixturesNow())

	assert.Equal(t, analyticsreport.EmailPeriod{
		Sent:            3,
		Surfaces:        analyticsreport.Surfaces{Broadcast: 3},
		Cohort:          analyticsreport.ClickCohort{Tracked: 1, Clicked: 1, Untracked: 2, ClickRate: 1},
		Opened:          1,
		MachineOpened:   1,
		OpenRate:        1,
		ClickToOpenRate: 1,
	}, withoutDays(report.Current))
}

// A confirmation email (ADR 0013) is no surface of the Workspace's own, so it is in no figure of
// the email report but its bounces and complaints, which list hygiene counts on every email: of
// Lumon's two, sent two days and a day ago, one was delivered and marked as spam and one bounced.
func TestAConfirmationEmailCountsOnlyInTheEmailReportsBouncedAndComplained(t *testing.T) {
	env := testhelper.Setup(t)

	report := emailAt(t, env, fixtures.LumonID, reportday.Last(7), env.FixturesNow())

	assert.Equal(t, analyticsreport.EmailPeriod{Bounced: 1, Complained: 1}, withoutDays(report.Current))
}

// Read on 14 March over 7 days, Gotham's current period is 8-14 March in New York and the previous
// one 1-7 March. Send A at 23:59 EST on 7 March (8 March in UTC) falls in the previous period;
// sends B (opened and clicked), C and D in the current one.
func TestTheEmailReportReadsThePeriodJustBeforeTheWindowToo(t *testing.T) {
	env := testhelper.Setup(t)

	report := emailAt(t, env, fixtures.GothamID, reportday.Last(7), time.Date(2026, 3, 14, 12, 0, 0, 0, time.UTC))

	assert.Equal(t, analyticsreport.EmailPeriod{
		From: "2026-03-08", To: "2026-03-14",
		Sent:            3,
		Surfaces:        analyticsreport.Surfaces{Broadcast: 3},
		Cohort:          analyticsreport.ClickCohort{Tracked: 3, Clicked: 1, ClickRate: float32(1) / 3},
		Opened:          1,
		OpenRate:        float32(1) / 3,
		ClickToOpenRate: 1,
	}, report.Current)
	assert.Equal(t, analyticsreport.EmailPeriod{
		From: "2026-03-01", To: "2026-03-07",
		Sent:     1,
		Surfaces: analyticsreport.Surfaces{Broadcast: 1},
		Cohort:   analyticsreport.ClickCohort{Tracked: 1},
	}, report.Previous)
}

// Fixtures (Gotham, America/New_York): sends at 2026-03-08 04:59Z (23:59 EST on 7 March), 05:00Z
// (midnight EST, opened and clicked), 2026-03-09 03:59Z (23:59 EDT on 8 March) and 04:00Z (9
// March). The spring-forward day is one 23-hour bucket, and every other day a zero point.
func TestTheEmailSeriesIsCutInTheWorkspaceTimeZone(t *testing.T) {
	env := testhelper.Setup(t)

	report := emailAt(t, env, fixtures.GothamID, reportday.Last(7), time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC))

	assert.Equal(t, []analyticsreport.EmailPoint{
		{From: "2026-03-04", To: "2026-03-04"},
		{From: "2026-03-05", To: "2026-03-05"},
		{From: "2026-03-06", To: "2026-03-06"},
		{From: "2026-03-07", To: "2026-03-07", Sent: 1},
		{From: "2026-03-08", To: "2026-03-08", Sent: 2, Opened: 1, Clicked: 1},
		{From: "2026-03-09", To: "2026-03-09", Sent: 1},
		{From: "2026-03-10", To: "2026-03-10"},
	}, report.Series)
}

// Each figure of the series sums to its card: sent to sent, opened and clicked to the cohort's,
// one point per Report day ending today.
func TestTheEmailSeriesReconcilesWithItsCards(t *testing.T) {
	env := testhelper.Setup(t)
	now := env.FixturesNow()

	report := emailAt(t, env, fixtures.EmporiumID, reportday.Last(7), now)

	sum := analyticsreport.EmailPoint{
		Sent:    lo.SumBy(report.Series, func(p analyticsreport.EmailPoint) int { return p.Sent }),
		Opened:  lo.SumBy(report.Series, func(p analyticsreport.EmailPoint) int { return p.Opened }),
		Clicked: lo.SumBy(report.Series, func(p analyticsreport.EmailPoint) int { return p.Clicked }),
	}
	dates := lo.Map(report.Series, func(p analyticsreport.EmailPoint, _ int) string { return p.From })
	assert.Equal(t, analyticsreport.EmailPoint{Sent: 7, Opened: 1, Clicked: 1}, sum)
	days := testhelper.TrailingDays(now.UTC(), 7)
	assert.Equal(t, days, dates, "one point per Report day, zero-filled")
}

// emailIn is the Workspace's email report over env on the clock the fixtures count from.
func emailIn(t *testing.T, env *testhelper.TestEnv, ws int64, p reportday.Period) *analyticsreport.EmailReport {
	t.Helper()
	return emailAt(t, env, ws, p, env.FixturesNow())
}

// Fixtures (outbound_messages.yml), Mailroom: of the Broadcast emails sent three days ago, B1 is
// opened and clicked, B2 opened and B3 to B5 untouched, and an Automation one went out 20 hours ago,
// untouched; sixteen days ago three more went out (opened and clicked, opened, untouched) and sixty
// days ago two (opened, untouched). Two Transactional emails of two days ago are in no cohort.
func TestTheEmailCohortIsTheTrackedEmailsOfTheWindow(t *testing.T) {
	cases := []struct {
		window                   reportday.Period
		tracked, opened, clicked int
	}{
		{reportday.Last(7), 6, 2, 1},
		{reportday.Last(30), 9, 4, 2},
		{reportday.Last(90), 11, 5, 2},
	}
	env := testhelper.Setup(t)
	for _, c := range cases {
		report := emailIn(t, env, fixtures.MailroomID, c.window).Current
		assert.Equal(t, c.tracked, report.Cohort.Tracked, c.window)
		assert.Equal(t, c.opened, report.Opened, c.window)
		assert.Equal(t, c.clicked, report.Cohort.Clicked, c.window)
		assert.InDelta(t, float64(c.opened)/float64(c.tracked), report.OpenRate, 1e-6)
		assert.InDelta(t, float64(c.clicked)/float64(c.tracked), report.Cohort.ClickRate, 1e-6)
		assert.InDelta(t, float64(c.clicked)/float64(c.opened), report.ClickToOpenRate, 1e-6)
	}
}

// Fixtures (outbound_messages.yml), Mailroom's emails over the last 7 days: 5 Broadcast ones (three
// days ago), 1 Automation one 20 hours ago and 2 Transactional ones two days ago. The ones of sixteen
// and sixty days ago are outside it.
func TestTheEmailReportSplitsEveryEmailSentBySurface(t *testing.T) {
	env := testhelper.Setup(t)

	report := emailIn(t, env, fixtures.MailroomID, reportday.Last(7))

	assert.Equal(t, analyticsreport.Surfaces{Broadcast: 5, Automation: 1, Transactional: 2}, report.Current.Surfaces)
}

// An Automation email is in the send cohort like a Broadcast one (ADR 0053): its first human open
// and click, stamped on the message, reach the figures and the series. A Transactional email is not
// in the cohort, tracked or not.
func TestAnAutomationEmailIsInTheCohortAndATransactionalOneIsNot(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	mailroom := scoped.New(env.DB, fixtures.MailroomID)
	for _, id := range []int64{fixtures.OutboundMessageMailroomAutomationID, fixtures.OutboundMessageMailroomWelcomeID} {
		for _, action := range []string{systemevent.EmailOpened, systemevent.MessageClicked} {
			// test writes: the stamps are the operations under test: the figures count the Automation's and not the Transactional one's
			err := outboundmessages.NewMessages().RecordObservation(ctx, mailroom, outboundmessages.Observation{MessageID: id, Action: action, ObservedAt: env.FixturesNow()})
			require.NoError(t, err)
		}
		stamped, err := mailroom.OutboundMessage().Get(ctx, id)
		require.NoError(t, err)
		require.NotNil(t, stamped.OpenedAt)
		require.NotNil(t, stamped.ClickedAt)
	}

	after := emailIn(t, env, fixtures.MailroomID, reportday.Last(7))

	// The week's cohort is 6 emails, 2 opened and 1 clicked (the fixtures above
	// TestTheEmailCohortIsTheTrackedEmailsOfTheWindow): the Automation's open and click are added,
	// the Transactional one's are not.
	assert.Equal(t, 6, after.Current.Cohort.Tracked)
	assert.Equal(t, 3, after.Current.Opened, "only the Automation open")
	assert.Equal(t, 2, after.Current.Cohort.Clicked, "only the Automation click")
	seriesOpened := lo.SumBy(after.Series, func(p analyticsreport.EmailPoint) int { return p.Opened })
	seriesClicked := lo.SumBy(after.Series, func(p analyticsreport.EmailPoint) int { return p.Clicked })
	assert.Equal(t, 3, seriesOpened, "the series carries the Automation open")
	assert.Equal(t, 2, seriesClicked, "the series carries the Automation click")
}

// A cohort with nothing sent, or nothing opened, has zero rates: Tally sent nothing, and Quiet's one
// marketing email in the window was never opened.
func TestAnEmailCohortWithNothingSentOrOpenedHasZeroRates(t *testing.T) {
	env := testhelper.Setup(t)
	empty := emailIn(t, env, fixtures.TallyID, reportday.Last(7)).Current
	unopened := emailIn(t, env, fixtures.QuietID, reportday.Last(7)).Current

	assert.Zero(t, empty.Cohort.Tracked)
	assert.Zero(t, empty.OpenRate)
	assert.Zero(t, empty.Cohort.ClickRate)
	assert.Zero(t, empty.ClickToOpenRate)
	assert.Equal(t, 1, unopened.Cohort.Tracked)
	assert.Zero(t, unopened.Opened)
	assert.Zero(t, unopened.OpenRate)
	assert.Zero(t, unopened.ClickToOpenRate)
}
