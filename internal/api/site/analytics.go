package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteAnalyticsOverview maps the Analytics report use case's Overview onto the DTO.
func (h *Handlers) SiteAnalyticsOverview(ctx context.Context, params siteapi.SiteAnalyticsOverviewParams) (*siteapi.SiteAnalyticsOverview, error) {
	ov, err := h.Analytics.Overview(ctx, workspaceScope(ctx), resources.ReportPeriodIn(params.Range, params.From, params.To))
	if err != nil {
		return nil, err
	}
	return mapper.AnalyticsOverviewToResource(ov), nil
}

// SiteAnalyticsEvents maps the Analytics report use case's Events report onto the DTO.
func (h *Handlers) SiteAnalyticsEvents(ctx context.Context, params siteapi.SiteAnalyticsEventsParams) (*siteapi.SiteAnalyticsEvents, error) {
	rows, err := h.Analytics.Events(ctx, workspaceScope(ctx), resources.ReportPeriodIn(params.Range, params.From, params.To))
	if err != nil {
		return nil, err
	}
	return mapper.AnalyticsEventsPage(pagination.Whole(rows)), nil
}

// SiteAnalyticsSubscribedPeople maps the Subscribed people report onto the DTO.
func (h *Handlers) SiteAnalyticsSubscribedPeople(ctx context.Context, params siteapi.SiteAnalyticsSubscribedPeopleParams) (*siteapi.SiteAnalyticsSubscribedPeople, error) {
	report, err := h.Analytics.SubscribedPeople(ctx, workspaceScope(ctx), resources.ReportPeriodIn(params.Range, params.From, params.To))
	if err != nil {
		return nil, err
	}
	return mapper.AnalyticsSubscribedPeopleToResource(report), nil
}

// SiteAnalyticsClicksByLink maps the Analytics report use case's Clicks by link report onto the DTO.
func (h *Handlers) SiteAnalyticsClicksByLink(ctx context.Context, params siteapi.SiteAnalyticsClicksByLinkParams) (*siteapi.SiteAnalyticsClicksByLink, error) {
	links, err := h.Analytics.ClicksByLink(ctx, workspaceScope(ctx), resources.ReportPeriodIn(params.Range, params.From, params.To))
	if err != nil {
		return nil, err
	}
	return mapper.AnalyticsClicksByLinkPage(pagination.Whole(links)), nil
}

// SiteAnalyticsNewPeople maps the New people report onto the DTO.
func (h *Handlers) SiteAnalyticsNewPeople(ctx context.Context, params siteapi.SiteAnalyticsNewPeopleParams) (*siteapi.SiteNewPeopleReport, error) {
	report, err := h.Analytics.NewPeople(ctx, workspaceScope(ctx), resources.ReportPeriodIn(params.Range, params.From, params.To))
	if err != nil {
		return nil, err
	}
	return mapper.AnalyticsNewPeopleToResource(report), nil
}

// SiteAnalyticsRevenue maps the Workspace's revenue onto the DTO (ADR 0064). The
// operation's default range is 30 days, declared in the contract.
func (h *Handlers) SiteAnalyticsRevenue(ctx context.Context, params siteapi.SiteAnalyticsRevenueParams) (*siteapi.SiteAnalyticsRevenue, error) {
	s := workspaceScope(ctx)
	report, err := h.Analytics.Revenue(ctx, s, resources.ReportPeriodIn(params.Range, params.From, params.To))
	if err != nil {
		return nil, err
	}
	return new(mapper.RevenueToResource(report)), nil
}

func (h *Handlers) SiteAnalyticsRecentActivity(ctx context.Context, params siteapi.SiteAnalyticsRecentActivityParams) (*siteapi.SiteRecentActivity, error) {
	report, err := h.Analytics.RecentActivity(ctx, workspaceScope(ctx), params.Day.Or(""))
	if err != nil {
		return nil, err
	}
	return new(mapper.RecentActivityToResource(report)), nil
}

// SiteAnalyticsResult maps the Summary's answer for one Workspace Result onto the DTO (ADR 0404).
func (h *Handlers) SiteAnalyticsResult(ctx context.Context, params siteapi.SiteAnalyticsResultParams) (*siteapi.SiteAnalyticsResult, error) {
	summary, err := h.Analytics.Result(ctx, workspaceScope(ctx), resources.EntityKey(params.ResultID),
		resources.ReportPeriodIn(params.Range, params.From, params.To))
	if err != nil {
		return nil, err
	}
	return mapper.AnalyticsResultToResource(summary), nil
}

// SiteAnalyticsAdLinks reads the link suffix of each ad platform and the arrivals of tagged visits.
func (h *Handlers) SiteAnalyticsAdLinks(ctx context.Context, _ siteapi.SiteAnalyticsAdLinksParams) (*siteapi.SiteAdLinks, error) {
	report, err := h.Analytics.AdLinks(ctx, workspaceScope(ctx))
	if err != nil {
		return nil, err
	}
	return new(mapper.AdLinksToResource(report)), nil
}

// SiteAnalyticsCampaigns maps the report of campaigns onto the DTO (ADR 0427).
func (h *Handlers) SiteAnalyticsCampaigns(ctx context.Context, params siteapi.SiteAnalyticsCampaignsParams) (*siteapi.SiteCampaignReport, error) {
	report, err := h.Analytics.Campaigns(ctx, workspaceScope(ctx), resources.ReportPeriodIn(params.Range, params.From, params.To),
		pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.CampaignReportToResource(report), nil
}
