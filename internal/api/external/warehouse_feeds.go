package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// WarehouseFeedsGet reads the state of a Connection's Warehouse feed (ADR 0417).
func (h *Handlers) WarehouseFeedsGet(ctx context.Context, params externalapi.WarehouseFeedsGetParams) (*externalapi.WarehouseFeed, error) {
	return warehouseFeedAnswer(h.WarehouseFeeds.Get(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID)))
}

// WarehouseFeedsTurnOn checks the database and starts the feed with the whole history.
func (h *Handlers) WarehouseFeedsTurnOn(ctx context.Context, req *externalapi.TurnOnWarehouseFeedInput, params externalapi.WarehouseFeedsTurnOnParams) (*externalapi.WarehouseFeed, error) {
	in := inputs.WarehouseFeedTurnOn(req)
	in.ConnectionID = resources.EntityKey(params.ConnectionID)
	return warehouseFeedAnswer(h.WarehouseFeeds.TurnOn(ctx, auth.TokenScoped(ctx), in))
}

// WarehouseFeedsUpdate changes how often the feed is loaded.
func (h *Handlers) WarehouseFeedsUpdate(ctx context.Context, req *externalapi.UpdateWarehouseFeedInput, params externalapi.WarehouseFeedsUpdateParams) (*externalapi.WarehouseFeed, error) {
	return warehouseFeedAnswer(h.WarehouseFeeds.SetInterval(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID), inputs.WarehouseFeedInterval(req.Interval)))
}

// WarehouseFeedsLoad loads what changed now, beside the interval.
func (h *Handlers) WarehouseFeedsLoad(ctx context.Context, params externalapi.WarehouseFeedsLoadParams) (*externalapi.WarehouseFeed, error) {
	return warehouseFeedAnswer(h.WarehouseFeeds.LoadNow(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID)))
}

// WarehouseFeedsPause holds the loads until the feed is resumed.
func (h *Handlers) WarehouseFeedsPause(ctx context.Context, params externalapi.WarehouseFeedsPauseParams) (*externalapi.WarehouseFeed, error) {
	return warehouseFeedAnswer(h.WarehouseFeeds.Pause(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID)))
}

// WarehouseFeedsResume goes on from where the feed was paused.
func (h *Handlers) WarehouseFeedsResume(ctx context.Context, params externalapi.WarehouseFeedsResumeParams) (*externalapi.WarehouseFeed, error) {
	return warehouseFeedAnswer(h.WarehouseFeeds.Resume(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID)))
}

// WarehouseFeedsStartOver has every table of the feed loaded anew.
func (h *Handlers) WarehouseFeedsStartOver(ctx context.Context, params externalapi.WarehouseFeedsStartOverParams) (*externalapi.WarehouseFeed, error) {
	return warehouseFeedAnswer(h.WarehouseFeeds.StartOver(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID)))
}

// WarehouseFeedsTurnOff ends the feed and leaves the customer the tables.
func (h *Handlers) WarehouseFeedsTurnOff(ctx context.Context, params externalapi.WarehouseFeedsTurnOffParams) (*externalapi.WarehouseFeed, error) {
	return warehouseFeedAnswer(h.WarehouseFeeds.TurnOff(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID)))
}

// WarehouseFeedsListSyncRuns lists the loads of a table of the feed.
func (h *Handlers) WarehouseFeedsListSyncRuns(ctx context.Context, params externalapi.WarehouseFeedsListSyncRunsParams) (*externalapi.SyncRunPage, error) {
	table := connections.FeedTable{ConnectionID: resources.EntityKey(params.ConnectionID), Table: inputs.WarehouseFeedTable(params.Table)}
	runs, err := h.WarehouseFeeds.ListRuns(ctx, auth.TokenScoped(ctx), table, pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.SyncRunPage(runs), nil
}

func warehouseFeedAnswer(feed warehousefeeds.Feed, err error) (*externalapi.WarehouseFeed, error) {
	if err != nil {
		return nil, err
	}
	return resources.WarehouseFeed(mapper, feed), nil
}
