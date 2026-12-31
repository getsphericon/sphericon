package site_test

import (
	"context"
	"net/http"
	"testing"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Each operation declares its session in the contract, so a caller without one is refused.
func TestSiteOperationsRefuseAnAnonymousCaller(t *testing.T) {
	env := testhelper.Setup(t)
	for name, call := range map[string]func(context.Context, *siteapi.Client) error{
		"SiteAnalyticsEmailReport": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsEmailReport(ctx, siteapi.SiteAnalyticsEmailReportParams{WorkspaceID: acme()})
			return err
		},
		"SiteAnalyticsSMSReport": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsSMSReport(ctx, siteapi.SiteAnalyticsSMSReportParams{WorkspaceID: acme()})
			return err
		},
		"SiteAnalyticsTelegramReport": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsTelegramReport(ctx, siteapi.SiteAnalyticsTelegramReportParams{WorkspaceID: acme()})
			return err
		},
		"SiteAnalyticsWhatsAppReport": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsWhatsAppReport(ctx, siteapi.SiteAnalyticsWhatsAppReportParams{WorkspaceID: acme()})
			return err
		},
		"SiteAnalyticsEvents": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsEvents(ctx, siteapi.SiteAnalyticsEventsParams{WorkspaceID: acme()})
			return err
		},
		"SiteAnalyticsOverview": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsOverview(ctx, siteapi.SiteAnalyticsOverviewParams{WorkspaceID: acme()})
			return err
		},
		"SiteAnalyticsClicksByLink": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsClicksByLink(ctx, siteapi.SiteAnalyticsClicksByLinkParams{WorkspaceID: acme()})
			return err
		},
		"SiteAnalyticsCampaigns": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsCampaigns(ctx, siteapi.SiteAnalyticsCampaignsParams{WorkspaceID: acme()})
			return err
		},
		"SiteAnalyticsDeliverability": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsDeliverability(ctx, siteapi.SiteAnalyticsDeliverabilityParams{WorkspaceID: acme()})
			return err
		},
		"SiteAnalyticsOpensByHour": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsOpensByHour(ctx, siteapi.SiteAnalyticsOpensByHourParams{WorkspaceID: acme()})
			return err
		},
		"SiteAnalyticsNewPeople": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsNewPeople(ctx, siteapi.SiteAnalyticsNewPeopleParams{WorkspaceID: acme()})
			return err
		},
		"SiteAnalyticsSubscribedPeople": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsSubscribedPeople(ctx, siteapi.SiteAnalyticsSubscribedPeopleParams{WorkspaceID: acme()})
			return err
		},
		"SiteSetupChecklistGet": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteSetupChecklistGet(ctx, siteapi.SiteSetupChecklistGetParams{WorkspaceID: acme()})
			return err
		},
		"SiteMessagesList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteMessagesList(ctx, siteapi.SiteMessagesListParams{WorkspaceID: acme()})
			return err
		},
		"SiteTagsList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteTagsList(ctx, siteapi.SiteTagsListParams{WorkspaceID: acme()})
			return err
		},
		"SiteBroadcastsList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteBroadcastsList(ctx, siteapi.SiteBroadcastsListParams{WorkspaceID: acme()})
			return err
		},
		"SiteIntegrationsList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceID: acme()})
			return err
		},
		"SiteSuppressionsList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteSuppressionsList(ctx, siteapi.SiteSuppressionsListParams{WorkspaceID: acme()})
			return err
		},
		"SiteMembershipsList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteMembershipsList(ctx, siteapi.SiteMembershipsListParams{WorkspaceID: acme()})
			return err
		},
		"SiteAutomationsList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAutomationsList(ctx, siteapi.SiteAutomationsListParams{WorkspaceID: acme()})
			return err
		},
		"SiteTemplatesList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteTemplatesList(ctx, siteapi.SiteTemplatesListParams{WorkspaceID: acme()})
			return err
		},
		"SiteWebhooksList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteWebhooksList(ctx, siteapi.SiteWebhooksListParams{WorkspaceID: acme()})
			return err
		},
		"SiteCustomFieldsList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteCustomFieldsList(ctx, siteapi.SiteCustomFieldsListParams{WorkspaceID: acme()})
			return err
		},
		"SiteContactsList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteContactsList(ctx, siteapi.SiteContactsListParams{WorkspaceID: acme()})
			return err
		},
		"SiteSegmentsList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteSegmentsList(ctx, siteapi.SiteSegmentsListParams{WorkspaceID: acme()})
			return err
		},
		"SiteSetupChecklistDismiss": func(ctx context.Context, c *siteapi.Client) error {
			return c.SiteSetupChecklistDismiss(ctx, siteapi.SiteSetupChecklistDismissParams{WorkspaceID: acme()})
		},
		"SiteUserEmailChangesCreate": func(ctx context.Context, c *siteapi.Client) error {
			return c.SiteUserEmailChangesCreate(ctx, &siteapi.SiteEmailChangeInput{NewEmail: "x@example.com", CurrentPassword: "x"})
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := call(t.Context(), env.SiteAnonymous(t))

			testhelper.SiteRefusal(t, err, http.StatusUnauthorized)
		})
	}
}
