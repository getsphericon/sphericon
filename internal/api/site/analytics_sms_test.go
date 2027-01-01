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
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The handler maps the module's report (its rules are tested in internal/usecase/analyticsreport).
// Read on 16 April 2026, Gotham's texts are a delivered one at 23:30 EDT on 14 April and one
// undelivered with Twilio's 30005 half past midnight on 15 April (outbound_messages.yml).
func TestSiteAnalyticsSmsMapsTheModule(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return time.Date(2026, 4, 16, 12, 0, 0, 0, time.UTC) }))
	c := env.SiteActor(t, fixtures.GothamOwnerGusEmail)

	report, err := c.SiteAnalyticsSMSReport(t.Context(), siteapi.SiteAnalyticsSMSReportParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GothamID),
		Range:       siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	})
	require.NoError(t, err)

	assert.Equal(t, siteapi.SiteAnalyticsSMSPeriod{
		From: "2026-04-10", To: "2026-04-16",
		Sent:             2,
		Surfaces:         siteapi.SiteAnalyticsSurfaces{Transactional: 2},
		Delivered:        1,
		Undelivered:      1,
		UndeliveredRate:  0.5,
		UndeliveredCodes: []siteapi.SiteAnalyticsUndeliveredCode{{Code: siteapi.NewNilString("30005"), Messages: 1}},
	}, report.Current)
	assert.Equal(t, "2026-04-03", report.Previous.From)
	byDay := lo.SliceToMap(report.Timeseries, func(p siteapi.SiteAnalyticsSMSPoint) (string, siteapi.SiteAnalyticsSMSPoint) { return p.From, p })
	assert.Equal(t, siteapi.SiteAnalyticsSMSPoint{From: "2026-04-14", To: "2026-04-14", Sent: 1}, byDay["2026-04-14"])
	assert.Equal(t, siteapi.SiteAnalyticsSMSPoint{From: "2026-04-15", To: "2026-04-15", Sent: 1, Undelivered: 1}, byDay["2026-04-15"])
}

// A report is a path of its own per Channel, so a Channel the app does not know has none.
func TestSiteAnalyticsOfAnUnknownChannelIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	path := applink.At(paths.Site, "workspaces", testhelper.ID(fixtures.AcmeID), "analytics", "web-push").String()

	status, _ := siteGet(t, env, fixtures.OwnerJohnEmail, path)

	assert.Equal(t, http.StatusNotFound, status)
}
