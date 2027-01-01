package site_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// Here the databases lack a table that an earlier load made: the customer dropped it. The changes alone never make one,
// so the whole history goes again.

// One that had caught up is loaded anew at once. One that was dropped again right after a load anew waits for the
// interval, or whatever drops it would have the whole history sent without an end.
func TestWarehouseFeedLoadOfADroppedTableStartsOver(t *testing.T) {
	for name, tc := range map[string]struct {
		connection, table int64
		atOnce            bool
		next              time.Duration
	}{
		"one that had caught up": {fixtures.ConnectionFeedlabFollowingID, fixtures.WarehouseFeedTableFeedlabFollowingEventsID, true, 0},
		"one in its first load":  {fixtures.ConnectionFeedlabPartID, fixtures.WarehouseFeedTableFeedlabPartEventsID, true, 0},
		"one that is gone again": {fixtures.ConnectionFeedlabDroppedID, fixtures.WarehouseFeedTableFeedlabDroppedEventsID, false, feedInterval},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)

			out := env.load(t.Context(), tc.table)

			assert.Equal(t, jobrun.Outcome{Yield: tc.atOnce}, out)
			made := env.database(t, tc.connection).Tables()
			assert.Empty(t, made, "the changes alone never make a table")
			table := env.feedTable(t, tc.table)
			assert.Equal(t, warehousefeedstate.LoadAgain, table.LoadState)
			assert.Equal(t, warehousefeedstate.TableMissing, lo.FromPtr(table.StartOverReason))
			assert.WithinDuration(t, env.clock.Now().Add(tc.next), table.NextLoadAt, time.Second)
			assert.Nil(t, table.ErrorCode, "it is no failure")
			runs := env.feedRuns(t, tc.connection)
			failed := lo.Filter(runs, func(run *ent.ConnectionSyncRun, _ int) bool { return run.RunState == syncrun.Failed })
			assert.Empty(t, failed)
		})
	}
}

func TestWarehouseFeedLoadOfADroppedTableIsDoneAtOnceWhenAskedForDuringTheCall(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	params := siteapi.SiteWarehouseFeedsLoadParams(feedParams(fixtures.ConnectionFeedlabDroppedID))
	env.warehouse.during = func() {
		env.clock.Advance(time.Second)
		// test writes: the request in the middle of the call is the rule
		_, err := faye.SiteWarehouseFeedsLoad(t.Context(), params)
		require.NoError(t, err)
	}

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabDroppedEventsID)

	assert.Equal(t, jobrun.Outcome{Yield: true}, out)
	state := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabDroppedEventsID).LoadState
	assert.Equal(t, warehousefeedstate.LoadAgain, state)
}

// The load anew that a Member asked for is the next one, so the table waits for the interval no more.
func TestWarehouseFeedLoadAskedForOfADroppedTableBeginsItAnew(t *testing.T) {
	env := newFeedEnv(t)

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabWaitingAskedEventsID)

	assert.Equal(t, jobrun.Outcome{Yield: true}, out)
	made := env.database(t, fixtures.ConnectionFeedlabWaitingAskedID).Tables()
	assert.Equal(t, []string{"events__new"}, made)
	table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabWaitingAskedEventsID)
	assert.Equal(t, warehousefeedstate.LoadClosing, table.LoadState)
	assert.WithinDuration(t, env.clock.Now(), table.NextLoadAt, time.Second)
}

// A feed that was turned on again has every row still to come, so its table may stand or not.
func TestWarehouseFeedLoadOfAFeedTurnedOnAgainMakesADroppedTable(t *testing.T) {
	env := newFeedEnv(t)

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabBackEventsID)

	require.NoError(t, out.Err)
	rows := lo.Keys(fedRows(env.database(t, fixtures.ConnectionFeedlabBackID), "events"))
	assert.ElementsMatch(t, []int64{fixtures.EventFeedlabOldID, fixtures.EventFeedlabNewID, fixtures.EventFeedlabMovedID}, rows)
	state := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabBackEventsID).LoadState
	assert.Equal(t, warehousefeedstate.LoadFollowing, state)
}

// The table is loaded anew for the reason that a Member gave meanwhile, a paused feed once it is resumed, and one that
// was turned off not at all.
func TestWarehouseFeedLoadOfADroppedTableHeedsWhatAMemberDidDuringTheCall(t *testing.T) {
	for name, tc := range map[string]struct {
		change string
		state  warehousefeedstate.LoadState
		reason *warehousefeedstate.StartOverReason
	}{
		"started over": {"start over", warehousefeedstate.LoadAgain, new(warehousefeedstate.ByHand)},
		"paused":       {"pause", warehousefeedstate.LoadAgain, new(warehousefeedstate.TableMissing)},
		"turned off":   {"turn off", warehousefeedstate.LoadFollowing, nil},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
			env.warehouse.during = func() {
				// test writes: what the Member does in the middle of the call is the rule
				_, err := env.change(t, faye, tc.change, fixtures.ConnectionFeedlabFollowingID)
				require.NoError(t, err)
			}

			out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabFollowingEventsID)

			require.NoError(t, out.Err)
			table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabFollowingEventsID)
			assert.Equal(t, tc.state, table.LoadState)
			assert.Equal(t, tc.reason, table.StartOverReason)
		})
	}
}

func TestSiteWarehouseFeedsStartOverStillSaysThatATableIsMissing(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	params := siteapi.SiteWarehouseFeedsStartOverParams(feedParams(fixtures.ConnectionFeedlabWaitingID))

	started, err := faye.SiteWarehouseFeedsStartOver(t.Context(), params)

	require.NoError(t, err)
	table := started.Feed.Value.Tables[0]
	assert.Equal(t, siteapi.SiteWarehouseFeedStartOverReasonTableMissing, table.StartOverReason.Value)
	assert.WithinDuration(t, env.FixturesNow(), time.Time(table.NextLoadAt.Value), time.Second)
	stored := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabWaitingEventsID)
	assert.Equal(t, warehousefeedstate.TableMissing, lo.FromPtr(stored.StartOverReason))
	assert.WithinDuration(t, env.FixturesNow(), stored.NextLoadAt, time.Second)
	queued := env.feedLoadsQueued(t)
	assert.Equal(t, []int64{fixtures.WarehouseFeedTableFeedlabWaitingEventsID}, queued)
}
