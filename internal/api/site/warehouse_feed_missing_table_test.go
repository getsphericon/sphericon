package site_test

import (
	"context"
	"testing"
	"time"

	"github.com/getsphericon/integrations"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// assertStartingOver fails unless the Events wait for a load anew because their table was gone, which is no failure.
func (d *feedDriver) assertStartingOver(connection siteapi.EntityID) {
	d.t.Helper()
	table := d.table(connection)
	assert.Equal(d.t, siteapi.SiteWarehouseFeedLoadStateAgain, table.State)
	assert.Equal(d.t, siteapi.SiteWarehouseFeedStartOverReasonTableMissing, table.StartOverReason.Value)
	assert.True(d.t, table.Error.Null)
	assert.True(d.t, table.StoppedAt.Null)
	assert.Empty(d.t, d.failingFeeds())
}

func TestSiteWarehouseFeedLoadsADroppedTableAnew(t *testing.T) {
	d := newFeedDriver(t)
	doomed := d.record(plain)
	d.settle()
	connection := d.started()
	named := d.namesOf(fixtures.ContactErasableID)
	d.database().Drop("events")
	d.record(plain)
	d.deleteEvent(doomed.ID)
	d.erase(fixtures.ContactErasableID)
	d.settle()
	d.clock.Advance(feedInterval)

	d.goesOn()
	d.assertStartingOver(connection)
	assert.Empty(t, d.rows(), "the changes alone never make a table")
	d.sweep(0)

	d.assertInStep()
	assert.NotContains(t, d.rows(), doomed.ID)
	d.assertNobodyNamed(fixtures.ContactErasableID, named)
	d.assertFollowing(connection)
	for _, run := range d.runs(d.owner, connection) {
		assert.Equal(t, siteapi.SyncRunStateSucceeded, run.RunState)
	}
}

// dropped is the Connection of a feed whose Events were dropped from its database, with their load due.
func (d *feedDriver) dropped() siteapi.EntityID {
	d.t.Helper()
	connection := d.started()
	d.settle()
	d.clock.Advance(feedInterval)
	d.database().Drop("events")
	return connection
}

// droppedAgain is one whose Events were dropped once more, right after the load anew put them back.
func (d *feedDriver) droppedAgain() siteapi.EntityID {
	d.t.Helper()
	connection := d.dropped()
	for range 4 { // What finds it gone, every row, the last removals and the swap.
		d.goesOn()
	}
	require.NotEmpty(d.t, d.rows())
	d.database().Drop("events")
	return connection
}

func TestSiteWarehouseFeedWaitsForTheIntervalWhenATableIsDroppedAgainAtOnce(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.droppedAgain()

	out := d.step(t.Context())
	require.NoError(t, out.Err)
	assert.False(t, out.Yield)
	d.assertStartingOver(connection)
	d.sweep(feedInterval / 2)
	assert.Empty(t, d.rows())

	d.sweep(feedInterval / 2)
	d.assertInStep()
	d.assertFollowing(connection)
}

// The call that made the table may have been the one that was lost, so the next one takes it as it finds it.
func TestSiteWarehouseFeedMakesTheTableAfterALostFirstAnswer(t *testing.T) {
	for name, meanwhile := range map[string]func(d *feedDriver){
		"the table stands":  func(*feedDriver) {},
		"there is no table": func(d *feedDriver) { d.database().Drop("events") },
	} {
		t.Run(name, func(t *testing.T) {
			d := newFeedDriver(t)
			connection := connectDatabase(t, d.owner, d.initech, feedDatabase)
			_, err := turnOnFeed(t, d.owner, d.initech, connection)
			require.NoError(t, err)
			d.env.DeleteJobs(t, warehousefeeds.LoadArgs{})
			ctx, stop := context.WithCancel(t.Context())
			defer stop()
			d.warehouse.stop, d.warehouse.stopAfter = stop, 1
			require.ErrorIs(t, d.step(ctx).Err, context.Canceled)
			meanwhile(d)

			d.sweep(feedInterval)

			d.assertInStep()
			d.assertFollowing(connection)
			assert.ElementsMatch(t, lo.Keys(d.rows()), lo.Flatten(d.warehouse.loads[1:]), "the history is sent once more, and not twice")
		})
	}
}

func TestSiteWarehouseFeedLoadsATableAnewThatIsDroppedDuringItsFirstLoad(t *testing.T) {
	d := newFeedDriver(t)
	connection := connectDatabase(t, d.owner, d.initech, feedDatabase)
	_, err := turnOnFeed(t, d.owner, d.initech, connection)
	require.NoError(t, err)
	d.env.DeleteJobs(t, warehousefeeds.LoadArgs{})
	newest := d.record(plain)
	// test writes: a first load of more rows than one call takes stands here between two calls
	err = d.scope().WarehouseFeedTable().Update().Where(warehousefeedtable.TableNameEQ(warehousefeedstate.Events)).
		SetLoadedXid(newest.WrittenXid).SetLoadedLast(newest.ID).Exec(t.Context())
	require.NoError(t, err)

	d.goesOn()
	d.assertStartingOver(connection)
	d.settle()
	d.sweep(0)

	d.assertInStep()
	d.assertFollowing(connection)
}

func TestSiteWarehouseFeedTurnedOnAgainMakesADroppedTable(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.do("turn off", connection)
	d.database().Drop("events")

	_, err := turnOnFeed(t, d.owner, d.initech, connection)
	require.NoError(t, err)
	d.goesOn()

	assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateFollowing, d.table(connection).State)
	d.assertInStep()
}

