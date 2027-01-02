package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

// SiteAnalyticsWhatsAppReport maps the WhatsApp report onto the DTO.
func (h *Handlers) SiteAnalyticsWhatsAppReport(ctx context.Context, params siteapi.SiteAnalyticsWhatsAppReportParams) (*siteapi.SiteAnalyticsWhatsAppReport, error) {
	report, err := h.Analytics.WhatsApp(ctx, workspaceScope(ctx), resources.ReportPeriodIn(params.Range, params.From, params.To))
	if err != nil {
		return nil, err
	}
	return mapper.AnalyticsWhatsAppToResource(report), nil
}
