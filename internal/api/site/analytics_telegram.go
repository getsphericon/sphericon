package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteAnalyticsTelegramReport maps the Telegram report onto the DTO.
func (h *Handlers) SiteAnalyticsTelegramReport(ctx context.Context, params siteapi.SiteAnalyticsTelegramReportParams) (*siteapi.SiteAnalyticsTelegramReport, error) {
	report, err := h.Analytics.Telegram(ctx, workspaceScope(ctx), inputs.AnalyticsWindow(params.Range.Value))
	if err != nil {
		return nil, err
	}
	return mapper.AnalyticsTelegramToResource(report), nil
}
