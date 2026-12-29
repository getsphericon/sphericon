package resources

import (
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

// WarehouseFeed is the Warehouse feed of a Connection as the contract shows it, null while none is turned on.
func WarehouseFeed(c Converter, feed warehousefeeds.Feed) *externalapi.WarehouseFeed {
	if !feed.TurnedOn {
		return &externalapi.WarehouseFeed{Feed: externalapi.NilWarehouseFeedSettings{Null: true}}
	}
	return &externalapi.WarehouseFeed{Feed: externalapi.NewNilWarehouseFeedSettings(c.WarehouseFeedToResource(feed))}
}

func warehouseFeedState(paused bool) externalapi.WarehouseFeedState {
	if paused {
		return externalapi.WarehouseFeedStatePaused
	}
	return externalapi.WarehouseFeedStateRunning
}

// nilSyncRunErrorCode is null for a table whose last load did not fail.
func nilSyncRunErrorCode(c Converter, code *syncrun.ErrorCode) externalapi.NilSyncRunErrorCode {
	if code == nil {
		return externalapi.NilSyncRunErrorCode{Null: true}
	}
	return externalapi.NewNilSyncRunErrorCode(c.SyncRunErrorCodeToResource(*code))
}
