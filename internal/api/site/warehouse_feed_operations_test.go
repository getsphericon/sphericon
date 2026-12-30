package site_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// feedChange is one thing a Member does with a feed that is turned on.
type feedChange struct {
	name string
	make func(ctx context.Context) (*siteapi.SiteWarehouseFeed, error)
}

// feedChanges are all of them, in an order a running feed takes.
func feedChanges(client *siteapi.Client, workspace, connection siteapi.EntityID) []feedChange {
	return []feedChange{
		{"load now", func(ctx context.Context) (*siteapi.SiteWarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test: what it answers or its refusal is asserted
			return client.SiteWarehouseFeedsLoad(ctx, siteapi.SiteWarehouseFeedsLoadParams{WorkspaceID: workspace, ConnectionID: connection})
		}},
		{"change the interval", func(ctx context.Context) (*siteapi.SiteWarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test: what it answers or its refusal is asserted
			return client.SiteWarehouseFeedsUpdate(ctx, &siteapi.SiteUpdateWarehouseFeedInput{Interval: siteapi.SiteWarehouseFeedInterval30m},
				siteapi.SiteWarehouseFeedsUpdateParams{WorkspaceID: workspace, ConnectionID: connection})
		}},
		{"start over", func(ctx context.Context) (*siteapi.SiteWarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test: what it answers or its refusal is asserted
			return client.SiteWarehouseFeedsStartOver(ctx, siteapi.SiteWarehouseFeedsStartOverParams{WorkspaceID: workspace, ConnectionID: connection})
		}},
		{"pause", func(ctx context.Context) (*siteapi.SiteWarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test: what it answers or its refusal is asserted
			return client.SiteWarehouseFeedsPause(ctx, siteapi.SiteWarehouseFeedsPauseParams{WorkspaceID: workspace, ConnectionID: connection})
		}},
		{"resume", func(ctx context.Context) (*siteapi.SiteWarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test: what it answers or its refusal is asserted
			return client.SiteWarehouseFeedsResume(ctx, siteapi.SiteWarehouseFeedsResumeParams{WorkspaceID: workspace, ConnectionID: connection})
		}},
		{"turn off", func(ctx context.Context) (*siteapi.SiteWarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test: what it answers or its refusal is asserted
			return client.SiteWarehouseFeedsTurnOff(ctx, siteapi.SiteWarehouseFeedsTurnOffParams{WorkspaceID: workspace, ConnectionID: connection})
		}},
	}
}

// try makes the change of that name as the owner.
func (d *feedDriver) try(name string, connection siteapi.EntityID) (*siteapi.SiteWarehouseFeed, error) {
	d.t.Helper()
	change, found := lo.Find(feedChanges(d.owner, d.initech, connection), func(c feedChange) bool { return c.name == name })
	require.True(d.t, found, name)
	return change.make(d.t.Context())
}

// do makes the change and answers the feed after it.
func (d *feedDriver) do(name string, connection siteapi.EntityID) siteapi.NilSiteWarehouseFeedSettings {
	d.t.Helper()
	state, err := d.try(name, connection)
	require.NoError(d.t, err, name)
	return state.Feed
}

// refused fails unless the change is refused as a conflict, and answers why.
func (d *feedDriver) refused(name string, connection siteapi.EntityID) string {
	d.t.Helper()
	_, err := d.try(name, connection)
	return testhelper.SiteMessage(testhelper.SiteRefusal(d.t, err, http.StatusConflict, name))
}

// feed is the feed as the page shows it.
func (d *feedDriver) feed(connection siteapi.EntityID) siteapi.NilSiteWarehouseFeedSettings {
	d.t.Helper()
	state, err := d.owner.SiteWarehouseFeedsGet(d.t.Context(), siteapi.SiteWarehouseFeedsGetParams{WorkspaceID: d.initech, ConnectionID: connection})
	require.NoError(d.t, err)
	return state.Feed
}

