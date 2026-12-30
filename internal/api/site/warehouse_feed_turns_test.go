package site_test

import (
	"testing"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// takingBothPlaces makes the calls of the feed's first two tables at once, as many as an account takes, and calls
// happen while both are under way.
func (d *feedDriver) takingBothPlaces(happen func()) {
	d.t.Helper()
	tables, err := d.scope().WarehouseFeedTable().Query().Order(ent.Asc(warehousefeedtable.FieldID)).Limit(2).IDs(d.t.Context())
	require.NoError(d.t, err)
	happened := false
	d.warehouse.during = func() {
		d.warehouse.during = func() {
			happened = true
			happen()
		}
		// test writes: two loads at once are what the others wait for
		require.NoError(d.t, testhelper.Module[*warehousefeeds.Module](d.env).Load(d.t.Context(), d.scope(), tables[1]).Err)
	}
	// test writes: two loads at once are what the others wait for
	require.NoError(d.t, testhelper.Module[*warehousefeeds.Module](d.env).Load(d.t.Context(), d.scope(), tables[0]).Err)
	require.True(d.t, happened, "no two calls were made at once")
}

func (d *feedDriver) states(connection siteapi.EntityID) []siteapi.SiteWarehouseFeedLoadState {
	d.t.Helper()
	return lo.Uniq(lo.Map(d.feed(connection).Value.Tables, func(table siteapi.SiteWarehouseFeedTable, _ int) siteapi.SiteWarehouseFeedLoadState {
		return table.State
	}))
}

func TestSiteWarehouseFeedLoadsATableAsSoonAsOneBeforeItEnds(t *testing.T) {
	d := newFeedDriver(t)
	connection := connectDatabase(t, d.owner, d.initech, feedDatabase)
	_, err := turnOnFeed(t, d.owner, d.initech, connection)
	require.NoError(t, err)

	d.takingBothPlaces(func() {
		d.work()
		assert.Contains(t, d.states(connection), siteapi.SiteWarehouseFeedLoadStateFirst, "the others found no place")
	})
	d.work()

	assert.Equal(t, []siteapi.SiteWarehouseFeedLoadState{siteapi.SiteWarehouseFeedLoadStateFollowing}, d.states(connection))
	assert.False(t, d.feed(connection).Value.Loading)
}

func TestSiteWarehouseFeedIsLoadingWhileTablesWaitForTheirTurn(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.clock.Advance(time.Hour)
	d.do("load now", connection)

	d.takingBothPlaces(d.work)
	assert.True(t, d.feed(connection).Value.Loading)

	d.work()
	assert.False(t, d.feed(connection).Value.Loading)
}

// A server that asks to be left alone puts the load asked for off, and it is still to come.
func TestSiteWarehouseFeedIsLoadingWhileALoadAskedForIsPutOff(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.do("load now", connection)
	d.refuse(v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE)
	d.work()
	d.warehouse.Refuse(nil)
	d.do("load now", connection)
	d.work()

	assert.True(t, d.feed(connection).Value.Loading)
}
