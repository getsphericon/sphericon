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

func automationResults(t *testing.T, c *siteapi.Client, params siteapi.SiteAutomationReportsGetParams) siteapi.AutomationResults {
	t.Helper()
	res, err := c.SiteAutomationReportsGet(t.Context(), params)
	require.NoError(t, err)
	report := res
	return report.Results
}

// The results are read from the Enrollments (#753): one that ends today counts in the current
// period under its outcome, and the period before does not move.
func TestTheAutomationReportCountsAnEnrollmentThatEndsTodayInThePeriod(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	// The report runs on the instant the fixtures count from, so its days are known.
	clock.Set(env.FixturesNow())
	loc, err := timezone.Location(env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID).Timezone)
	require.NoError(t, err)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteAutomationReportsGetParams{
		WorkspaceID:  testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		AutomationID: idStr(fixtures.AutomationTagOnEngagementID),
		Period:       siteapi.NewOptAutomationReportPeriod(siteapi.AutomationReportPeriod7d),
	}
	before := automationResults(t, c, params)

	// test writes: the exit of the Enrollment today is the transition the report must count in the period
	exited, err := env.ExitEnrollment(t.Context(), env.DB.Scoped(fixtures.AcmeID), fixtures.AutomationTagOnEngagementID, fixtures.ContactAliceID)
	require.NoError(t, err)
	require.True(t, exited)
	after := automationResults(t, c, params)

	assert.Equal(t, siteapi.AutomationReportPeriod7d, after.Period)
	dates := lo.Map(after.Series, func(p siteapi.AutomationResultsPoint, _ int) string { return p.Date })
	assert.Equal(t, testhelper.TrailingDays(env.FixturesNow().In(loc), 7), dates)
	assert.Equal(t, before.Current.Exited+1, after.Current.Exited)
	assert.Equal(t, before.Previous, after.Previous)
}

// The report's period ends on today by the Instance clock, not the wall's: ten days ahead, the
// last day of the series is that clock's day in the Workspace time zone.
func TestTheAutomationReportEndsOnTheInstanceClocksDay(t *testing.T) {
	at := time.Now().AddDate(0, 0, 10)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	loc, err := timezone.Location(env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID).Timezone)
	require.NoError(t, err)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	today := at.In(loc).Format(time.DateOnly)

	results := automationResults(t, c, siteapi.SiteAutomationReportsGetParams{
		WorkspaceID:  testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		AutomationID: idStr(fixtures.AutomationWelcomeSeriesID),
	})

	require.NotEmpty(t, results.Series)
	last := results.Series[len(results.Series)-1]
	assert.Equal(t, today, last.Date, "the series ends on the Instance clock's day")
}

func TestTheAutomationReportReadsThirtyDaysByDefault(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	// The report runs on the instant the fixtures count from, so its days are known.
	clock.Set(env.FixturesNow())
	loc, err := timezone.Location(env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID).Timezone)
	require.NoError(t, err)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)

	results := automationResults(t, c, siteapi.SiteAutomationReportsGetParams{
		WorkspaceID:  testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		AutomationID: idStr(fixtures.AutomationWelcomeSeriesID),
	})

	assert.Equal(t, siteapi.AutomationReportPeriod30d, results.Period)
	dates := lo.Map(results.Series, func(p siteapi.AutomationResultsPoint, _ int) string { return p.Date })
	assert.Equal(t, testhelper.TrailingDays(env.FixturesNow().In(loc), 30), dates)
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

// The console reads each fork path's Enrollments and goals in the report (ADR 0124): Bob has no
// Tag, so he takes the Branch's otherwise.
func TestTheAutomationReportGivesTheConsoleEachForkPath(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	report, err := env.SiteActor(t, fixtures.ForkingOwnerEmail).SiteAutomationReportsGet(ctx, siteapi.SiteAutomationReportsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ForkingID), AutomationID: idStr(fixtures.AutomationForkingID),
	})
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
// none on its live version, and a version it never published is not found.
func TestTheAutomationReportReadsASplitsVersionAndRefusesAnUnknownOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteAutomationReportsGetParams{
		WorkspaceID:  testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		AutomationID: idStr(fixtures.AutomationWelcomeSeriesID),
	}

	live, err := c.SiteAutomationReportsGet(t.Context(), params)
	params.Version = siteapi.NewOptInt32(99)
	_, unknown := c.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, live.Splits)
	testhelper.SiteRefusal(t, unknown, http.StatusNotFound)
}
