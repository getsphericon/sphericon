package external_test

import (
	"net/http"
	"testing"
	"time"
	"uuid"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

// acmeLocation is the time zone of Acme, whose dates the report's series counts in.
func acmeLocation(t *testing.T, env *testhelper.TestEnv) *time.Location {
	t.Helper()
	loc, err := timezone.Location(env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID).Timezone)
	require.NoError(t, err)
	return loc
}

func automationReport(t *testing.T, c *externalapi.Client, params externalapi.AutomationsReportParams) *externalapi.AutomationReport {
	t.Helper()
	report, err := c.AutomationsReport(t.Context(), params)
	require.NoError(t, err)
	return report
}

// The results are read from the Enrollments (#753): one that ends today counts in the current
// period under its outcome, and the period before does not move.
func TestExternalAutomationReportCountsAnEnrollmentThatEndsTodayInThePeriod(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	// The report runs on the instant the fixtures count from, so its days are known.
	clock.Set(env.FixturesNow())
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)
	loc := acmeLocation(t, env)
	params := externalapi.AutomationsReportParams{
		AutomationID: entityIDString(fixtures.AutomationTagOnEngagementID),
		From:         externalapi.NewOptDate(env.FixturesNow().In(loc).AddDate(0, 0, -13)),
	}
	// The Enrollment walks its two tag steps and completes.
	stepper := testhelper.Module[*automations.StepExecution](env)
	firstStep := env.StepIDAt(t, fixtures.AutomationRunTagOnEngagementAliceID, 0)
	// test writes: the Enrollment's step is the operation whose effect on the report the test checks
	err := stepper.Step(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.AutomationRunTagOnEngagementAliceID, firstStep)
	require.NoError(t, err)
	env.RunQueuedSteps(t, stepper)

	report := automationReport(t, c, params)

	dates := lo.Map(report.Results.Series, func(p externalapi.AutomationResultsPoint, _ int) string { return p.From })
	assert.Equal(t, testhelper.TrailingDays(env.FixturesNow().In(loc), 14), dates)
	assert.Equal(t, int32(1), report.Results.Current.Completed)
	days := testhelper.TrailingDays(env.FixturesNow().In(loc), 28)
	previous := report.Results.Previous
	assert.Equal(t, []string{days[0], days[13]}, []string{previous.From, previous.To})
	assert.Equal(t, int32(0), previous.Completed, "the period before does not move")
}

func TestExternalAutomationReportReadsThirtyDaysByDefault(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	// The report runs on the instant the fixtures count from, so its days are known.
	clock.Set(env.FixturesNow())
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)
	loc := acmeLocation(t, env)

	report := automationReport(t, c, externalapi.AutomationsReportParams{AutomationID: entityIDString(fixtures.AutomationWelcomeSeriesID)})

	email, ok := lo.Find(report.Channels, func(block externalapi.AutomationChannelFigures) bool {
		return block.OneOf.IsAutomationEmailFigures()
	})
	require.True(t, ok, "missing email report figures")
	assert.Equal(t, externalapi.FigureConfidenceLow, email.OneOf.AutomationEmailFigures.Opens.Confidence)
	dates := lo.Map(report.Results.Series, func(p externalapi.AutomationResultsPoint, _ int) string { return p.From })
	assert.Equal(t, testhelper.TrailingDays(env.FixturesNow().In(loc), 30), dates)
}

// The report shows the skipped entries of the period by reason (ADR 0127): Liam's `once` a day ago
// and Emma's `active_enrollment` three days ago; the one 500 days old is in no period.
func TestExternalAutomationReportShowsTheSkippedEntriesByReason(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)

	report := automationReport(t, c, externalapi.AutomationsReportParams{AutomationID: entityIDString(fixtures.AutomationWelcomeSeriesID)})

	assert.Equal(t, externalapi.AutomationSkippedCounts{ActiveEnrollment: 1, Once: 1}, report.Results.Current.Skipped)
	assert.Equal(t, externalapi.AutomationSkippedCounts{}, report.Results.Previous.Skipped)
}

func TestExternalAutomationReportRefusesAPeriodThatEndsAfterToday(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)

	_, err := c.AutomationsReport(t.Context(), externalapi.AutomationsReportParams{
		AutomationID: entityIDString(fixtures.AutomationWelcomeSeriesID),
		To:           externalapi.NewOptDate(time.Now().AddDate(0, 0, 3)),
	})

	problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/to")
}

func TestExternalAutomationReportIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	for name, tc := range map[string]struct {
		scope      apitokens.Scope
		automation int64
		status     int
	}{
		"of another Workspace's Automation": {apitokens.ScopeAutomationsRead, fixtures.AutomationGlobexID, http.StatusNotFound},
		"without the read scope":            {apitokens.ScopeContactsRead, fixtures.AutomationWelcomeSeriesID, http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			c := env.ExternalScoped(t, tc.scope)
			params := externalapi.AutomationsReportParams{AutomationID: entityIDString(tc.automation)}

			_, err := c.AutomationsReport(t.Context(), params)

			testhelper.ExternalRefusal(t, err, tc.status)
		})
	}
}

// The Branch and its otherwise path of the fixture Forking Automation (fixtures/automation_versions.yml).
// forkID reads an id of the fixture Forking Automation.
func forkID(s string) (id automationstep.ID) {
	if err := id.UnmarshalText([]byte(s)); err != nil {
		panic(err)
	}
	return id
}

var (
	forkBranchStep    = forkID("94720000-0000-4000-8000-000000000010")
	forkOtherwisePath = forkID("94720000-0000-4000-8000-000000000012")
)

// An integration reads each fork path's Enrollments and goals in the report (ADR 0124): Bob has no
// Tag, so he takes the Branch's otherwise.
func TestExternalAutomationReportGivesEachForkPath(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ForkingID, apitokens.ScopeAutomationsRead))

	report := automationReport(t, c, externalapi.AutomationsReportParams{AutomationID: entityIDString(fixtures.AutomationForkingID)})

	assert.Equal(t, []externalapi.AutomationPathFigures{
		{StepID: externalapi.StepID(forkBranchStep), PathID: externalapi.StepID(forkOtherwisePath), Enrollments: 1},
	}, report.Paths)
}

// The report counts, for the Wait until's Step, the Enrollments that went on at once in the
// period, by reason (past, no_date) and those beyond_bound apart. Ola's and Uma's trials have
// ended, Pam holds no trial_ends_at and Rex's ends two years ahead.
func TestExternalAutomationReportCountsTheEnrollmentsAWaitUntilLetGoOnByReason(t *testing.T) {
	newYork, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)
	// The Enrollments of AutomationJeNewYorkWaitUntilReport went on at 12:00 on 2027-01-15 in New York.
	at := time.Date(2027, time.January, 15, 12, 0, 0, 0, newYork)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.JeNewYorkID, apitokens.ScopeAutomationsRead))

	report := automationReport(t, c, externalapi.AutomationsReportParams{AutomationID: entityIDString(fixtures.AutomationJeNewYorkWaitUntilReportID)})

	assert.Equal(t, []externalapi.AutomationWaitUntilFigures{
		{StepID: externalapi.StepID(uuid.MustParse("9a3c1e52-5592-4b6e-8a1d-6f2c3b4a5d02")), Past: 2, NoDate: 1, BeyondBound: 1},
	}, report.WaitUntilSteps)
}
