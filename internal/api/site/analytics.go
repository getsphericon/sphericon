package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteAnalyticsOverview maps the Analytics report use case's Overview onto the DTO.
func (h *Handlers) SiteAnalyticsOverview(ctx context.Context, params siteapi.SiteAnalyticsOverviewParams) (*siteapi.SiteAnalyticsOverview, error) {
	ov, err := h.Analytics.Overview(ctx, workspaceScope(ctx), inputs.AnalyticsWindow(params.Range.Value))
	if err != nil {
		return nil, err
	}
	return mapper.AnalyticsOverviewToResource(ov), nil
}

// SiteAnalyticsEvents maps the Analytics report use case's Events report onto the DTO.
func (h *Handlers) SiteAnalyticsEvents(ctx context.Context, params siteapi.SiteAnalyticsEventsParams) (*siteapi.SiteAnalyticsEvents, error) {
	rows, err := h.Analytics.Events(ctx, workspaceScope(ctx), inputs.AnalyticsWindow(params.Range.Value))
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteAnalyticsEvents{Actions: mapper.AnalyticsEventActionsToResources(rows)}, nil
}

// SiteAnalyticsSubscribedPeople maps the Subscribed people report onto the DTO.
func (h *Handlers) SiteAnalyticsSubscribedPeople(ctx context.Context, params siteapi.SiteAnalyticsSubscribedPeopleParams) (*siteapi.SiteAnalyticsSubscribedPeople, error) {
	report, err := h.Analytics.SubscribedPeople(ctx, workspaceScope(ctx), inputs.AnalyticsWindow(params.Range.Value))
	if err != nil {
		return nil, err
	}
	return mapper.AnalyticsSubscribedPeopleToResource(report), nil
}

// SiteAnalyticsClicksByLink maps the Analytics report use case's Clicks by link report onto the DTO.
func (h *Handlers) SiteAnalyticsClicksByLink(ctx context.Context, params siteapi.SiteAnalyticsClicksByLinkParams) (*siteapi.SiteAnalyticsClicksByLink, error) {
	links, err := h.Analytics.ClicksByLink(ctx, workspaceScope(ctx), inputs.AnalyticsWindow(params.Range.Value))
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteAnalyticsClicksByLink{Links: mapper.AnalyticsLinksToResources(links)}, nil
}

// SiteAnalyticsNewPeople maps the New people report onto the DTO.
func (h *Handlers) SiteAnalyticsNewPeople(ctx context.Context, params siteapi.SiteAnalyticsNewPeopleParams) (*siteapi.SiteNewPeopleReport, error) {
	report, err := h.Analytics.NewPeople(ctx, workspaceScope(ctx), inputs.AnalyticsWindow(params.Range.Value))
	if err != nil {
		return nil, err
	}
	return mapper.AnalyticsNewPeopleToResource(report), nil
}

// SiteAnalyticsRevenue maps the Workspace's revenue onto the DTO (ADR 0064). The
// operation's default range is 30 days, declared in the contract.
func (h *Handlers) SiteAnalyticsRevenue(ctx context.Context, params siteapi.SiteAnalyticsRevenueParams) (*siteapi.SiteAnalyticsRevenue, error) {
	s := workspaceScope(ctx)
	report, err := h.Analytics.Revenue(ctx, s, inputs.AnalyticsWindow(params.Range.Value))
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
	return &siteapi.SiteRecentActivity{Day: report.Day, Items: mapper.RecentActivityItems(report.Items)}, nil
}
