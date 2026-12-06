package site

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
)

// SiteAnalyticsSmsReport maps the SMS report onto the DTO.
func (h *Handlers) SiteAnalyticsSmsReport(ctx context.Context, params siteapi.SiteAnalyticsSmsReportParams) (*siteapi.SiteAnalyticsSmsReport, error) {
	return analyticsReport(ctx, params.Range, func(s *ent.Scoped, w analyticsreport.Window) (*siteapi.SiteAnalyticsSmsReport, error) {
		report, err := h.analytics.SMS(ctx, s, w)
		if err != nil {
			return nil, err
		}
		return mapper.AnalyticsSMSToResource(report), nil
	})
}
