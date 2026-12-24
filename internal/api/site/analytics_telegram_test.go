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

// The handler maps the module's report (its rules are tested in internal/usecase/analyticsreport).
// Read on 16 April 2026, Gotham's Telegram messages are a Transactional one at 23:30 EDT on 12
// April and one half past midnight on 13 April (outbound_messages.yml). The whole period is
// compared, so the model has no delivery field: Telegram reports none.
func TestSiteAnalyticsTelegramMapsTheModule(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return time.Date(2026, 4, 16, 12, 0, 0, 0, time.UTC) }))
	c := env.SiteActor(t, fixtures.GothamOwnerGusEmail)

	report, err := c.SiteAnalyticsTelegramReport(t.Context(), siteapi.SiteAnalyticsTelegramReportParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GothamID),
		Range:       siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	})
	require.NoError(t, err)

	assert.Equal(t, siteapi.SiteAnalyticsTelegramPeriod{
		From: "2026-04-10", To: "2026-04-16",
		Sent:     2,
		Surfaces: siteapi.SiteAnalyticsSurfaces{Transactional: 2},
	}, report.Current)
	assert.Equal(t, "2026-04-03", report.Previous.From)
	byDay := lo.SliceToMap(report.Timeseries, func(p siteapi.SiteAnalyticsTelegramPoint) (string, siteapi.SiteAnalyticsTelegramPoint) {
		return p.From, p
	})
	assert.Equal(t, siteapi.SiteAnalyticsTelegramPoint{From: "2026-04-12", To: "2026-04-12", Sent: 1}, byDay["2026-04-12"])
	assert.Equal(t, siteapi.SiteAnalyticsTelegramPoint{From: "2026-04-13", To: "2026-04-13", Sent: 1}, byDay["2026-04-13"])
}