// loadDuring makes the call due for the Events, and calls happen in the middle of it. The job of the
// table is not run by the queue's test worker, which would keep it locked against what happen queues.
func (d *feedDriver) loadDuring(happen func()) jobrun.Outcome {
	d.t.Helper()
	table, err := d.scope().WarehouseFeedTable().Query().Where(warehousefeedtable.TableNameEQ(warehousefeedstate.Events)).Only(d.t.Context())
	require.NoError(d.t, err)
	d.env.DeleteJobs(d.t, warehousefeeds.LoadArgs{})
	happened := false
	d.warehouse.during = func() {
		happened = true
		happen()
	}
	// test writes: a load that something happens in the middle of is the operation under test
	out := testhelper.Module[*warehousefeeds.Module](d.env).Load(d.t.Context(), d.scope(), table.ID)
	require.True(d.t, happened, "no call was made")
	return out
}

func (d *feedDriver) deleteEvent(id int64) {
	d.t.Helper()
	// test writes: a deleted Event the copy has to follow
	require.NoError(d.t, d.env.Unscoped.Event.DeleteOneID(id).Exec(d.t.Context()))
}

func TestSiteWarehouseFeedLoadsNowBesideTheInterval(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	planned := d.table(connection).NextLoadAt.Value
	added := d.record(plain)
	d.settle()
	d.clock.Advance(time.Hour)
	d.warehouse.loads = nil

	asked := d.do("load now", connection)
	assert.True(t, asked.Value.Loading)
	assert.True(t, d.do("load now", connection).Value.Loading, "asked for twice")
	d.work()

	assert.Equal(t, [][]int64{{added.ID}}, d.warehouse.loads)
	d.assertInStep()
	assert.False(t, d.feed(connection).Value.Loading)
	assert.Equal(t, planned, d.table(connection).NextLoadAt.Value)

	// The load of the interval comes when it would have.
	later := d.record(plain)
	d.settle()
	d.sweep(time.Hour)
	require.NotContains(t, d.rows(), later.ID)
	d.sweep(time.Hour)
	assert.Contains(t, d.rows(), later.ID)
}

func TestSiteWarehouseFeedStartsNoSecondLoadWhileOneRuns(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	added := d.record(plain)
	d.settle()
	d.do("load now", connection)
	d.warehouse.loads = nil

	out := d.loadDuring(func() {
		asked := slices.Clone(d.warehouse.loads)
		assert.True(t, d.do("load now", connection).Value.Loading)
		d.work()
		assert.Equal(t, asked, d.warehouse.loads, "the job queued meanwhile finds the table held")
	})
	require.NoError(t, out.Err)
	d.work()

	assert.Equal(t, [][]int64{{added.ID}}, d.warehouse.loads)
	d.assertInStep()
}

// A load asked for while one runs has what was written since that one began.
func TestSiteWarehouseFeedLoadsAgainWhenAskedDuringALoad(t *testing.T) {
	for name, answered := range map[string]func(d *feedDriver){
		"that is answered": (*feedDriver).back,
		"that fails":       (*feedDriver).away,
	} {
		t.Run(name, func(t *testing.T) {
			d := newFeedDriver(t)
			connection := d.started()
			d.do("load now", connection)
			var added int64

			out := d.loadDuring(func() {
				d.clock.Advance(time.Second)
				added = d.record(plain).ID
				d.settle()
				d.do("load now", connection)
				d.work()
				assert.NotContains(t, d.rows(), added, "no second load beside the first")
				answered(d)
			})
			require.NoError(t, out.Err)
			assert.True(t, out.Yield, "the next call follows at once")
			assert.True(t, d.feed(connection).Value.Loading)
			require.NotContains(t, d.rows(), added)

			d.back()
			out = d.step(t.Context())
			require.NoError(t, out.Err)
			assert.False(t, out.Yield)
			assert.Contains(t, d.rows(), added)
			d.assertInStep()
			assert.True(t, d.table(connection).Error.Null)
		})
	}
}

