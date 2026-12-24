package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteAnalyticsSMSReport maps the SMS report onto the DTO.
func (h *Handlers) SiteAnalyticsSMSReport(ctx context.Context, params siteapi.SiteAnalyticsSMSReportParams) (*siteapi.SiteAnalyticsSMSReport, error) {
	report, err := h.Analytics.SMS(ctx, workspaceScope(ctx), resources.ReportPeriodIn(params.Range, params.From, params.To))
	if err != nil {
		return nil, err
	}
	return mapper.AnalyticsSMSToResource(report), nil
}
