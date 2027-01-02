package site_test

import (
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

// trailingReportDays are the days of a report of n days in the Workspace, by the Instance clock.
func trailingReportDays(t *testing.T, env *testhelper.TestEnv, workspaceID int64, n int) []string {
	t.Helper()
	workspace := env.DB.Workspace.GetX(t.Context(), workspaceID)
	loc, err := timezone.Location(workspace.Timezone)
	require.NoError(t, err)
	return testhelper.TrailingDays(env.FixturesNow().In(loc), n)
}

// seriesDays are the days of a report's series.
func seriesDays(series []siteapi.AutomationResultsPoint) []string {
	return lo.Map(series, func(p siteapi.AutomationResultsPoint, _ int) string { return p.From })
}

// endedCounts are the Enrollments a period counts under each outcome.
type endedCounts struct{ Entered, Completed, GoalReached, Exited, Failed int32 }

func endedIn(period siteapi.AutomationPeriodResults) endedCounts {
	return endedCounts{period.Entered, period.Completed, period.GoalReached, period.Exited, period.Failed}
}

// The results are read from the Enrollments (#753), each counted in the period it began in and, under
// its outcome, in the one it ended in: one of Acme's seven exited today, and of Duff's Beta one completed
// yesterday, two failed this week and one the week before.
func TestTheAutomationReportCountsAnEnrollmentInThePeriodItEndedIn(t *testing.T) {
	for name, tc := range map[string]struct {
		email                     string
		workspaceID, id           int64
		wantCurrent, wantPrevious endedCounts
	}{
		"exited": {fixtures.MemberMaryEmail, fixtures.AcmeID, fixtures.AutomationJobsEmailsThenTagID, endedCounts{Entered: 7, Exited: 1}, endedCounts{}},
		"completed and failed": {fixtures.DuffOwnerDanEmail, fixtures.DuffID, fixtures.AutomationDuffActiveID,
			endedCounts{Entered: 3, Completed: 1, Failed: 2}, endedCounts{Entered: 2, Failed: 1}},
	} {
		t.Run(name, func(t *testing.T) {
			clock := testhelper.NewClock(time.Now())
			env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
			// The report runs on the instant the fixtures count from, so its days are known.
			clock.Set(env.FixturesNow())
			owner := env.SiteActor(t, tc.email)
			params := automationWeekParams(tc.workspaceID, tc.id)
			days := trailingReportDays(t, env, tc.workspaceID, 7)

			report, err := owner.SiteAutomationReportsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, days, seriesDays(report.Results.Series))
			assert.Equal(t, tc.wantCurrent, endedIn(report.Results.Current))
			assert.Equal(t, tc.wantPrevious, endedIn(report.Results.Previous))
		})
	}
}

// The report's period ends on today by the Instance clock, not the wall's: ten days ahead, the
// last day of the series is that clock's day in the Workspace time zone.
func TestTheAutomationReportEndsOnTheInstanceClocksDay(t *testing.T) {
	at := time.Now().AddDate(0, 0, 10)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := automationWeekParams(fixtures.AcmeID, fixtures.AutomationWelcomeSeriesID)
	workspace := env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID)
	loc, err := timezone.Location(workspace.Timezone)
	require.NoError(t, err)

	report, err := mary.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, testhelper.TrailingDays(at.In(loc), 7), seriesDays(report.Results.Series))
}

func TestTheAutomationReportReadsThirtyDaysByDefault(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	// The report runs on the instant the fixtures count from, so its days are known.
	clock.Set(env.FixturesNow())
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationWelcomeSeriesID)}
	days := trailingReportDays(t, env, fixtures.AcmeID, 30)

	report, err := mary.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, days, seriesDays(report.Results.Series))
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

// The frontend reads each fork path's Enrollments and goals in the report (ADR 0124): Bob has no
// Tag, so he takes the Branch's otherwise.
func TestTheAutomationReportGivesTheFrontendEachForkPath(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ForkingOwnerEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.ForkingID), AutomationID: eid(fixtures.AutomationForkingID)}

	report, err := owner.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.AutomationPathFigures{
		{StepID: siteapi.StepID(forkBranchStep), PathID: siteapi.StepID(forkOtherwisePath), Enrollments: 1},
	}, report.Paths)
}

// The report counts each reason a Wait until lets an Enrollment go on at once under a field of its
// own (ADR 0126): the stored reasons and the contract's figures name the same ones, so a reason
// added on either side fails here until the other has it.
func TestTheWaitUntilFiguresCountEveryReasonAWaitUntilGoesOn(t *testing.T) {
	figures := reflect.TypeFor[siteapi.AutomationWaitUntilFigures]()
	fields := lo.Times(figures.NumField(), func(i int) string { return strings.Split(figures.Field(i).Tag.Get("json"), ",")[0] })

	reasons := lo.Map(automationstep.WentOn("").Values(), func(v string, _ int) string { return lo.CamelCase(v) })

	assert.ElementsMatch(t, reasons, lo.Without(fields, "stepId"))
}

// The report takes the version whose Splits it reads (ADR 0192): an Automation with no Split lists
// none on its live version.
func TestTheAutomationReportListsNoSplitOfAVersionWithNone(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationWelcomeSeriesID)}

	report, err := mary.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, report.Splits)
}

// A version never published has no report, though the Automation has it: version 2 is the Welcome
// series' draft.
func TestTheAutomationReportRefusesAVersionNeverPublished(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteAutomationReportsGetParams{
		WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationWelcomeSeriesID), Version: siteapi.NewOptInt32(2),
	}

	_, err := mary.SiteAutomationReportsGet(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// The report names the Result that has the matcher of the Automation's goal, its filter included: two
// Results of Kiln count kiln_paid, one of them only for the pro plan, and none counts kiln_renewed.
func TestTheAutomationReportNamesTheResultOfItsGoal(t *testing.T) {
	for name, tc := range map[string]struct {
		automationID int64
		want         siteapi.NilEntityID
	}{
		"a goal with no filter": {fixtures.AutomationKilnPaidID, siteapi.NewNilEntityID(eid(fixtures.WorkspaceResultKilnPaidID))},
		"a goal with a filter":  {fixtures.AutomationKilnPaidProID, siteapi.NewNilEntityID(eid(fixtures.WorkspaceResultKilnPaidProID))},
		"a goal of no Result":   {fixtures.AutomationKilnRenewedID, siteapi.NilEntityID{Null: true}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
			params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.TidewaterKilnID), AutomationID: eid(tc.automationID)}

			report, err := abe.SiteAutomationReportsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, report.GoalResultID)
		})
	}
}