func TestSiteWarehouseFeedLoadsNowWhatFailed(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	missed := d.record(plain)
	d.away()
	d.nextLoad()
	retry := d.table(connection).NextLoadAt.Value
	require.Equal(t, siteapi.SyncRunErrorCodeServiceUnavailable, d.table(connection).Error.Value)

	// Another failure ends the load asked for: nothing is tried again before the pause is over.
	d.do("load now", connection)
	d.work()
	assert.Equal(t, siteapi.SyncRunErrorCodeServiceUnavailable, d.table(connection).Error.Value)
	assert.Equal(t, retry, d.table(connection).NextLoadAt.Value)
	assert.False(t, d.feed(connection).Value.Loading)

	d.back()
	d.do("load now", connection)
	d.work()
	assert.True(t, d.table(connection).Error.Null)
	assert.Contains(t, d.rows(), missed.ID)
	d.assertInStep()
}

func TestSiteWarehouseFeedThatStoppedIsNotLoadedNowAndStartsOver(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.record(plain)
	d.refuse(v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS)
	d.nextLoad()
	require.False(t, d.table(connection).StoppedAt.Null)
	assert.Contains(t, d.refused("load now", connection), "Every table of the feed has stopped")

	d.warehouse.Refuse(nil)
	d.do("turn off", connection)
	assert.Empty(t, d.attention(), "nobody is told of a feed that is off")
	_, err := turnOnFeed(t, d.owner, d.initech, connection)
	require.NoError(t, err)
	d.work()
	table := d.table(connection)
	assert.True(t, table.StoppedAt.Null)
	assert.True(t, table.Error.Null)
	d.assertInStep()
}

func TestSiteWarehouseFeedMissesNothingWrittenDuringAPause(t *testing.T) {
	d := newFeedDriver(t)
	doomed := d.record(plain)
	d.settle()
	connection := d.started()
	before := d.rows()

	paused := d.do("pause", connection)
	assert.Equal(t, siteapi.SiteWarehouseFeedStatePaused, paused.Value.State)
	assert.Equal(t, paused, d.do("pause", connection), "a paused feed is left as it is")
	added := d.record(plain)
	d.deleteEvent(doomed.ID)
	d.erase(fixtures.ContactErasableID)
	d.nextLoad()
	require.Equal(t, before, d.rows())
	assert.False(t, d.feed(connection).Value.Loading)
	assert.Contains(t, d.refused("load now", connection), "paused")

	resumed := d.do("resume", connection)
	assert.Equal(t, siteapi.SiteWarehouseFeedStateRunning, resumed.Value.State)
	d.work()
	rows := d.rows()
	assert.Contains(t, rows, added.ID)
	assert.NotContains(t, rows, doomed.ID)
	assert.NotContains(t, lo.Values(rows), int64(fixtures.ContactErasableID))
	d.assertInStep()
}

func TestSiteWarehouseFeedPausedDuringALoadGoesOnFromAfterIt(t *testing.T) {
	d := newFeedDriver(t)
	connection := connectDatabase(t, d.owner, d.initech, feedDatabase)
	_, err := turnOnFeed(t, d.owner, d.initech, connection)
	require.NoError(t, err)

	out := d.loadDuring(func() { d.do("pause", connection) })
	require.NoError(t, out.Err)
	d.assertInStep()
	assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateFollowing, d.table(connection).State, "the call under way counts")
	loads, whole := d.warehouse.loads, d.rows()
	d.record(plain)
	d.nextLoad()
	require.Equal(t, whole, d.rows())
	require.Equal(t, loads, d.warehouse.loads)

	d.do("resume", connection)
	d.work()
	d.assertInStep()
}

