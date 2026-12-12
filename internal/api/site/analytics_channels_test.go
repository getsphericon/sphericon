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
	dates func(ctx context.Context, c *siteapi.Client, workspace siteapi.EntityId) ([]string, error)
}{
	{"email", func(ctx context.Context, c *siteapi.Client, workspace siteapi.EntityId) ([]string, error) {
		report, err := c.SiteAnalyticsEmailReport(ctx, siteapi.SiteAnalyticsEmailReportParams{WorkspaceId: workspace})
		if err != nil {
			return nil, err
		}
		return lo.Map(report.Timeseries, func(p siteapi.SiteAnalyticsEmailPoint, _ int) string { return p.Date }), nil
	}},
	{"sms", func(ctx context.Context, c *siteapi.Client, workspace siteapi.EntityId) ([]string, error) {
		report, err := c.SiteAnalyticsSmsReport(ctx, siteapi.SiteAnalyticsSmsReportParams{WorkspaceId: workspace})
		if err != nil {
			return nil, err
		}
		return lo.Map(report.Timeseries, func(p siteapi.SiteAnalyticsSmsPoint, _ int) string { return p.Date }), nil
	}},
	{"telegram", func(ctx context.Context, c *siteapi.Client, workspace siteapi.EntityId) ([]string, error) {
		report, err := c.SiteAnalyticsTelegramReport(ctx, siteapi.SiteAnalyticsTelegramReportParams{WorkspaceId: workspace})
		if err != nil {
			return nil, err
		}
		return lo.Map(report.Timeseries, func(p siteapi.SiteAnalyticsTelegramPoint, _ int) string { return p.Date }), nil
	}},
}

func TestSiteAnalyticsChannelReportRequiresAuth(t *testing.T) {
	for _, tc := range channelReports {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.SiteAnonymous(t)

			_, err := tc.dates(t.Context(), c, acme())

			require.Error(t, err)
		})
	}
}

func TestSiteAnalyticsChannelReportRequiresOwnedWorkspace(t *testing.T) {
	for _, tc := range channelReports {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.SiteActor(t, fixtures.OwnerJohnEmail)

			_, err := tc.dates(t.Context(), c, testhelper.EID[siteapi.EntityId](999999))

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
		})
	}
}

// Every Member reads the report: the window defaults to the last 7 days.
func TestSiteAnalyticsChannelReportIsOpenToEveryRole(t *testing.T) {
	for _, tc := range channelReports {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)
			days := testhelper.TrailingDays(env.FixturesNow().UTC(), 7)
			for _, email := range []string{fixtures.OwnerJohnEmail, fixtures.AdminAliceEmail, fixtures.MemberMaryEmail} {
				c := env.SiteActor(t, email)

				dates, err := tc.dates(t.Context(), c, acme())

				require.NoError(t, err, email)
				assert.Equal(t, days, dates, email)
			}
		})
	}
}

// Every Event is kept (ADR 0215), so a text or a Telegram message received 500 days ago counts
// for a period that covers it: on a clock 497 days back, the 7-day window holds Acme's old inbound
// one and none of today's.
func TestSiteAnalyticsCountsAMessageReceived500DaysAgo(t *testing.T) {
	for _, tc := range []struct {
		name     string
		received func(ctx context.Context, c *siteapi.Client, workspace siteapi.EntityId) (int32, error)
	}{
		{"sms", func(ctx context.Context, c *siteapi.Client, workspace siteapi.EntityId) (int32, error) {
			report, err := c.SiteAnalyticsSmsReport(ctx, siteapi.SiteAnalyticsSmsReportParams{
				WorkspaceId: workspace, Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
			})
			return report.Current.Received, err
		}},
		{"telegram", func(ctx context.Context, c *siteapi.Client, workspace siteapi.EntityId) (int32, error) {
			report, err := c.SiteAnalyticsTelegramReport(ctx, siteapi.SiteAnalyticsTelegramReportParams{
				WorkspaceId: workspace, Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
			})
			return report.Current.Received, err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesDaysAgo(t, 497)
			c := env.SiteActor(t, fixtures.MemberMaryEmail)

			received, err := tc.received(t.Context(), c, acme())

			require.NoError(t, err)
			assert.Equal(t, int32(1), received)
		})
	}
}
