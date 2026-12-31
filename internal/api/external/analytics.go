package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// AnalyticsOverviewGet reads the results of the Workspace the token acts in, over the period the
// request names and the one before it (ADR 0370).
func (h *Handlers) AnalyticsOverviewGet(ctx context.Context, params externalapi.AnalyticsOverviewGetParams) (*externalapi.AnalyticsOverviewResource, error) {
	results, err := h.Analytics.Results(ctx, auth.TokenScoped(ctx), inputs.AnalyticsResultsInput(params))
	if err != nil {
		return nil, err
	}
	return new(mapper.AnalyticsOverviewToResource(results)), nil
}

// AdLinksGet reads the link suffix of each ad platform and the arrivals of tagged visits (ADR 0425).
func (h *Handlers) AdLinksGet(ctx context.Context) (*externalapi.AdLinksResource, error) {
	report, err := h.Analytics.AdLinks(ctx, auth.TokenScoped(ctx))
	if err != nil {
		return nil, err
	}
	return new(mapper.AdLinksToResource(report)), nil
}

// AnalyticsCampaignsList reads what each campaign cost and brought (ADR 0427).
func (h *Handlers) AnalyticsCampaignsList(ctx context.Context, params externalapi.AnalyticsCampaignsListParams) (*externalapi.CampaignReport, error) {
	report, err := h.Analytics.Campaigns(ctx, auth.TokenScoped(ctx), resources.ReportPeriodIn(params.From, params.To),
		pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.CampaignReportToResource(report), nil
}