func TestSiteWarehouseFeedLoadsAtAChangedInterval(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	added := d.record(plain)
	d.settle()

	changed := d.do("change the interval", connection)
	assert.Equal(t, siteapi.SiteWarehouseFeedInterval30m, changed.Value.Interval)
	assert.WithinDuration(t, d.clock.Now().Add(30*time.Minute), time.Time(d.table(connection).NextLoadAt.Value), time.Minute)
	d.sweep(30 * time.Minute)

	assert.Contains(t, d.rows(), added.ID)
	soon := d.table(connection).NextLoadAt.Value
	assert.WithinDuration(t, d.clock.Now().Add(30*time.Minute), time.Time(soon), time.Minute)

	// test writes: a longer interval, which moves no load that was sooner
	_, err := d.owner.SiteWarehouseFeedsUpdate(t.Context(), &siteapi.SiteUpdateWarehouseFeedInput{Interval: siteapi.SiteWarehouseFeedInterval24h},
		siteapi.SiteWarehouseFeedsUpdateParams{WorkspaceID: d.initech, ConnectionID: connection})
	require.NoError(t, err)
	assert.Equal(t, soon, d.table(connection).NextLoadAt.Value)
}

func TestSiteWarehouseFeedTurnedOffLeavesTheTablesAndStartsOverInThem(t *testing.T) {
	d := newFeedDriver(t)
	doomed := d.record(plain)
	d.settle()
	connection := d.started()
	before, tables := d.rows(), d.database().Tables()

	assert.True(t, d.do("turn off", connection).Null)
	assert.True(t, d.feed(connection).Null)
	added := d.record(plain)
	d.deleteEvent(doomed.ID)
	d.erase(fixtures.ContactErasableID)
	d.nextLoad()
	assert.Equal(t, before, d.rows())
	assert.Equal(t, tables, d.database().Tables())
	for _, change := range feedChanges(d.owner, d.initech, connection) {
		assert.Contains(t, d.refused(change.name, connection), "not turned on", change.name)
	}

	turned, err := turnOnFeed(t, d.owner, d.initech, connection)
	require.NoError(t, err)
	assert.True(t, turned.Feed.Value.Loading)
	assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateFirst, d.table(connection).State)
	d.work()
	rows := d.rows()
	assert.Contains(t, rows, added.ID)
	assert.NotContains(t, rows, doomed.ID, "deleted here while the feed was off")
	assert.NotContains(t, lo.Values(rows), int64(fixtures.ContactErasableID), "erased here while the feed was off")
	d.assertInStep()
}

func TestSiteWarehouseFeedTurnedOffDuringALoadMovesNoPosition(t *testing.T) {
	d := newFeedDriver(t)
	connection := connectDatabase(t, d.owner, d.initech, feedDatabase)
	_, err := turnOnFeed(t, d.owner, d.initech, connection)
	require.NoError(t, err)

	out := d.loadDuring(func() { d.do("turn off", connection) })
	require.NoError(t, out.Err)
	d.work()
	assert.True(t, d.feed(connection).Null)

	_, err = turnOnFeed(t, d.owner, d.initech, connection)
	require.NoError(t, err)
	assert.True(t, d.table(connection).LastLoadedAt.Null)
	d.work()
	assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateFollowing, d.table(connection).State)
	d.assertInStep()
}

func TestSiteWarehouseFeedTurnedOffAndOnDuringALoadStartsOverAfterIt(t *testing.T) {
	d := newFeedDriver(t)
	connection := connectDatabase(t, d.owner, d.initech, feedDatabase)
	_, err := turnOnFeed(t, d.owner, d.initech, connection)
	require.NoError(t, err)

	out := d.loadDuring(func() {
		d.do("turn off", connection)
		_, err := turnOnFeed(t, d.owner, d.initech, connection)
		require.NoError(t, err)
	})
	require.NoError(t, out.Err)
	loads := d.warehouse.loads
	d.work()

	// The answer of the call before is not the new load's, which waits until that call can write no more.
	assert.Equal(t, loads, d.warehouse.loads)
	table := d.table(connection)
	assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateFirst, table.State)
	assert.True(t, table.LastLoadedAt.Null)

	d.erase(fixtures.ContactErasableID)
	d.settle()
	d.sweep(integrations.MaxCallDuration + 5*time.Minute)
	assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateFollowing, d.table(connection).State)
	assert.NotContains(t, lo.Values(d.rows()), int64(fixtures.ContactErasableID))
	d.assertInStep()
}

