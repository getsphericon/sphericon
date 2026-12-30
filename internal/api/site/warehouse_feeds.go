package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// SiteWarehouseFeedsGet reads the state of a Connection's Warehouse feed (ADR 0417), for any Member.
func (h *Handlers) SiteWarehouseFeedsGet(ctx context.Context, params siteapi.SiteWarehouseFeedsGetParams) (*siteapi.SiteWarehouseFeed, error) {
	return warehouseFeedAnswer(h.WarehouseFeeds.Get(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID)))
}

// SiteWarehouseFeedsTurnOn checks the database and starts the feed with the whole history.
func (h *Handlers) SiteWarehouseFeedsTurnOn(ctx context.Context, req *siteapi.SiteTurnOnWarehouseFeedInput, params siteapi.SiteWarehouseFeedsTurnOnParams) (*siteapi.SiteWarehouseFeed, error) {
	in := inputs.WarehouseFeedTurnOn(req)
	in.ConnectionID = resources.EntityKey(params.ConnectionID)
	return warehouseFeedAnswer(h.WarehouseFeeds.TurnOn(ctx, workspaceScope(ctx), in))
}

// SiteWarehouseFeedsUpdate changes how often the feed is loaded.
func (h *Handlers) SiteWarehouseFeedsUpdate(ctx context.Context, req *siteapi.SiteUpdateWarehouseFeedInput, params siteapi.SiteWarehouseFeedsUpdateParams) (*siteapi.SiteWarehouseFeed, error) {
	return warehouseFeedAnswer(h.WarehouseFeeds.SetInterval(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID), inputs.WarehouseFeedInterval(req.Interval)))
}

// SiteWarehouseFeedsLoad loads what changed now, beside the interval.
func (h *Handlers) SiteWarehouseFeedsLoad(ctx context.Context, params siteapi.SiteWarehouseFeedsLoadParams) (*siteapi.SiteWarehouseFeed, error) {
	return warehouseFeedAnswer(h.WarehouseFeeds.LoadNow(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID)))
}

// SiteWarehouseFeedsPause holds the loads until the feed is resumed.
func (h *Handlers) SiteWarehouseFeedsPause(ctx context.Context, params siteapi.SiteWarehouseFeedsPauseParams) (*siteapi.SiteWarehouseFeed, error) {
	return warehouseFeedAnswer(h.WarehouseFeeds.Pause(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID)))
}

// SiteWarehouseFeedsResume goes on from where the feed was paused.
func (h *Handlers) SiteWarehouseFeedsResume(ctx context.Context, params siteapi.SiteWarehouseFeedsResumeParams) (*siteapi.SiteWarehouseFeed, error) {
	return warehouseFeedAnswer(h.WarehouseFeeds.Resume(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID)))
}

// SiteWarehouseFeedsTurnOff ends the feed and leaves the customer the tables.
func (h *Handlers) SiteWarehouseFeedsTurnOff(ctx context.Context, params siteapi.SiteWarehouseFeedsTurnOffParams) (*siteapi.SiteWarehouseFeed, error) {
	return warehouseFeedAnswer(h.WarehouseFeeds.TurnOff(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID)))
}

// SiteWarehouseFeedsStartOver has every table of the feed loaded anew.
func (h *Handlers) SiteWarehouseFeedsStartOver(ctx context.Context, params siteapi.SiteWarehouseFeedsStartOverParams) (*siteapi.SiteWarehouseFeed, error) {
	return warehouseFeedAnswer(h.WarehouseFeeds.StartOver(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID)))
}

// SiteWarehouseFeedsListSyncRuns lists the loads of a table of the feed, for any Member.
func (h *Handlers) SiteWarehouseFeedsListSyncRuns(ctx context.Context, params siteapi.SiteWarehouseFeedsListSyncRunsParams) (*siteapi.SiteWarehouseFeedsListSyncRunsOK, error) {
	table := connections.FeedTable{ConnectionID: resources.EntityKey(params.ConnectionID), Table: inputs.WarehouseFeedTable(params.Table)}
	runs, err := h.WarehouseFeeds.ListRuns(ctx, workspaceScope(ctx), table, pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.WarehouseFeedSyncRunsListPage(runs), nil
}

func warehouseFeedAnswer(feed warehousefeeds.Feed, err error) (*siteapi.SiteWarehouseFeed, error) {
	if err != nil {
		return nil, err
	}
	return resources.WarehouseFeed(mapper, feed), nil
}
