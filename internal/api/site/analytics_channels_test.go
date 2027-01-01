package site_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// channelReports are the Channel reports and what the three share: a report per Channel reads
// the same way for a visitor, an outsider and a Member. dates reads the report and returns the
// days of its series.
var channelReports = []struct {
	name  string
	dates func(ctx context.Context, c *siteapi.Client, workspace siteapi.EntityID) ([]string, error)
}{
	{"email", func(ctx context.Context, c *siteapi.Client, workspace siteapi.EntityID) ([]string, error) {
		report, err := c.SiteAnalyticsEmailReport(ctx, siteapi.SiteAnalyticsEmailReportParams{WorkspaceID: workspace})
		if err != nil {
			return nil, err
		}
		return lo.Map(report.Timeseries, func(p siteapi.SiteAnalyticsEmailPoint, _ int) string { return p.From }), nil
	}},
	{"sms", func(ctx context.Context, c *siteapi.Client, workspace siteapi.EntityID) ([]string, error) {
		report, err := c.SiteAnalyticsSMSReport(ctx, siteapi.SiteAnalyticsSMSReportParams{WorkspaceID: workspace})
		if err != nil {
			return nil, err
		}
		return lo.Map(report.Timeseries, func(p siteapi.SiteAnalyticsSMSPoint, _ int) string { return p.From }), nil
	}},
	{"telegram", func(ctx context.Context, c *siteapi.Client, workspace siteapi.EntityID) ([]string, error) {
		report, err := c.SiteAnalyticsTelegramReport(ctx, siteapi.SiteAnalyticsTelegramReportParams{WorkspaceID: workspace})
		if err != nil {
			return nil, err
		}
		return lo.Map(report.Timeseries, func(p siteapi.SiteAnalyticsTelegramPoint, _ int) string { return p.From }), nil
	}},
}

func TestSiteAnalyticsChannelReportOfAnotherWorkspaceIsNotRead(t *testing.T) {
	for _, tc := range channelReports {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)

			_, err := tc.dates(t.Context(), john, eid(fixtures.GlobexID))

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
		})
	}
}

// analyticsReaders are a person of every role in Acme: each reads the reports.
var analyticsReaders = map[string]string{
	"an Owner": fixtures.OwnerJohnEmail, "an Admin": fixtures.AdminAliceEmail, "a Member": fixtures.MemberMaryEmail,
}

// Every Member reads the report: the window defaults to the last 7 days.
func TestSiteAnalyticsChannelReportIsOpenToEveryRole(t *testing.T) {
	for _, tc := range channelReports {
		for role, email := range analyticsReaders {
			t.Run(tc.name+" as "+role, func(t *testing.T) {
				env := testhelper.SetupAtFixturesNow(t)
				reader := env.SiteActor(t, email)

				dates, err := tc.dates(t.Context(), reader, eid(fixtures.AcmeID))

				require.NoError(t, err)
				assert.Equal(t, testhelper.TrailingDays(env.FixturesNow().UTC(), 7), dates)
			})
		}
	}
}

// Every Event is kept (ADR 0215), so a text or a Telegram message received 500 days ago counts
// for a period that covers it: on a clock 497 days back, the 7-day window holds Acme's old inbound
// one and none of today's.
func TestSiteAnalyticsCountsAMessageReceived500DaysAgo(t *testing.T) {
	for _, tc := range []struct {
		name     string
		received func(ctx context.Context, c *siteapi.Client, workspace siteapi.EntityID) (int32, error)
	}{
		{"sms", func(ctx context.Context, c *siteapi.Client, workspace siteapi.EntityID) (int32, error) {
			report, err := c.SiteAnalyticsSMSReport(ctx, siteapi.SiteAnalyticsSMSReportParams{
				WorkspaceID: workspace, Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
			})
			return report.Current.Received, err
		}},
		{"telegram", func(ctx context.Context, c *siteapi.Client, workspace siteapi.EntityID) (int32, error) {
			report, err := c.SiteAnalyticsTelegramReport(ctx, siteapi.SiteAnalyticsTelegramReportParams{
				WorkspaceID: workspace, Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
			})
			return report.Current.Received, err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesDaysAgo(t, 497)
			mary := env.SiteActor(t, fixtures.MemberMaryEmail)

			received, err := tc.received(t.Context(), mary, eid(fixtures.AcmeID))

			require.NoError(t, err)
			assert.Equal(t, int32(1), received)
		})
	}
}
