package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteAnalyticsSMSReport maps the SMS report onto the DTO.
func (h *Handlers) SiteAnalyticsSMSReport(ctx context.Context, params siteapi.SiteAnalyticsSMSReportParams) (*siteapi.SiteAnalyticsSMSReport, error) {
	report, err := h.Analytics.SMS(ctx, workspaceScope(ctx), inputs.AnalyticsWindow(params.Range.Value))
	if err != nil {
		return nil, err
	}
	return mapper.AnalyticsSMSToResource(report), nil
}