func TestSiteWarehouseFeedLoadsADroppedTableNowWhenAskedDuringTheCallThatMissesIt(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.droppedAgain()

	out := d.loadDuring(func() {
		d.clock.Advance(time.Second)
		d.do("load now", connection)
	})
	require.NoError(t, out.Err)
	assert.True(t, out.Yield, "the load that was asked for follows at once")
	d.assertStartingOver(connection)
	d.sweep(0)

	d.assertInStep()
	d.assertFollowing(connection)
}

func TestSiteWarehouseFeedLoadsNowATableThatWaitsForTheInterval(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.droppedAgain()
	require.NoError(t, d.step(t.Context()).Err)
	require.Greater(t, time.Time(d.table(connection).NextLoadAt.Value), d.clock.Now())

	d.do("load now", connection)
	d.env.DeleteJobs(t, warehousefeeds.LoadArgs{})
	d.goesOn()
	assert.WithinDuration(t, d.clock.Now(), time.Time(d.table(connection).NextLoadAt.Value), time.Second, "it waits no more")
	d.sweep(0)

	d.assertInStep()
	d.assertFollowing(connection)
}

func TestSiteWarehouseFeedStartedOverByHandStillSaysThatTheTableIsMissing(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.dropped()
	d.goesOn()

	d.do("start over", connection)
	d.assertStartingOver(connection)
	assert.Equal(t, siteapi.SiteWarehouseFeedStartOverReasonByHand,
		d.tableNamed(connection, siteapi.SiteWarehouseFeedTableNameTags).StartOverReason.Value)
	d.work()

	d.assertInStep()
	d.assertFollowing(connection)
}

func TestSiteWarehouseFeedChangedDuringTheCallThatMissesATable(t *testing.T) {
	for name, tc := range map[string]struct {
		// during is what a Member does while the call runs, and after what they do once it is answered.
		during string
		after  func(d *feedDriver, connection siteapi.EntityID)
	}{
		"started over": {during: "start over", after: func(*feedDriver, siteapi.EntityID) {}},
		"paused": {during: "pause", after: func(d *feedDriver, connection siteapi.EntityID) {
			d.assertStartingOver(connection)
			d.sweep(feedInterval)
			require.Empty(d.t, d.rows(), "a paused feed loads nothing")
			d.do("resume", connection)
		}},
		"turned off": {during: "turn off", after: func(d *feedDriver, connection siteapi.EntityID) {
			d.sweep(feedInterval)
			require.Empty(d.t, d.rows(), "a feed that is off loads nothing")
			_, err := turnOnFeed(d.t, d.owner, d.initech, connection)
			require.NoError(d.t, err)
			require.Equal(d.t, siteapi.SiteWarehouseFeedLoadStateFirst, d.table(connection).State)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			d := newFeedDriver(t)
			connection := d.dropped()

			out := d.loadDuring(func() { d.do(tc.during, connection) })
			require.NoError(t, out.Err)
			tc.after(d, connection)
			d.sweep(integrations.MaxCallDuration + 5*time.Minute)

			d.assertInStep()
			d.assertFollowing(connection)
		})
	}
}
