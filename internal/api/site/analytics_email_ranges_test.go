package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

// The report covers the days of its range, 7 without one, zero-filled. Globex's one marketing email (a
// usage fixture, sent an hour ago by a Broadcast archived since: archiving moves no figure) is in every
// cohort, unengaged, so every rate is 0.
func TestSiteAnalyticsEmailReportCoversTheRange(t *testing.T) {
	for name, tc := range map[string]struct {
		period siteapi.OptSiteAnalyticsRange
		days   int
	}{
		"default":   {siteapi.OptSiteAnalyticsRange{}, 7},
		"a week":    {siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d), 7},
		"a month":   {siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange30d), 30},
		"a quarter": {siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange90d), 90},
	} {
		t.Run(name, func(t *testing.T) {
			clock := testhelper.NewClock(time.Now())
			env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
			// The report runs on the instant the fixtures count from, so its days are known.
			clock.Set(env.FixturesNow())
			zone, err := timezone.Location(env.DB.Workspace.GetX(t.Context(), fixtures.GlobexID).Timezone)
			require.NoError(t, err)
			jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
			params := siteapi.SiteAnalyticsEmailReportParams{WorkspaceID: eid(fixtures.GlobexID), Range: tc.period}

			report, err := jane.SiteAnalyticsEmailReport(t.Context(), params)

			require.NoError(t, err)
			dates := lo.Map(report.Timeseries, func(p siteapi.SiteAnalyticsEmailPoint, _ int) string { return p.From })
			assert.Equal(t, testhelper.TrailingDays(env.FixturesNow().In(zone), tc.days), dates)
			assert.Equal(t, int32(1), report.Current.Cohort.Tracked)
			assert.Zero(t, report.Current.Opened.Value)
			assert.Zero(t, report.Current.OpenRate.Value)
			assert.Zero(t, report.Current.Cohort.ClickRate)
			assert.Zero(t, report.Current.ClickToOpenRate.Value)
		})
	}
}

// The dates win over the range, and the previous period is as long as the one they name.
func TestSiteAnalyticsEmailReportCoversTheDatesNamed(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteAnalyticsEmailReportParams{
		WorkspaceID: eid(fixtures.GlobexID),
		Range:       siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
		From:        siteapi.NewOptDate(time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC)),
		To:          siteapi.NewOptDate(time.Date(2025, 11, 30, 0, 0, 0, 0, time.UTC)),
	}

	report, err := jane.SiteAnalyticsEmailReport(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, "2025-11-01", report.Current.From)
	assert.Equal(t, "2025-11-30", report.Current.To)
	assert.Equal(t, "2025-10-02", report.Previous.From)
	assert.Equal(t, "2025-10-31", report.Previous.To)
}

// A report cannot reach past today.
func TestSiteAnalyticsEmailReportRefusesAFutureDate(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteAnalyticsEmailReportParams{
		WorkspaceID: eid(fixtures.GlobexID),
		From:        siteapi.NewOptDate(time.Now().AddDate(0, 0, -3)),
		To:          siteapi.NewOptDate(time.Now().AddDate(0, 0, 3)),
	}

	_, err := jane.SiteAnalyticsEmailReport(t.Context(), params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Fields["to"], "to must not be after today")
}
