package site

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
)

// analyticsReport is the shell every report handler shares: it reads the selected window and hands
// it, with the scope of the Workspace of the path, to build, which maps the module's report onto
// the operation's response.
func analyticsReport[Res any](ctx context.Context, rng siteapi.OptSiteAnalyticsRange, build func(*ent.Scoped, analyticsreport.Window) (Res, error)) (Res, error) {
	// 7d is the window of a request that names none.
	return build(workspaceScope(ctx), inputs.AnalyticsWindow(rng.Or(siteapi.SiteAnalyticsRange7d)))
}

// SiteAnalyticsOverview maps the Analytics report use case's Overview onto the DTO.
func (h *Handlers) SiteAnalyticsOverview(ctx context.Context, params siteapi.SiteAnalyticsOverviewParams) (*siteapi.SiteAnalyticsOverview, error) {
	return analyticsReport(ctx, params.Range, func(s *ent.Scoped, w analyticsreport.Window) (*siteapi.SiteAnalyticsOverview, error) {
		ov, err := h.analytics.Overview(ctx, s, w)
		if err != nil {
			return nil, err
		}
		return mapper.AnalyticsOverviewToResource(ov), nil
	})
}

// SiteAnalyticsEvents maps the Analytics report use case's Events report onto the DTO.
func (h *Handlers) SiteAnalyticsEvents(ctx context.Context, params siteapi.SiteAnalyticsEventsParams) (*siteapi.SiteAnalyticsEvents, error) {
	return analyticsReport(ctx, params.Range, func(s *ent.Scoped, w analyticsreport.Window) (*siteapi.SiteAnalyticsEvents, error) {
		rows, err := h.analytics.Events(ctx, s, w)
		if err != nil {
			return nil, err
		}
		return &siteapi.SiteAnalyticsEvents{Actions: mapper.AnalyticsEventActionsToResources(rows)}, nil
	})
}

// SiteAnalyticsDeliverability maps the Deliverability report onto the DTO.
func (h *Handlers) SiteAnalyticsDeliverability(ctx context.Context, params siteapi.SiteAnalyticsDeliverabilityParams) (*siteapi.SiteAnalyticsDeliverabilityReport, error) {
	return analyticsReport(ctx, params.Range, func(s *ent.Scoped, w analyticsreport.Window) (*siteapi.SiteAnalyticsDeliverabilityReport, error) {
		report, err := h.analytics.Deliverability(ctx, s, w)
		if err != nil {
			return nil, err
		}
		res := mapper.AnalyticsDeliverabilityReportToResource(*report)
		return &res, nil
	})
}

// SiteAnalyticsSubscribedPeople maps the Subscribed people report onto the DTO.
func (h *Handlers) SiteAnalyticsSubscribedPeople(ctx context.Context, params siteapi.SiteAnalyticsSubscribedPeopleParams) (*siteapi.SiteAnalyticsSubscribedPeople, error) {
	return analyticsReport(ctx, params.Range, func(s *ent.Scoped, w analyticsreport.Window) (*siteapi.SiteAnalyticsSubscribedPeople, error) {
		report, err := h.analytics.SubscribedPeople(ctx, s, w)
		if err != nil {
			return nil, err
		}
		return mapper.AnalyticsSubscribedPeopleToResource(report), nil
	})
}

// SiteAnalyticsClicksByLink maps the Analytics report use case's Clicks by link report onto the DTO, with
// the Event retention the counts cover.
func (h *Handlers) SiteAnalyticsClicksByLink(ctx context.Context, params siteapi.SiteAnalyticsClicksByLinkParams) (*siteapi.SiteAnalyticsClicksByLink, error) {
	return analyticsReport(ctx, params.Range, func(s *ent.Scoped, w analyticsreport.Window) (*siteapi.SiteAnalyticsClicksByLink, error) {
		links, err := h.analytics.ClicksByLink(ctx, s, w)
		if err != nil {
			return nil, err
		}
		return &siteapi.SiteAnalyticsClicksByLink{
			Links:               mapper.AnalyticsLinksToResources(links),
			EventsRetentionDays: narrow.Int32(h.analytics.RetentionDays()),
		}, nil
	})
}

// SiteAnalyticsOpensByHour maps the Analytics report use case's Opens by hour report onto the DTO.
func (h *Handlers) SiteAnalyticsOpensByHour(ctx context.Context, params siteapi.SiteAnalyticsOpensByHourParams) (*siteapi.SiteAnalyticsOpensByHour, error) {
	return analyticsReport(ctx, params.Range, func(s *ent.Scoped, w analyticsreport.Window) (*siteapi.SiteAnalyticsOpensByHour, error) {
		report, err := h.analytics.OpensByHour(ctx, s, w)
		if err != nil {
			return nil, err
		}
		return mapper.AnalyticsOpensByHourToResource(report), nil
	})
}

// SiteAnalyticsNewPeople maps the New people report onto the DTO.
func (h *Handlers) SiteAnalyticsNewPeople(ctx context.Context, params siteapi.SiteAnalyticsNewPeopleParams) (*siteapi.SiteNewPeopleReport, error) {
	return analyticsReport(ctx, params.Range, func(s *ent.Scoped, w analyticsreport.Window) (*siteapi.SiteNewPeopleReport, error) {
		report, err := h.analytics.NewPeople(ctx, s, w)
		if err != nil {
			return nil, err
		}
		return mapper.AnalyticsNewPeopleToResource(report), nil
	})
}

// SiteAnalyticsRevenue maps the Workspace's revenue onto the DTO (ADR 0064). The
// operation's default range is 30 days, declared in the contract.
func (h *Handlers) SiteAnalyticsRevenue(ctx context.Context, params siteapi.SiteAnalyticsRevenueParams) (*siteapi.SiteAnalyticsRevenue, error) {
	s := workspaceScope(ctx)
	report, err := h.analytics.Revenue(ctx, s, inputs.AnalyticsRevenueWindow(params.Range.Or(siteapi.SiteAnalyticsRevenueRange30d)))
	if err != nil {
		return nil, err
	}
	r := mapper.RevenueToResource(report)
	return &r, nil
}

func (h *Handlers) SiteAnalyticsRecentActivity(ctx context.Context, params siteapi.SiteAnalyticsRecentActivityParams) (*siteapi.SiteRecentActivity, error) {
	report, err := h.analytics.RecentActivity(ctx, workspaceScope(ctx), params.Day.Or(""))
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteRecentActivity{Day: report.Day, Items: mapper.RecentActivityItems(report.Items)}, nil
}
