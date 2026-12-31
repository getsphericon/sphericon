package resources

import (
	"time"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// WarehouseFeed is the Warehouse feed of a Connection as the contract shows it, null while none is turned on.
func WarehouseFeed(c Converter, feed warehousefeeds.Feed) *siteapi.SiteWarehouseFeed {
	if !feed.TurnedOn {
		return &siteapi.SiteWarehouseFeed{Feed: siteapi.NilSiteWarehouseFeedSettings{Null: true}}
	}
	return &siteapi.SiteWarehouseFeed{Feed: siteapi.NewNilSiteWarehouseFeedSettings(c.WarehouseFeedToResource(feed, feed.RowsSent, feed.AwaitsAnswerUntil))}
}

func warehouseFeedState(paused bool) siteapi.SiteWarehouseFeedState {
	if paused {
		return siteapi.SiteWarehouseFeedStatePaused
	}
	return siteapi.SiteWarehouseFeedStateRunning
}

// nextLoadAt is null for a table that stopped: nothing loads it until someone acts.
func nextLoadAt(table *ent.WarehouseFeedTable) siteapi.NilTimestamp {
	if table.StoppedAt != nil {
		return siteapi.NilTimestamp{Null: true}
	}
	return siteapi.NewNilTimestamp(siteapi.Timestamp(table.NextLoadAt))
}

// nilSyncRunErrorCode is null for a table whose last load did not fail.
func nilSyncRunErrorCode(c Converter, code *syncrun.ErrorCode) siteapi.NilSyncRunErrorCode {
	if code == nil {
		return siteapi.NilSyncRunErrorCode{Null: true}
	}
	return siteapi.NewNilSyncRunErrorCode(c.SyncRunErrorCodeToResource(*code))
}

// nilStartOverReason is null for a table that is not loaded anew, and for a reason of a later release.
func nilStartOverReason(c Converter, reason *warehousefeedstate.StartOverReason) siteapi.NilSiteWarehouseFeedStartOverReason {
	if reason == nil || !reason.Known() {
		return siteapi.NilSiteWarehouseFeedStartOverReason{Null: true}
	}
	return siteapi.NewNilSiteWarehouseFeedStartOverReason(c.WarehouseFeedStartOverReasonToResource(*reason))
}

// nilRowsSent is null for a table whose whole history is not being loaded.
//
// goverter:context rowsSent
func nilRowsSent(table warehousefeedstate.Table, rowsSent map[warehousefeedstate.Table]int64) siteapi.NilInt64 {
	sent, loading := rowsSent[table]
	return siteapi.NilInt64{Value: sent, Null: !loading}
}

// nilAwaited is null for a table whose last call was answered, or is not awaited for long.
//
// goverter:context awaited
func nilAwaited(table warehousefeedstate.Table, awaited map[warehousefeedstate.Table]time.Time) siteapi.NilTimestamp {
	until, waits := awaited[table]
	return siteapi.NilTimestamp{Value: siteapi.Timestamp(until), Null: !waits}
}
