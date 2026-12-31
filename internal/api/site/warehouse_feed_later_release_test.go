package site_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// While an Instance is upgraded, and after an upgrade that was undone, a feed may hold what the release after this one
// stored (ADR 0368).

// laterTable is a table that no release has yet.
const laterTable warehousefeedstate.Table = "table_of_a_later_release"

// addLaterTable gives the feed a table of a later release, which is due.
func (d *feedDriver) addLaterTable() {
	d.t.Helper()
	// test writes: the row is of a Connection whose settings only the operation seals, so no fixture row has it
	d.env.AddLaterFeedTable(d.t, fixtures.InitechID, laterTable, d.clock.Now())
}

// stored is everything stored of a table of the feed.
func (d *feedDriver) stored(table warehousefeedstate.Table) string {
	d.t.Helper()
	row, err := d.scope().WarehouseFeedTable().Query().Where(warehousefeedtable.TableNameEQ(table)).Only(d.t.Context())
	require.NoError(d.t, err)
	return row.String()
}

func TestSiteWarehouseFeedLeavesATableOfALaterReleaseAlone(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.addLaterTable()
	stored := d.stored(laterTable)

	added := d.record(plain)
	d.nextLoad()
	assert.Equal(t, stored, d.stored(laterTable), "after a load of the interval")
	assert.Contains(t, d.rows(), added.ID)
	d.assertFollowing(connection)

	for _, change := range []string{"load now", "pause", "resume", "start over"} {
		shown := d.do(change, connection)
		d.sweep(time.Minute)
		assert.Equal(t, stored, d.stored(laterTable), change)
		names := lo.Map(shown.Value.Tables, func(table siteapi.SiteWarehouseFeedTable, _ int) siteapi.SiteWarehouseFeedTableName {
			return table.Name
		})
		assert.ElementsMatch(t, siteapi.SiteWarehouseFeedTableName("").AllValues(), names, change)
	}
	d.assertInStep()
	d.assertFollowing(connection)
}

func TestSiteWarehouseFeedShowsNoReasonOfALaterRelease(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.startedOver()
	// test writes: the row is of a Connection whose settings only the operation seals, so no fixture row has it
	d.env.SetLaterStartOverReason(t, fixtures.InitechID, "reason_of_a_later_release")

	table := d.table(connection)

	assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateAgain, table.State)
	assert.True(t, table.StartOverReason.Null)
}

// setColumnsGained has the Contacts loaded with as many more columns than this release has.
func (d *feedDriver) setColumnsGained(more int, change func(update *ent.WarehouseFeedTableScopedUpdate)) {
	d.t.Helper()
	table := d.scope().WarehouseFeedTable()
	row, err := table.Query().Where(warehousefeedtable.TableNameEQ(warehousefeedstate.Contacts)).Only(d.t.Context())
	require.NoError(d.t, err)
	// test writes: what a later release stores is the subject, and no operation of this one does it
	update := table.Update().Where(warehousefeedtable.ID(row.ID)).SetColumnsGained(row.ColumnsGained + more)
	change(update)
	require.NoError(d.t, update.Exec(d.t.Context()))
}

// The later release asked for the Contacts to be loaded anew with columns it added, and was then undone.
func TestSiteWarehouseFeedLeavesATableWithColumnsOfALaterReleaseAlone(t *testing.T) {
	const contacts = warehousefeedstate.Contacts
	d := newFeedDriver(t)
	connection := d.started()
	people := d.contacts()
	d.setColumnsGained(1, func(update *ent.WarehouseFeedTableScopedUpdate) {
		update.SetLoadState(warehousefeedstate.LoadAgain).SetStartOverReason(warehousefeedstate.ByHand).SetNextLoadAt(d.clock.Now())
	})
	stored := d.stored(contacts)
	standsStill := func(when string) {
		assert.Equal(t, stored, d.stored(contacts), when)
		assert.Equal(t, people, d.contacts(), when)
		shown := d.tableNamed(connection, siteapi.SiteWarehouseFeedTableNameContacts)
		assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateAgain, shown.State, when)
		assert.True(t, shown.Error.Null, when)
		for _, name := range lo.Without(siteapi.SiteWarehouseFeedTableName("").AllValues(), siteapi.SiteWarehouseFeedTableNameContacts) {
			assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateFollowing, d.tableNamed(connection, name).State, "%s %s", name, when)
		}
	}

	d.erase(fixtures.ContactErasableID)
	added := d.record(plain)
	d.nextLoad()
	standsStill("after a load of the interval")
	assert.Contains(t, d.rows(), added.ID)
	assert.False(t, d.feed(connection).Value.Loading, "nothing is about to be loaded")
	for _, change := range []string{"load now", "pause", "resume", "start over", "turn off"} {
		d.do(change, connection)
		d.sweep(time.Minute)
	}
	_, err := turnOnFeed(t, d.owner, d.initech, connection)
	require.NoError(t, err)
	d.work()
	standsStill("after every change of a Member")

	d.setColumnsGained(-1, func(*ent.WarehouseFeedTableScopedUpdate) {}) // As for a release that has them.
	d.nextLoad()
	assert.NotContains(t, d.contacts(), int64(fixtures.ContactErasableID))
	d.assertFollowing(connection)
}
