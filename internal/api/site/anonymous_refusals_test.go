package site_test

import (
	"context"
	"net/http"
	"testing"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Each operation declares its session in the contract, so a caller without one is refused.
func TestSiteOperationsRefuseAnAnonymousCaller(t *testing.T) {
	env := testhelper.Setup(t)
	for name, call := range map[string]func(context.Context, *siteapi.Client) error{
		"SiteAnalyticsEmailReport": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsEmailReport(ctx, siteapi.SiteAnalyticsEmailReportParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteAnalyticsSMSReport": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsSMSReport(ctx, siteapi.SiteAnalyticsSMSReportParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteAnalyticsTelegramReport": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsTelegramReport(ctx, siteapi.SiteAnalyticsTelegramReportParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteAnalyticsWhatsAppReport": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsWhatsAppReport(ctx, siteapi.SiteAnalyticsWhatsAppReportParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteAnalyticsEvents": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsEvents(ctx, siteapi.SiteAnalyticsEventsParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteAnalyticsOverview": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsOverview(ctx, siteapi.SiteAnalyticsOverviewParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteAnalyticsClicksByLink": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsClicksByLink(ctx, siteapi.SiteAnalyticsClicksByLinkParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteAnalyticsCampaigns": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsCampaigns(ctx, siteapi.SiteAnalyticsCampaignsParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteAnalyticsDeliverability": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsDeliverability(ctx, siteapi.SiteAnalyticsDeliverabilityParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteAnalyticsOpensByHour": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsOpensByHour(ctx, siteapi.SiteAnalyticsOpensByHourParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteAnalyticsNewPeople": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsNewPeople(ctx, siteapi.SiteAnalyticsNewPeopleParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteAnalyticsSubscribedPeople": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAnalyticsSubscribedPeople(ctx, siteapi.SiteAnalyticsSubscribedPeopleParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteSetupChecklistGet": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteSetupChecklistGet(ctx, siteapi.SiteSetupChecklistGetParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteMessagesList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteMessagesList(ctx, siteapi.SiteMessagesListParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteTagsList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteTagsList(ctx, siteapi.SiteTagsListParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteBroadcastsList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteBroadcastsList(ctx, siteapi.SiteBroadcastsListParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteIntegrationsList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteSuppressionsList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteSuppressionsList(ctx, siteapi.SiteSuppressionsListParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteMembershipsList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteMembershipsList(ctx, siteapi.SiteMembershipsListParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteAutomationsList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteAutomationsList(ctx, siteapi.SiteAutomationsListParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteTemplatesList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteTemplatesList(ctx, siteapi.SiteTemplatesListParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteWebhooksList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteWebhooksList(ctx, siteapi.SiteWebhooksListParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteCustomFieldsList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteCustomFieldsList(ctx, siteapi.SiteCustomFieldsListParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteContactsList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteContactsList(ctx, siteapi.SiteContactsListParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteSegmentsList": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteSegmentsList(ctx, siteapi.SiteSegmentsListParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		},
		"SiteSetupChecklistDismiss": func(ctx context.Context, c *siteapi.Client) error {
			return c.SiteSetupChecklistDismiss(ctx, siteapi.SiteSetupChecklistDismissParams{WorkspaceID: eid(fixtures.AcmeID)})
		},
		"SiteUserEmailChangesCreate": func(ctx context.Context, c *siteapi.Client) error {
			return c.SiteUserEmailChangesCreate(ctx, &siteapi.SiteEmailChangeInput{NewEmail: "x@example.com", CurrentPassword: "x"})
		},
	} {
		t.Run(name, func(t *testing.T) {
			anonymous := env.SiteAnonymous(t)

			err := call(t.Context(), anonymous)

			testhelper.SiteRefusal(t, err, http.StatusUnauthorized)
		})
	}
}
