package site

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
)

// SiteAnalyticsEmailReport maps the email report onto the DTO.
func (h *Handlers) SiteAnalyticsEmailReport(ctx context.Context, params siteapi.SiteAnalyticsEmailReportParams) (*siteapi.SiteAnalyticsEmailReport, error) {
	return analyticsReport(ctx, params.Range, func(s *ent.Scoped, w analyticsreport.Window) (*siteapi.SiteAnalyticsEmailReport, error) {
		report, err := h.Analytics.Email(ctx, s, w)
		if err != nil {
			return nil, err
		}
		return mapper.AnalyticsEmailReportToResource(report), nil
	})
}

// SiteAnalyticsOpensByHour maps the Opens by hour page of the email report onto the DTO.
func (h *Handlers) SiteAnalyticsOpensByHour(ctx context.Context, params siteapi.SiteAnalyticsOpensByHourParams) (*siteapi.SiteAnalyticsOpensByHour, error) {
	return analyticsReport(ctx, params.Range, func(s *ent.Scoped, w analyticsreport.Window) (*siteapi.SiteAnalyticsOpensByHour, error) {
		report, err := h.Analytics.OpensByHour(ctx, s, w)
		if err != nil {
			return nil, err
		}
		return mapper.AnalyticsOpensByHourToResource(report), nil
	})
}

// SiteAnalyticsDeliverability maps the Deliverability page of the email report onto the DTO.
func (h *Handlers) SiteAnalyticsDeliverability(ctx context.Context, params siteapi.SiteAnalyticsDeliverabilityParams) (*siteapi.SiteAnalyticsDeliverabilityReport, error) {
	return analyticsReport(ctx, params.Range, func(s *ent.Scoped, w analyticsreport.Window) (*siteapi.SiteAnalyticsDeliverabilityReport, error) {
		report, err := h.Analytics.Deliverability(ctx, s, w)
		if err != nil {
			return nil, err
		}
		res := mapper.AnalyticsDeliverabilityReportToResource(*report)
		return &res, nil
	})
}
