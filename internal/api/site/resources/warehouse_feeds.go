package resources

import (
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

// WarehouseFeed is the Warehouse feed of a Connection as the contract shows it, null while none is turned on.
func WarehouseFeed(c Converter, feed warehousefeeds.Feed) *siteapi.SiteWarehouseFeed {
	if !feed.TurnedOn {
		return &siteapi.SiteWarehouseFeed{Feed: siteapi.NilSiteWarehouseFeedSettings{Null: true}}
	}
	return &siteapi.SiteWarehouseFeed{Feed: siteapi.NewNilSiteWarehouseFeedSettings(c.WarehouseFeedToResource(feed))}
}

func warehouseFeedState(paused bool) siteapi.SiteWarehouseFeedState {
	if paused {
		return siteapi.SiteWarehouseFeedStatePaused
	}
	return siteapi.SiteWarehouseFeedStateRunning
}

// nilSyncRunErrorCode is null for a table whose last load did not fail.
func nilSyncRunErrorCode(c Converter, code *syncrun.ErrorCode) siteapi.NilSyncRunErrorCode {
	if code == nil {
		return siteapi.NilSyncRunErrorCode{Null: true}
	}
	return siteapi.NewNilSyncRunErrorCode(c.SyncRunErrorCodeToResource(*code))
}
