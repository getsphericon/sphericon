package resources

import (
	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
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

// nextLoadAt is null for a table that stopped: nothing loads it until someone acts.
func nextLoadAt(table *ent.WarehouseFeedTable) externalapi.NilTimestamp {
	if table.StoppedAt != nil {
		return externalapi.NilTimestamp{Null: true}
	}
	return externalapi.NewNilTimestamp(externalapi.Timestamp(table.NextLoadAt))
}

// nilSyncRunErrorCode is null for a table whose last load did not fail.
func nilSyncRunErrorCode(c Converter, code *syncrun.ErrorCode) externalapi.NilSyncRunErrorCode {
	if code == nil {
		return externalapi.NilSyncRunErrorCode{Null: true}
	}
	return externalapi.NewNilSyncRunErrorCode(c.SyncRunErrorCodeToResource(*code))
}

// nilStartOverReason is null for a table that is not loaded anew, and for a reason of a later release.
func nilStartOverReason(c Converter, reason *warehousefeedstate.StartOverReason) externalapi.NilWarehouseFeedStartOverReason {
	if reason == nil || !reason.Known() {
		return externalapi.NilWarehouseFeedStartOverReason{Null: true}
	}
	return externalapi.NewNilWarehouseFeedStartOverReason(c.WarehouseFeedStartOverReasonToResource(*reason))
}
