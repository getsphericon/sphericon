package site_test

import (
	"context"
	"testing"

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

func TestSiteWarehouseFeedWaitsForTheIntervalWhenATableIsDroppedAgainAtOnce(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.settle()
	d.clock.Advance(feedInterval)
	d.database().Drop("events")
	for range 4 { // What finds it gone, every row, the last removals and the swap.
		d.goesOn()
	}
	require.NotEmpty(t, d.rows())
	d.database().Drop("events")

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
			d.warehouse.stop, d.warehouse.stopAfter = stop, 1
			require.Error(t, d.step(ctx).Err)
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
