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

func TestSiteAnalyticsSmsRequiresAuth(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)

	_, err := c.SiteAnalyticsSmsReport(t.Context(), siteapi.SiteAnalyticsSmsReportParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.Error(t, err)
}

func TestSiteAnalyticsSmsRequiresOwnedWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteAnalyticsSmsReport(t.Context(), siteapi.SiteAnalyticsSmsReportParams{WorkspaceId: testhelper.EID[siteapi.EntityId](999999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// Every Member reads the report: the window defaults to the last 7 days.
func TestSiteAnalyticsSmsIsOpenToEveryRole(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow())
	days := testhelper.TrailingDays(env.FixturesNow().UTC(), 7)
	for _, email := range []string{fixtures.OwnerJohnEmail, fixtures.AdminAliceEmail, fixtures.MemberMaryEmail} {
		c := env.SiteActor(t, email)

		report, err := c.SiteAnalyticsSmsReport(t.Context(), siteapi.SiteAnalyticsSmsReportParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
		require.NoError(t, err, email)

		dates := lo.Map(report.Timeseries, func(p siteapi.SiteAnalyticsSmsPoint, _ int) string { return p.Date })
		assert.Equal(t, days, dates, email)
	}
}

// The handler maps the module's report (its rules are tested in internal/usecase/analyticsreport).
// Read on 16 April 2026, Gotham's texts are a delivered one at 23:30 EDT on 14 April and one
// undelivered with Twilio's 30005 half past midnight on 15 April (outbound_messages.yml).
func TestSiteAnalyticsSmsMapsTheModule(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return time.Date(2026, 4, 16, 12, 0, 0, 0, time.UTC) }))
	c := env.SiteActor(t, fixtures.GothamOwnerGusEmail)

	report, err := c.SiteAnalyticsSmsReport(t.Context(), siteapi.SiteAnalyticsSmsReportParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GothamID),
		Range:       siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	})
	require.NoError(t, err)

	assert.Equal(t, siteapi.SiteAnalyticsSmsPeriod{
		From: "2026-04-10", To: "2026-04-16",
		Sent:             2,
		Surfaces:         siteapi.SiteAnalyticsSurfaces{Transactional: 2},
		Delivered:        1,
		Undelivered:      1,
		UndeliveredRate:  0.5,
		UndeliveredCodes: []siteapi.SiteAnalyticsUndeliveredCode{{Code: siteapi.NewNilString("30005"), Messages: 1}},
	}, report.Current)
	assert.Equal(t, "2026-04-03", report.Previous.From)
	byDay := lo.SliceToMap(report.Timeseries, func(p siteapi.SiteAnalyticsSmsPoint) (string, siteapi.SiteAnalyticsSmsPoint) { return p.Date, p })
	assert.Equal(t, siteapi.SiteAnalyticsSmsPoint{Date: "2026-04-14", Sent: 1}, byDay["2026-04-14"])
	assert.Equal(t, siteapi.SiteAnalyticsSmsPoint{Date: "2026-04-15", Sent: 1, Undelivered: 1}, byDay["2026-04-15"])
}

// A report is a path of its own per Channel, so a Channel the app does not know has none.
func TestSiteAnalyticsOfAnUnknownChannelIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	path := fmt.Sprintf("/site/workspaces/%d/analytics/whatsapp", fixtures.AcmeID)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	req.AddCookie(testhelper.RequestCookie("JWT", env.SiteToken(t, fixtures.OwnerJohnEmail, nil)))

	rec := env.Serve(req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

// Every Event is kept (ADR 0215), so a text received 500 days ago counts for a period that covers
// it: on a clock 497 days back, the 7-day window holds Acme's old inbound text and none of today's.
func TestSiteAnalyticsSmsCountsATextReceived500DaysAgo(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow().AddDate(0, 0, -497))
	c := env.SiteActor(t, fixtures.MemberMaryEmail)

	report, err := c.SiteAnalyticsSmsReport(t.Context(), siteapi.SiteAnalyticsSmsReportParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		Range:       siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	})
	require.NoError(t, err)

	assert.Equal(t, int32(1), report.Current.Received)
}