func TestSiteWarehouseFeedEndsWithItsConnection(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.record(plain)
	d.settle()
	d.do("load now", connection)

	out := d.loadDuring(func() {
		// test writes: a Connection deleted while its feed loads is the subject
		require.NoError(t, d.owner.SiteConnectionsDelete(t.Context(), siteapi.SiteConnectionsDeleteParams{WorkspaceID: d.initech, ConnectionID: connection}))
	})
	require.NoError(t, out.Err)
	assert.False(t, out.Yield)
	before, loads := d.rows(), d.warehouse.loads
	d.record(plain)
	d.nextLoad()

	assert.Equal(t, before, d.rows())
	assert.Equal(t, loads, d.warehouse.loads)
	_, err := d.owner.SiteWarehouseFeedsGet(t.Context(), siteapi.SiteWarehouseFeedsGetParams{WorkspaceID: d.initech, ConnectionID: connection})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteWarehouseFeedIsPausedWithItsConnection(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	added := d.record(plain)
	// test writes: a paused Connection is the subject
	_, err := d.owner.SiteConnectionsPause(t.Context(), siteapi.SiteConnectionsPauseParams{WorkspaceID: d.initech, ConnectionID: connection})
	require.NoError(t, err)

	d.nextLoad()
	require.NotContains(t, d.rows(), added.ID)
	assert.Equal(t, siteapi.SiteWarehouseFeedStatePaused, d.feed(connection).Value.State)
	for _, name := range []string{"load now", "resume"} {
		assert.Contains(t, d.refused(name, connection), "connection is paused", name)
	}

	// test writes: the Connection resumed, and its feed with it
	_, err = d.owner.SiteConnectionsResume(t.Context(), siteapi.SiteConnectionsResumeParams{WorkspaceID: d.initech, ConnectionID: connection})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteWarehouseFeedStateRunning, d.feed(connection).Value.State)
	d.sweep(0)
	assert.Contains(t, d.rows(), added.ID)
	d.assertInStep()
}

func TestSiteWarehouseFeedRefusesEveryChangeOfAMemberWhoOnlySeesIt(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	before := d.feed(connection)
	member := d.env.SiteActor(t, fixtures.InitechMemberMaxEmail)

	for _, change := range feedChanges(member, d.initech, connection) {
		_, err := change.make(t.Context())
		testhelper.SiteRefusal(t, err, http.StatusForbidden, change.name)
	}

	seen, err := member.SiteWarehouseFeedsGet(t.Context(), siteapi.SiteWarehouseFeedsGetParams{WorkspaceID: d.initech, ConnectionID: connection})
	require.NoError(t, err)
	assert.Equal(t, before, seen.Feed)
}

func TestSiteWarehouseFeedRecordsWhatWasChanged(t *testing.T) {
	d := newFeedDriver(t)
	connection := d.started()
	d.do("change the interval", connection)
	d.do("change the interval", connection)
	d.do("pause", connection)
	d.do("pause", connection)

	// Asked for again, each changed nothing.
	entries := d.env.AuditEntries(t, fixtures.InitechID, "warehouse_feed.update", "warehouse_feed.pause")
	diffs := lo.Map(entries, func(e *events.AuditEntry, _ int) map[string]any { return e.Diff })
	assert.Equal(t, []map[string]any{
		{"interval": map[string]any{"from": "3h", "to": "30m"}},
		{"state": map[string]any{"from": "running", "to": "paused"}},
	}, diffs)
}
