package site_test

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// killed leaves the jobs of the loads queued as a process that was killed does: running, with nobody to end them.
func (d *feedDriver) killed() {
	d.t.Helper()
	d.env.StampJobsRunning(d.t, warehousefeeds.LoadArgs{}.Kind(), time.Minute)
}

// queueDue queues what the sweep does. The sweep's own job, worked by the harness, queues with river's test client,
// which holds no job back as a duplicate.
func (d *feedDriver) queueDue() {
	d.t.Helper()
	// test writes: what the sweep does to the feeds is the operation under test
	due, err := testhelper.Module[*warehousefeeds.Module](d.env).Due(d.t.Context())
	require.NoError(d.t, err)
	d.env.EnqueueJobs(d.t, lo.Map(due, func(args warehousefeeds.LoadArgs, _ int) river.JobArgs { return args })...)
}

// waiting are the tables whose jobs wait for a worker, once for each job.
func (d *feedDriver) waiting() []int64 {
	d.t.Helper()
	return lo.FilterMap(d.env.JobRowsOf(d.t, warehousefeeds.LoadArgs{}.Kind()), func(row *rivertype.JobRow, _ int) (int64, bool) {
		var args warehousefeeds.LoadArgs
		require.NoError(d.t, json.Unmarshal(row.EncodedArgs, &args))
		return args.TableID, row.State == rivertype.JobStateAvailable
	})
}

func TestSiteWarehouseFeedGoesOnAfterItsProcessWasKilled(t *testing.T) {
	for name, next := range map[string]func(d *feedDriver, connection siteapi.EntityID){
		"at the next sweep":  func(d *feedDriver, _ siteapi.EntityID) { d.queueDue() },
		"when a Member asks": func(d *feedDriver, connection siteapi.EntityID) { d.do("load now", connection) },
	} {
		t.Run(name, func(t *testing.T) {
			d := newFeedDriver(t)
			connection := d.started()
			d.do("load now", connection)
			added := d.record(plain)
			d.erase(fixtures.ContactErasableID)
			d.settle()

			d.killed()
			next(d, connection)
			d.work()
			assert.Contains(t, d.rows(), added.ID)
			assert.NotContains(t, lo.Values(d.rows()), int64(fixtures.ContactErasableID))

			// The process that came after it is killed too.
			d.do("load now", connection)
			later := d.record(plain)
			d.settle()
			d.killed()
			next(d, connection)
			d.work()
			assert.Contains(t, d.rows(), later.ID)
			assert.False(t, d.feed(connection).Value.Loading)
		})
	}
}

func TestSiteWarehouseFeedQueuesOneJobInPlaceOfAKilledOne(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.do("load now", connection)
	d.killed()

	for range 3 {
		d.queueDue()
		d.do("load now", connection)
	}

	tables, err := d.scope().WarehouseFeedTable().Query().IDs(t.Context())
	require.NoError(t, err)
	assert.ElementsMatch(t, tables, d.waiting())
}

// The lease, and not the job, keeps a second call off a table: that of a killed process may still run in the
// customer's database.
func TestSiteWarehouseFeedMakesNoSecondCallBesideOneOfAKilledProcess(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.do("load now", connection)

	out := d.loadDuring(func() {
		d.do("load now", connection)
		d.killed()
		asked := slices.Clone(d.warehouse.loads)
		d.do("load now", connection)
		d.queueDue()
		d.work()
		assert.Equal(t, asked, d.warehouse.loads)
	})
	require.NoError(t, out.Err)
}

// awaited is by when each table is given up whose call has gone unanswered for a while.
func awaited(feed siteapi.NilSiteWarehouseFeedSettings) map[siteapi.SiteWarehouseFeedTableName]time.Time {
	return lo.FilterSliceToMap(feed.Value.Tables, func(table siteapi.SiteWarehouseFeedTable) (siteapi.SiteWarehouseFeedTableName, time.Time, bool) {
		return table.Name, time.Time(table.AwaitsAnswerUntil.Value), !table.AwaitsAnswerUntil.Null
	})
}

// The answer to "Load now" tells which tables it does not load yet: one whose process was killed waits until nothing of
// its call can still run.
func TestSiteWarehouseFeedTellsWhichTableWaitsForTheAnswerToItsLastCall(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.do("load now", connection)

	out := d.loadDuring(func() {
		assert.Empty(t, awaited(d.do("load now", connection)), "most calls are answered within a minute")
		d.clock.Advance(2 * time.Minute)
		waiting := awaited(d.do("load now", connection))
		until, waits := waiting[siteapi.SiteWarehouseFeedTableNameEvents]
		assert.True(t, waits)
		assert.WithinDuration(t, d.clock.Now().Add(14*time.Minute+30*time.Second), until, time.Second)
		assert.Equal(t, []siteapi.SiteWarehouseFeedTableName{siteapi.SiteWarehouseFeedTableNameEvents}, lo.Keys(waiting))
	})
	require.NoError(t, out.Err)
	assert.Empty(t, awaited(d.feed(connection)))
}
