package site_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteAnalyticsEmailRequiresAuth(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)

	_, err := c.SiteAnalyticsEmailReport(t.Context(), siteapi.SiteAnalyticsEmailReportParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.Error(t, err)
}

func TestSiteAnalyticsEmailRequiresOwnedWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteAnalyticsEmailReport(t.Context(), siteapi.SiteAnalyticsEmailReportParams{WorkspaceId: testhelper.EID[siteapi.EntityId](999999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// Every Member reads the report: the window defaults to the last 7 days.
func TestSiteAnalyticsEmailIsOpenToEveryRole(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow())
	days := testhelper.TrailingDays(env.FixturesNow().UTC(), 7)
	for _, email := range []string{fixtures.OwnerJohnEmail, fixtures.AdminAliceEmail, fixtures.MemberMaryEmail} {
		c := env.SiteActor(t, email)

		report, err := c.SiteAnalyticsEmailReport(t.Context(), siteapi.SiteAnalyticsEmailReportParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
		require.NoError(t, err, email)

		dates := lo.Map(report.Timeseries, func(p siteapi.SiteAnalyticsEmailPoint, _ int) string { return p.Date })
		assert.Equal(t, days, dates, email)
	}
}

// The handler maps the module's report (its rules are tested in internal/usecase/analyticsreport),
// every open figure marked low confidence (ADR 0189). Read on 14 March 2026, Gotham's current week
// in New York has three Broadcast emails, one opened and clicked (outbound_messages.yml).
func TestSiteAnalyticsEmailMapsTheModule(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return time.Date(2026, 3, 14, 12, 0, 0, 0, time.UTC) }))
	c := env.SiteActor(t, fixtures.GothamOwnerGusEmail)

	report, err := c.SiteAnalyticsEmailReport(t.Context(), siteapi.SiteAnalyticsEmailReportParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GothamID),
		Range:       siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	})
	require.NoError(t, err)

	low := siteapi.FigureConfidenceLow
	assert.Equal(t, siteapi.SiteAnalyticsEmailPeriod{
		From: "2026-03-08", To: "2026-03-14",
		Sent:            3,
		Surfaces:        siteapi.SiteAnalyticsSurfaces{Broadcast: 3},
		Cohort:          siteapi.SiteAnalyticsClickCohort{Tracked: 3, Clicked: 1, ClickRate: float32(1) / 3},
		Opened:          siteapi.OpenCount{Value: 1, Confidence: low},
		MachineOpened:   siteapi.OpenCount{Value: 0, Confidence: low},
		OpenRate:        siteapi.OpenRate{Value: float32(1) / 3, Confidence: low},
		ClickToOpenRate: siteapi.OpenRate{Value: 1, Confidence: low},
	}, report.Current)
	assert.Equal(t, "2026-03-01", report.Previous.From)
	byDay := lo.SliceToMap(report.Timeseries, func(p siteapi.SiteAnalyticsEmailPoint) (string, siteapi.SiteAnalyticsEmailPoint) { return p.Date, p })
	assert.Equal(t, siteapi.SiteAnalyticsEmailPoint{Date: "2026-03-09", Sent: 1, Opened: siteapi.OpenCount{Confidence: low}}, byDay["2026-03-09"])
	keys := testhelper.JSONKeys(t, report)
	assert.NotContains(t, keys, "eventsRetentionDays", "every Event is kept (ADR 0215)")
}

// Email metrics became the email report, and Opens by hour and Deliverability its pages: the old
// paths answer nothing, with no redirect.
func TestSiteAnalyticsOldEmailPathsAreGone(t *testing.T) {
	env := testhelper.Setup(t)
	token := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	for _, report := range []string{"opens-by-hour", "deliverability", "email-metrics"} {
		path := fmt.Sprintf("/site/workspaces/%d/analytics/%s", fixtures.AcmeID, report)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		req.AddCookie(testhelper.RequestCookie("JWT", token))

		rec := env.Serve(req)

		assert.Equal(t, http.StatusNotFound, rec.Code, report)
	}
}

// The Opens by hour page of the email report is open to every role, refused without a session,
// and reads the Workspace time zone (cells are tested in internal/usecase/analyticsreport).
func TestSiteAnalyticsOpensByHourRequiresAuth(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)

	_, err := c.SiteAnalyticsOpensByHour(t.Context(), siteapi.SiteAnalyticsOpensByHourParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.Error(t, err)
}

func TestSiteAnalyticsOpensByHourMapsTheModule(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	res, err := c.SiteAnalyticsOpensByHour(t.Context(), siteapi.SiteAnalyticsOpensByHourParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	report := res

	slots := lo.Map(report.Cells, func(cell siteapi.SiteAnalyticsOpensCell, _ int) [2]int32 { return [2]int32{cell.Weekday, cell.Hour} })
	assert.Equal(t, everyWeekHour(), slots, "one cell per ISO weekday and hour, Monday midnight first")
	var sum int32
	for _, cell := range report.Cells {
		assert.Equal(t, siteapi.FigureConfidenceLow, cell.Opens.Confidence)
		sum += cell.Opens.Value
	}
	assert.Equal(t, siteapi.FigureConfidenceLow, report.Opens.Confidence)
	assert.Equal(t, report.Opens.Value, sum)
}

// everyWeekHour is each ISO weekday and hour of a week, Monday midnight first: the cells of the
// Opens by hour report.
func everyWeekHour() [][2]int32 {
	slots := make([][2]int32, 0, 7*24)
	for weekday := int32(1); weekday <= 7; weekday++ {
		for hour := range int32(24) {
			slots = append(slots, [2]int32{weekday, hour})
		}
	}
	return slots
}

// Every Event is kept (ADR 0215), so the machine opens of the current period and of the previous
// one are both known.
func TestTheEmailReportsMachineOpensAreKnownForBothPeriods(t *testing.T) {
	now := time.Date(2026, 3, 14, 5, 0, 0, 0, time.UTC)
	zero := siteapi.OpenCount{Confidence: siteapi.FigureConfidenceLow}
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	client := env.SiteActor(t, fixtures.GothamOwnerGusEmail)

	report, err := client.SiteAnalyticsEmailReport(t.Context(), siteapi.SiteAnalyticsEmailReportParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GothamID)})

	require.NoError(t, err)
	assert.Equal(t, zero, report.Current.MachineOpened)
	assert.Equal(t, zero, report.Previous.MachineOpened)
}

// Every Event is kept (ADR 0215), so the machine-open figure is known for a period however old:
// on a clock 494 days back, the 7-day window starts 500 days ago and the figure is there, a count
// rather than null, for it and the period before.
func TestTheEmailReportsMachineOpensAreKnownForAPeriodStarting500DaysAgo(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow().AddDate(0, 0, -494))
	c := env.SiteActor(t, fixtures.MemberMaryEmail)

	report, err := c.SiteAnalyticsEmailReport(t.Context(), siteapi.SiteAnalyticsEmailReportParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		Range:       siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	})
	require.NoError(t, err)

	zero := siteapi.OpenCount{Confidence: siteapi.FigureConfidenceLow}
	assert.Equal(t, zero, report.Current.MachineOpened)
	assert.Equal(t, zero, report.Previous.MachineOpened)
	keys := testhelper.JSONKeys(t, &report.Current)
	assert.Contains(t, keys, "machineOpened")
}
