package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

// SiteAnalyticsTelegramReport maps the Telegram report onto the DTO.
func (h *Handlers) SiteAnalyticsTelegramReport(ctx context.Context, params siteapi.SiteAnalyticsTelegramReportParams) (*siteapi.SiteAnalyticsTelegramReport, error) {
	report, err := h.Analytics.Telegram(ctx, workspaceScope(ctx), resources.ReportPeriodIn(params.Range, params.From, params.To))
	if err != nil {
		return nil, err
	}
	return mapper.AnalyticsTelegramToResource(report), nil
}
