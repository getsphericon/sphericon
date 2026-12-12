package site

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
)

// SiteAnalyticsTelegramReport maps the Telegram report onto the DTO.
func (h *Handlers) SiteAnalyticsTelegramReport(ctx context.Context, params siteapi.SiteAnalyticsTelegramReportParams) (*siteapi.SiteAnalyticsTelegramReport, error) {
	return analyticsReport(ctx, params.Range, func(s *ent.Scoped, w analyticsreport.Window) (*siteapi.SiteAnalyticsTelegramReport, error) {
		report, err := h.Analytics.Telegram(ctx, s, w)
		if err != nil {
			return nil, err
		}
		return mapper.AnalyticsTelegramToResource(report), nil
	})
}
