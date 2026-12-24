package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteAnalyticsEmailReport maps the email report onto the DTO.
func (h *Handlers) SiteAnalyticsEmailReport(ctx context.Context, params siteapi.SiteAnalyticsEmailReportParams) (*siteapi.SiteAnalyticsEmailReport, error) {
	report, err := h.Analytics.Email(ctx, workspaceScope(ctx), resources.ReportPeriodIn(params.Range, params.From, params.To))
	if err != nil {
		return nil, err
	}
	return mapper.AnalyticsEmailReportToResource(report), nil
}

// SiteAnalyticsOpensByHour maps the Opens by hour page of the email report onto the DTO.
func (h *Handlers) SiteAnalyticsOpensByHour(ctx context.Context, params siteapi.SiteAnalyticsOpensByHourParams) (*siteapi.SiteAnalyticsOpensByHour, error) {
	report, err := h.Analytics.OpensByHour(ctx, workspaceScope(ctx), resources.ReportPeriodIn(params.Range, params.From, params.To))
	if err != nil {
		return nil, err
	}
	return mapper.AnalyticsOpensByHourToResource(report), nil
}

// SiteAnalyticsDeliverability maps the Deliverability page of the email report onto the DTO.
func (h *Handlers) SiteAnalyticsDeliverability(ctx context.Context, params siteapi.SiteAnalyticsDeliverabilityParams) (*siteapi.SiteAnalyticsDeliverabilityReport, error) {
	report, err := h.Analytics.Deliverability(ctx, workspaceScope(ctx), resources.ReportPeriodIn(params.Range, params.From, params.To))
	if err != nil {
		return nil, err
	}
	return new(mapper.AnalyticsDeliverabilityReportToResource(*report)), nil
}
