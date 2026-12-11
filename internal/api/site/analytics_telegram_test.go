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
)

func TestSiteAnalyticsTelegramRequiresAuth(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)

	_, err := c.SiteAnalyticsTelegramReport(t.Context(), siteapi.SiteAnalyticsTelegramReportParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.Error(t, err)
}

func TestSiteAnalyticsTelegramRequiresOwnedWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteAnalyticsTelegramReport(t.Context(), siteapi.SiteAnalyticsTelegramReportParams{WorkspaceId: testhelper.EID[siteapi.EntityId](999999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// Every Member reads the report: the window defaults to the last 7 days.
func TestSiteAnalyticsTelegramIsOpenToEveryRole(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow())
	days := testhelper.TrailingDays(env.FixturesNow().UTC(), 7)
	for _, email := range []string{fixtures.OwnerJohnEmail, fixtures.AdminAliceEmail, fixtures.MemberMaryEmail} {
		c := env.SiteActor(t, email)

		report, err := c.SiteAnalyticsTelegramReport(t.Context(), siteapi.SiteAnalyticsTelegramReportParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
		require.NoError(t, err, email)

		dates := lo.Map(report.Timeseries, func(p siteapi.SiteAnalyticsTelegramPoint, _ int) string { return p.Date })
		assert.Equal(t, days, dates, email)
	}
}

// The handler maps the module's report (its rules are tested in internal/usecase/analyticsreport).
// Read on 16 April 2026, Gotham's Telegram messages are a Transactional one at 23:30 EDT on 12
// April and one half past midnight on 13 April (outbound_messages.yml). The whole period is
// compared, so the model has no delivery field: Telegram reports none.
func TestSiteAnalyticsTelegramMapsTheModule(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return time.Date(2026, 4, 16, 12, 0, 0, 0, time.UTC) }))
	c := env.SiteActor(t, fixtures.GothamOwnerGusEmail)

	report, err := c.SiteAnalyticsTelegramReport(t.Context(), siteapi.SiteAnalyticsTelegramReportParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GothamID),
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
		return p.Date, p
	})
	assert.Equal(t, siteapi.SiteAnalyticsTelegramPoint{Date: "2026-04-12", Sent: 1}, byDay["2026-04-12"])
	assert.Equal(t, siteapi.SiteAnalyticsTelegramPoint{Date: "2026-04-13", Sent: 1}, byDay["2026-04-13"])
}

// Every Event is kept (ADR 0215), so a Telegram message received 500 days ago counts for a period
// that covers it: on a clock 497 days back, the 7-day window holds Acme's old message in and none
// of today's.
func TestSiteAnalyticsTelegramCountsAMessageReceived500DaysAgo(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow().AddDate(0, 0, -497))
	c := env.SiteActor(t, fixtures.MemberMaryEmail)

	report, err := c.SiteAnalyticsTelegramReport(t.Context(), siteapi.SiteAnalyticsTelegramReportParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		Range:       siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	})
	require.NoError(t, err)

	assert.Equal(t, int32(1), report.Current.Received)
}
