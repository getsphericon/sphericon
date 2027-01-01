package site_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The handler maps the module's report (its rules are tested in internal/usecase/analyticsreport),
// every open figure marked low confidence (ADR 0189). Read on 14 March 2026, Gotham's current week
// in New York has three Broadcast emails, one opened and clicked (outbound_messages.yml).
func TestSiteAnalyticsEmailMapsTheModule(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return time.Date(2026, 3, 14, 12, 0, 0, 0, time.UTC) }))
	gus := env.SiteActor(t, fixtures.GothamOwnerGusEmail)
	params := siteapi.SiteAnalyticsEmailReportParams{
		WorkspaceID: eid(fixtures.GothamID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	}

	report, err := gus.SiteAnalyticsEmailReport(t.Context(), params)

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
	byDay := lo.SliceToMap(report.Timeseries, func(p siteapi.SiteAnalyticsEmailPoint) (string, siteapi.SiteAnalyticsEmailPoint) { return p.From, p })
	assert.Equal(t, siteapi.SiteAnalyticsEmailPoint{From: "2026-03-09", To: "2026-03-09", Sent: 1, Opened: siteapi.OpenCount{Confidence: low}}, byDay["2026-03-09"])
	keys := testhelper.JSONKeys(t, report)
	assert.NotContains(t, keys, "eventsRetentionDays", "every Event is kept (ADR 0215)")
}

// Read on 16 July 2026, Gotham's week in New York has two human opens, both of Tuesday between 22:00 and 23:00, and a
// machine one that is not counted (events.yml). A cell per ISO weekday and hour, Monday midnight first.
func TestSiteAnalyticsOpensByHourMapsTheModule(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC) }))
	gus := env.SiteActor(t, fixtures.GothamOwnerGusEmail)
	params := siteapi.SiteAnalyticsOpensByHourParams{WorkspaceID: eid(fixtures.GothamID)}

	report, err := gus.SiteAnalyticsOpensByHour(t.Context(), params)

	require.NoError(t, err)
	low := siteapi.FigureConfidenceLow
	assert.Equal(t, siteapi.OpenCount{Value: 2, Confidence: low}, report.Opens)
	cells := lo.FlatMap(lo.RangeFrom[int32](1, 7), func(weekday int32, _ int) []siteapi.SiteAnalyticsOpensCell {
		return lo.Map(lo.RangeFrom[int32](0, 24), func(hour int32, _ int) siteapi.SiteAnalyticsOpensCell {
			return siteapi.SiteAnalyticsOpensCell{
				Weekday: weekday, Hour: hour,
				Opens: siteapi.OpenCount{Value: lo.Ternary[int32](weekday == 2 && hour == 22, 2, 0), Confidence: low},
			}
		})
	})
	assert.Equal(t, cells, report.Cells)
}

// Every Event is kept (ADR 0215), so the machine opens of the current period and of the previous
// one are both known.
func TestTheEmailReportsMachineOpensAreKnownForBothPeriods(t *testing.T) {
	now := time.Date(2026, 3, 14, 5, 0, 0, 0, time.UTC)
	zero := siteapi.OpenCount{Confidence: siteapi.FigureConfidenceLow}
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	gus := env.SiteActor(t, fixtures.GothamOwnerGusEmail)
	params := siteapi.SiteAnalyticsEmailReportParams{WorkspaceID: eid(fixtures.GothamID)}

	report, err := gus.SiteAnalyticsEmailReport(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, zero, report.Current.MachineOpened)
	assert.Equal(t, zero, report.Previous.MachineOpened)
}

// Every Event is kept (ADR 0215), so the machine-open figure is known for a period however old:
// on a clock 494 days back, the 7-day window starts 500 days ago and the figure is there, a count
// rather than null, for it and the period before.
func TestTheEmailReportsMachineOpensAreKnownForAPeriodStarting500DaysAgo(t *testing.T) {
	env := testhelper.SetupAtFixturesDaysAgo(t, 494)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteAnalyticsEmailReportParams{
		WorkspaceID: eid(fixtures.AcmeID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	}

	report, err := mary.SiteAnalyticsEmailReport(t.Context(), params)

	require.NoError(t, err)
	zero := siteapi.OpenCount{Confidence: siteapi.FigureConfidenceLow}
	assert.Equal(t, zero, report.Current.MachineOpened)
	assert.Equal(t, zero, report.Previous.MachineOpened)
	keys := testhelper.JSONKeys(t, &report.Current)
	assert.Contains(t, keys, "machineOpened")
}

// Scanned's two machine opens of the last 30 days are rows (fixtures/events.yml).
func TestSiteAnalyticsEmailReportMapsTheMachineOpens(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.RelayworksOwnerEmail)
	params := siteapi.SiteAnalyticsEmailReportParams{WorkspaceID: eid(fixtures.ScannedID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange30d)}

	report, err := owner.SiteAnalyticsEmailReport(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, int32(2), report.Current.MachineOpened.Value)
}
