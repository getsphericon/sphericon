package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteAnalyticsSmsReport maps the SMS report onto the DTO.
func (h *Handlers) SiteAnalyticsSmsReport(ctx context.Context, params siteapi.SiteAnalyticsSmsReportParams) (*siteapi.SiteAnalyticsSmsReport, error) {
	report, err := h.Analytics.SMS(ctx, workspaceScope(ctx), inputs.AnalyticsWindow(params.Range.Value))
	if err != nil {
		return nil, err
	}
	return mapper.AnalyticsSMSToResource(report), nil
}
