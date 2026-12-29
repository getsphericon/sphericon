package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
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

func warehouseFeedAnswer(feed warehousefeeds.Feed, err error) (*siteapi.SiteWarehouseFeed, error) {
	if err != nil {
		return nil, err
	}
	return resources.WarehouseFeed(mapper, feed), nil
}
