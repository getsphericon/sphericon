package site_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	integrationwarehouse "github.com/getsphericon/integrations/warehouse"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionsyncrun"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/warehousefeed"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// Each test of a Warehouse feed starts from one feed of Feedlab (fixtures/warehouse_feeds.yml), named after its state,
// and asks for one thing, or runs the load of one table. A feed that follows has what was written at 100, and each
// table of Feedlab has something written at 200, which it lacks.

const (
	feedDatabase = "reports"
	feedInterval = 3 * time.Hour
	// feedReload is the load anew that the fixtures' feeds are in the middle of.
	feedReload = "lab-reload"
	// Of these only a removal is left in Feedlab: an Event, and a Contact who was erased, with an Event of theirs that
	// the customer's database may still hold.
	feedlabGoneID, feedlabOfAnErasedID, feedlabErasedContactID = 4202004, 4202006, 4202003
	// feedlabDatabases is how many Connections of Feedlab are databases.
	feedlabDatabases = 37
)

// warehouse is the server of databases in memory, with a load a test stops or does something in the middle of.
type warehouse struct {
	*integrationstest.Warehouse

	// stop, while set, is called once a load has written stopAfter rows, and ends it there.
	stop      context.CancelFunc
	stopAfter int
	// during, while set, is called once a load has arrived, before the database is asked.
	during func()
}

func (w *warehouse) Provider() integrations.Provider {
	provider := w.Warehouse.Provider()
	provider.WarehouseFeed = w
	return provider
}

func (w *warehouse) LoadWarehouseTable(ctx context.Context, target *v1.WarehouseTableTarget, removals integrations.WarehouseRemovalList, rows integrations.WarehouseRowList) (*v1.LoadWarehouseTableResponse, error) {
	if during := w.during; during != nil {
		w.during = nil
		during()
	}
	return w.Warehouse.LoadWarehouseTable(ctx, target, removals, w.stopping(rows))
}

func (w *warehouse) stopping(rows integrations.WarehouseRowList) integrations.WarehouseRowList {
	stop := w.stop
	w.stop = nil
	if stop == nil {
		return rows
	}
	return func(yield func(*v1.WarehouseRow, error) bool) {
		written := 0
		for row, err := range rows {
			if written == w.stopAfter {
				stop()
			}
			if !yield(row, err) {
				return
			}
			written++
		}
	}
}

// feedEnv is an Instance at the moment of its fixtures whose databases are in memory, empty at first.
type feedEnv struct {
	*testhelper.TestEnv

	clock     *testhelper.Clock
	warehouse *warehouse
}

func newFeedEnv(t *testing.T, options ...testhelper.Option) *feedEnv {
	t.Helper()
	return newFeedEnvOver(t, (*warehouse).Provider, options...)
}

// newFeedEnvOver is the same over the Provider made of its warehouse.
func newFeedEnvOver(t *testing.T, provider func(*warehouse) integrations.Provider, options ...testhelper.Option) *feedEnv {
	t.Helper()
	env := &feedEnv{clock: testhelper.NewClock(time.Now()), warehouse: &warehouse{Warehouse: &integrationstest.Warehouse{}}}
	env.TestEnv = testhelper.Setup(t, append([]testhelper.Option{
		testhelper.WithClock(env.clock.Now), testhelper.WithEmbeddedProvider(provider(env.warehouse)),
	}, options...)...)
	env.clock.Set(env.FixturesNow())
	return env
}

// load makes the call due for the table of a feed of Feedlab.
func (e *feedEnv) load(ctx context.Context, tableID int64) jobrun.Outcome {
	return e.loadOf(ctx, fixtures.FeedlabID, tableID)
}

func (e *feedEnv) loadOf(ctx context.Context, workspaceID, tableID int64) jobrun.Outcome {
	// test writes: the load is the operation under test
	return testhelper.Module[*warehousefeeds.Module](e.TestEnv).Load(ctx, scoped.New(e.DB, workspaceID), tableID)
}

// feedTable is what is stored of the table.
func (e *feedEnv) feedTable(t *testing.T, id int64) *ent.WarehouseFeedTable {
	t.Helper()
	row, err := e.Unscoped.WarehouseFeedTable.Get(t.Context(), id)
	require.NoError(t, err)
	return row
}

// feedTables are the stored tables of the feed of the Connection, in the order they were made.
func (e *feedEnv) feedTables(t *testing.T, feedID int64) []*ent.WarehouseFeedTable {
	t.Helper()
	rows, err := e.Unscoped.WarehouseFeedTable.Query().Where(warehousefeedtable.FeedID(feedID)).
		Order(ent.Asc(warehousefeedtable.FieldID)).All(t.Context())
	require.NoError(t, err)
	return rows
}

// tablesOn are the tables of the feed of the Connection.
func (e *feedEnv) tablesOn(t *testing.T, connectionID int64) []*ent.WarehouseFeedTable {
	t.Helper()
	rows, err := e.Unscoped.WarehouseFeedTable.Query().Where(warehousefeedtable.HasFeedWith(warehousefeed.ConnectionID(connectionID))).
		Order(ent.Asc(warehousefeedtable.FieldID)).All(t.Context())
	require.NoError(t, err)
	return rows
}

// database is the one of the Connection, whose name the fixtures store.
func (e *feedEnv) database(t *testing.T, connectionID int64) *integrationstest.WarehouseDatabase {
	t.Helper()
	row, err := e.Unscoped.Connection.Get(t.Context(), connectionID)
	require.NoError(t, err)
	return e.warehouse.Database(row.ProviderAccountID)
}

// gives has the database of the Connection hold a table with the rows, as a load of its feed left it.
func (e *feedEnv) gives(t *testing.T, connectionID int64, table warehousefeedstate.Table, rows ...*v1.WarehouseRow) {
	t.Helper()
	e.fills(t, connectionID, table, nil, rows...)
}

// fills is gives for a part of a load anew, which goes to the table beside.
func (e *feedEnv) fills(t *testing.T, connectionID int64, table warehousefeedstate.Table, part *v1.WarehouseReload, rows ...*v1.WarehouseRow) {
	t.Helper()
	e.fillsIn(t, connectionID, connectionID, table, part, rows...)
}

// fillsIn writes what the feed of the one Connection writes into the database of the other.
func (e *feedEnv) fillsIn(
	t *testing.T, databaseOf, connectionID int64, table warehousefeedstate.Table, part *v1.WarehouseReload, rows ...*v1.WarehouseRow,
) {
	t.Helper()
	account, err := e.Unscoped.Connection.Get(t.Context(), connectionID)
	require.NoError(t, err)
	target := e.database(t, databaseOf).Connection()
	target.Feed, err = testhelper.Module[*connections.Module](e.TestEnv).
		WarehouseFeedName(t.Context(), scoped.New(e.DB, account.WorkspaceID), connectionID)
	require.NoError(t, err)
	described, found := lo.Find(integrationwarehouse.Tables(), func(d *v1.WarehouseTable) bool { return d.GetName() == string(table) })
	require.True(t, found)
	target.Table, target.Reload = described, part
	response, err := e.warehouse.Warehouse.LoadWarehouseTable(t.Context(), target,
		func(func(*v1.WarehouseRemoval, error) bool) {},
		func(yield func(*v1.WarehouseRow, error) bool) {
			for _, row := range rows {
				if !yield(row, nil) {
					return
				}
			}
		})
	require.NoError(t, err)
	require.Nil(t, response.GetIssue())
}

// fedEvent is the row of an Event of the version 1 in the customer's database, of the Contact when it is not 0.
func fedEvent(id, contactID int64) *v1.WarehouseRow {
	event := &v1.WarehouseEvent{Id: id, Version: 1, Action: "page.viewed", OccurredAt: timestamppb.New(time.Unix(0, 0)), Properties: "{}"}
	if contactID != 0 {
		event.ContactId = &contactID
	}
	return &v1.WarehouseRow{Row: &v1.WarehouseRow_Event{Event: event}}
}

// fedRows are the rows of a table or a view of the customer's database by their id.
func fedRows(database *integrationstest.WarehouseDatabase, table string) map[int64]map[string]any {
	return lo.KeyBy(database.Rows(table), func(row map[string]any) int64 {
		id, _ := row["id"].(int64)
		return id
	})
}

// fedColumn is one column of those rows by their id.
func fedColumn(database *integrationstest.WarehouseDatabase, table, column string) map[int64]any {
	return lo.MapValues(fedRows(database, table), func(row map[string]any, _ int64) any { return row[column] })
}

// fedDocument is a JSON column of a row.
func fedDocument(row map[string]any, column string) string {
	document, _ := row[column].(json.RawMessage)
	return string(document)
}

// pastHorizon waits until what the transaction wrote is below the horizon, which is soon after its commit and not
// always at once (postgres.SafeHorizon).
func (e *feedEnv) pastHorizon(t *testing.T, written uint64) {
	t.Helper()
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		horizon, err := postgres.SafeHorizon(t.Context(), e.Unscoped)
		require.NoError(c, err)
		assert.Less(c, written, horizon)
	}, 10*time.Second, 10*time.Millisecond)
}

// feedRuns are the loads recorded of the Events of the Connection's feed, the oldest first.
func (e *feedEnv) feedRuns(t *testing.T, connectionID int64) []*ent.ConnectionSyncRun {
	t.Helper()
	rows, err := e.Unscoped.ConnectionSyncRun.Query().Where(
		connectionsyncrun.ConnectionID(connectionID), connectionsyncrun.KindEQ(syncrun.WarehouseFeed),
		connectionsyncrun.StreamID(string(warehousefeedstate.Events)),
	).Order(ent.Asc(connectionsyncrun.FieldID)).All(t.Context())
	require.NoError(t, err)
	return rows
}

// feedLoadsQueued are the tables that a load is queued for, once for each job that waits.
func (e *feedEnv) feedLoadsQueued(t *testing.T) []int64 {
	t.Helper()
	return lo.FilterMap(e.JobRowsOf(t, warehousefeeds.LoadArgs{}.Kind()), func(row *rivertype.JobRow, _ int) (int64, bool) {
		var args warehousefeeds.LoadArgs
		require.NoError(t, json.Unmarshal(row.EncodedArgs, &args))
		return args.TableID, row.State == rivertype.JobStateAvailable
	})
}

// sweepFeeds runs the sweep, without the loads it queues.
func (e *feedEnv) sweepFeeds(t *testing.T) {
	t.Helper()
	e.EnqueueJob(t, jobs.SweepWarehouseFeedsArgs{})
	e.PerformEnqueuedJobs(t, jobs.SweepWarehouseFeedsArgs{})
}

func feedParams(connectionID int64) siteapi.SiteWarehouseFeedsGetParams {
	return siteapi.SiteWarehouseFeedsGetParams{WorkspaceID: eid(fixtures.FeedlabID), ConnectionID: eid(connectionID)}
}

// feedTableNames are the tables of the feed as the page shows them, in its order.
func feedTableNames(feed siteapi.NilSiteWarehouseFeedSettings) []siteapi.SiteWarehouseFeedTableName {
	return lo.Map(feed.Value.Tables, func(table siteapi.SiteWarehouseFeedTable, _ int) siteapi.SiteWarehouseFeedTableName {
		return table.Name
	})
}

// connectDatabase connects the database of that name to the Workspace.
func connectDatabase(t *testing.T, client *siteapi.Client, workspace siteapi.EntityID, database string) siteapi.EntityID {
	t.Helper()
	// test writes: a walk of every audited change makes the Connection it changes
	account, err := client.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		ProviderID: integrationstest.WarehouseID, Name: "Reports",
		Authorization: siteapi.ConnectionSettings{"database": database, "password": "fixture-warehouse-password"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	return account.ID
}

// walkWarehouseFeed drives every audited change of a Warehouse feed of Acme.
func walkWarehouseFeed(t *testing.T, owner *siteapi.Client) {
	t.Helper()
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	connection := connectDatabase(t, owner, workspace, feedDatabase)
	// test writes: turning on is one of the audited changes
	_, err := owner.SiteWarehouseFeedsTurnOn(t.Context(), fakeTurnOnWarehouseFeedForm(),
		siteapi.SiteWarehouseFeedsTurnOnParams{WorkspaceID: workspace, ConnectionID: connection})
	require.NoError(t, err)
	for _, change := range feedChanges(owner, workspace, connection) {
		_, err := change.make(t.Context())
		require.NoError(t, err, change.name)
	}
}

func TestSiteWarehouseFeedsGetOfAConnectionWithoutOne(t *testing.T) {
	env := newFeedEnv(t)
	milo := env.SiteActor(t, fixtures.FeedlabMemberMiloEmail)
	params := feedParams(fixtures.ConnectionFeedlabBareID)

	got, err := milo.SiteWarehouseFeedsGet(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, got.Feed.Null, "it is off until a Member turns it on")
}

func TestSiteWarehouseFeedsGetTellsWhatTheFeedDoes(t *testing.T) {
	const running, paused = siteapi.SiteWarehouseFeedStateRunning, siteapi.SiteWarehouseFeedStatePaused
	for name, tc := range map[string]struct {
		connection int64
		state      siteapi.SiteWarehouseFeedState
		loading    bool
	}{
		"one that waits for its interval":     {fixtures.ConnectionFeedlabRestingID, running, false},
		"one whose load is due":               {fixtures.ConnectionFeedlabFollowingID, running, true},
		"one whose first load is due":         {fixtures.ConnectionFeedlabNewID, running, true},
		"one that waits to be loaded anew":    {fixtures.ConnectionFeedlabWaitingID, running, false},
		"one that failed and is tried later":  {fixtures.ConnectionFeedlabAwayID, running, false},
		"one whose load asked for is put off": {fixtures.ConnectionFeedlabPutOffID, running, true},
		"one that stopped":                    {fixtures.ConnectionFeedlabStoppedID, running, false},
		"a paused one whose load is due":      {fixtures.ConnectionFeedlabPausedID, paused, false},
		"one whose Connection is paused":      {fixtures.ConnectionFeedlabHeldID, paused, false},
		"one with a table of a later release": {fixtures.ConnectionFeedlabLaterID, running, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			milo := env.SiteActor(t, fixtures.FeedlabMemberMiloEmail)
			params := feedParams(tc.connection)

			got, err := milo.SiteWarehouseFeedsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.state, got.Feed.Value.State)
			assert.Equal(t, tc.loading, got.Feed.Value.Loading)
			assert.Equal(t, siteapi.SiteWarehouseFeedInterval3h, got.Feed.Value.Interval)
		})
	}
}

func TestSiteWarehouseFeedsGetTellsTheStateOfATable(t *testing.T) {
	const following, again = siteapi.SiteWarehouseFeedLoadStateFollowing, siteapi.SiteWarehouseFeedLoadStateAgain
	noReason, noError, noCount := siteapi.NilSiteWarehouseFeedStartOverReason{Null: true}, siteapi.NilSyncRunErrorCode{Null: true}, siteapi.NilInt64{Null: true}
	byHand := siteapi.NewNilSiteWarehouseFeedStartOverReason(siteapi.SiteWarehouseFeedStartOverReasonByHand)
	for name, tc := range map[string]struct {
		connection int64
		state      siteapi.SiteWarehouseFeedLoadState
		reason     siteapi.NilSiteWarehouseFeedStartOverReason
		failure    siteapi.NilSyncRunErrorCode
		// sent is how many rows of the whole history went so far: the runs of the fixtures since the last that ended.
		sent siteapi.NilInt64
	}{
		"one that follows":         {fixtures.ConnectionFeedlabRestingID, following, noReason, noError, noCount},
		"a new one":                {fixtures.ConnectionFeedlabNewID, siteapi.SiteWarehouseFeedLoadStateFirst, noReason, noError, siteapi.NewNilInt64(0)},
		"one to be loaded anew":    {fixtures.ConnectionFeedlabAskedID, again, byHand, noError, siteapi.NewNilInt64(0)},
		"one that is loaded anew":  {fixtures.ConnectionFeedlabFillingID, again, byHand, noError, siteapi.NewNilInt64(3)},
		"before the last removals": {fixtures.ConnectionFeedlabClosingID, again, byHand, noError, siteapi.NewNilInt64(0)},
		"before the swap":          {fixtures.ConnectionFeedlabSwappingID, again, byHand, noError, siteapi.NewNilInt64(0)},
		"one that failed": {
			fixtures.ConnectionFeedlabShakyID, following, noReason,
			siteapi.NewNilSyncRunErrorCode(siteapi.SyncRunErrorCodeServiceUnavailable), noCount,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
			params := feedParams(tc.connection)

			got, err := faye.SiteWarehouseFeedsGet(t.Context(), params)

			require.NoError(t, err)
			table := got.Feed.Value.Tables[0]
			assert.Equal(t, tc.state, table.State)
			assert.Equal(t, tc.reason, table.StartOverReason)
			assert.Equal(t, tc.failure, table.Error)
			assert.Equal(t, tc.sent, table.RowsSent)
			assert.True(t, table.StoppedAt.Null)
		})
	}
}

func TestSiteWarehouseFeedsGetTellsWhenATableIsLoaded(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	params := feedParams(fixtures.ConnectionFeedlabRestingID)

	got, err := faye.SiteWarehouseFeedsGet(t.Context(), params)

	require.NoError(t, err)
	names := feedTableNames(got.Feed)
	assert.Equal(t, []siteapi.SiteWarehouseFeedTableName{siteapi.SiteWarehouseFeedTableNameEvents, siteapi.SiteWarehouseFeedTableNameContacts}, names)
	table := got.Feed.Value.Tables[0]
	assert.WithinDuration(t, env.FixturesNow().Add(-time.Hour), time.Time(table.LastLoadedAt.Value), time.Second)
	assert.WithinDuration(t, env.FixturesNow().Add(2*time.Hour), time.Time(table.NextLoadAt.Value), time.Second)
}

func TestSiteWarehouseFeedsGetOfAFeedThatStopped(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	params := feedParams(fixtures.ConnectionFeedlabStoppedID)

	got, err := faye.SiteWarehouseFeedsGet(t.Context(), params)

	require.NoError(t, err)
	table := got.Feed.Value.Tables[0]
	assert.Equal(t, siteapi.SyncRunErrorCodeAuthorizationRejected, table.Error.Value)
	assert.WithinDuration(t, env.FixturesNow().Add(-time.Hour), time.Time(table.StoppedAt.Value), time.Second)
	assert.True(t, table.NextLoadAt.Null, "nothing is tried until someone acts")
}

// The page tells which table it does not load yet: one whose process was killed waits until nothing of its call can
// still run, an hour after the fixtures here.
func TestSiteWarehouseFeedsGetTellsOfACallThatIsNotAnswered(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	env.clock.Advance(50 * time.Minute)
	params := feedParams(fixtures.ConnectionFeedlabLeasedID)

	got, err := faye.SiteWarehouseFeedsGet(t.Context(), params)

	require.NoError(t, err)
	until := time.Time(got.Feed.Value.Tables[0].AwaitsAnswerUntil.Value)
	assert.WithinDuration(t, env.FixturesNow().Add(time.Hour), until, time.Second)
}

func TestSiteWarehouseFeedsGetTellsOfNoCallThatJustBegan(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	env.clock.Advance(44 * time.Minute)
	params := feedParams(fixtures.ConnectionFeedlabLeasedID)

	got, err := faye.SiteWarehouseFeedsGet(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, got.Feed.Value.Tables[0].AwaitsAnswerUntil.Null, "most calls are answered within a minute")
}

func TestSiteWarehouseFeedsTurnOnStartsWithTheWholeHistory(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	form := fakeTurnOnWarehouseFeedForm()
	params := siteapi.SiteWarehouseFeedsTurnOnParams(feedParams(fixtures.ConnectionFeedlabBareID))

	turnedOn, err := faye.SiteWarehouseFeedsTurnOn(t.Context(), form, params)

	require.NoError(t, err)
	feed := turnedOn.Feed.Value
	assert.Equal(t, siteapi.SiteWarehouseFeedStateRunning, feed.State)
	assert.Equal(t, siteapi.SiteWarehouseFeedInterval3h, feed.Interval)
	assert.True(t, feed.Loading)
	names := feedTableNames(turnedOn.Feed)
	assert.ElementsMatch(t, siteapi.SiteWarehouseFeedTableName("").AllValues(), names)
	states := lo.Uniq(lo.Map(feed.Tables, func(table siteapi.SiteWarehouseFeedTable, _ int) siteapi.SiteWarehouseFeedLoadState {
		return table.State
	}))
	assert.Equal(t, []siteapi.SiteWarehouseFeedLoadState{siteapi.SiteWarehouseFeedLoadStateFirst}, states)
	stored, err := env.Unscoped.WarehouseFeed.Query().Where(warehousefeed.ConnectionID(fixtures.ConnectionFeedlabBareID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.FeedlabID), stored.WorkspaceID)
	assert.Equal(t, warehousefeedstate.FeedRunning, stored.FeedState)
	assert.Equal(t, warehousefeedstate.Every3Hours, stored.LoadInterval)
	made := env.feedTables(t, stored.ID)
	madeNames := lo.Map(made, func(row *ent.WarehouseFeedTable, _ int) warehousefeedstate.Table { return row.TableName })
	assert.ElementsMatch(t, warehousefeedstate.Table("").Values(), lo.Map(madeNames, func(name warehousefeedstate.Table, _ int) string { return string(name) }))
	workspaces := lo.Uniq(lo.Map(made, func(row *ent.WarehouseFeedTable, _ int) int64 { return row.WorkspaceID }))
	assert.Equal(t, []int64{fixtures.FeedlabID}, workspaces)
	queued := env.feedLoadsQueued(t)
	ids := lo.Map(made, func(row *ent.WarehouseFeedTable, _ int) int64 { return row.ID })
	assert.ElementsMatch(t, ids, queued, "the load of each table")
}

// The tables that stand in the database keep their rows, so the removals written while the feed was off go first.
func TestSiteWarehouseFeedsTurnOnAgainGoesOnWithTheRemovals(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	form := fakeTurnOnWarehouseFeedForm()
	form.Interval = siteapi.SiteWarehouseFeedInterval30m
	params := siteapi.SiteWarehouseFeedsTurnOnParams(feedParams(fixtures.ConnectionFeedlabOffID))

	turnedOn, err := faye.SiteWarehouseFeedsTurnOn(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, turnedOn.Feed.Value.Loading)
	table := turnedOn.Feed.Value.Tables[0]
	assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateFirst, table.State)
	assert.True(t, table.LastLoadedAt.Null)
	stored := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabOffEventsID)
	assert.Equal(t, []uint64{0, 100}, []uint64{stored.LoadedXid, stored.RemovedXid}, "every row, and the removals since")
	feed, err := env.Unscoped.WarehouseFeed.Get(t.Context(), fixtures.WarehouseFeedFeedlabOffID)
	require.NoError(t, err)
	assert.Equal(t, warehousefeedstate.FeedRunning, feed.FeedState)
	assert.Equal(t, warehousefeedstate.Every30Minutes, feed.LoadInterval)
}

// What the feed cannot go on with is loaded anew: a load anew that was under way, whose present table took no removal
// since it began, and a table without the columns that this release added.
func TestSiteWarehouseFeedsTurnOnAgainLoadsAnew(t *testing.T) {
	const stoodStill = warehousefeedstate.StoodStill
	for name, tc := range map[string]struct {
		connection, table int64
		reason            warehousefeedstate.StartOverReason
	}{
		"turned off during a load anew": {fixtures.ConnectionFeedlabOffAnewID, fixtures.WarehouseFeedTableFeedlabOffAnewEventsID, stoodStill},
		"turned off before the last removals": {
			fixtures.ConnectionFeedlabOffAnewID, fixtures.WarehouseFeedTableFeedlabOffAnewOrdersID, stoodStill,
		},
		"turned off before the swap": {fixtures.ConnectionFeedlabOffAnewID, fixtures.WarehouseFeedTableFeedlabOffAnewTagsID, stoodStill},
		"without the new columns": {
			fixtures.ConnectionFeedlabOffBehindID, fixtures.WarehouseFeedTableFeedlabOffBehindContactsID, warehousefeedstate.ColumnsGained,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
			form := fakeTurnOnWarehouseFeedForm()
			params := siteapi.SiteWarehouseFeedsTurnOnParams(feedParams(tc.connection))

			_, err := faye.SiteWarehouseFeedsTurnOn(t.Context(), form, params)

			require.NoError(t, err)
			stored := env.feedTable(t, tc.table)
			assert.Equal(t, warehousefeedstate.LoadAgain, stored.LoadState)
			assert.Equal(t, tc.reason, lo.FromPtr(stored.StartOverReason))
			assert.Empty(t, stored.Reload, "the next call begins it again")
		})
	}
}

func TestSiteWarehouseFeedsTurnOnRefusesAFeedThatIsOn(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	form := fakeTurnOnWarehouseFeedForm()
	form.Interval = siteapi.SiteWarehouseFeedInterval30m
	params := siteapi.SiteWarehouseFeedsTurnOnParams(feedParams(fixtures.ConnectionFeedlabRestingID))

	_, err := faye.SiteWarehouseFeedsTurnOn(t.Context(), form, params)

	refusal := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusConflict))
	assert.Equal(t, "The feed is already turned on in this connection", refusal)
	feed, err := env.Unscoped.WarehouseFeed.Get(t.Context(), fixtures.WarehouseFeedFeedlabRestingID)
	require.NoError(t, err)
	assert.Equal(t, warehousefeedstate.Every3Hours, feed.LoadInterval)
}

// A table that the feed of another Connection made in the same database is somebody else's too.
func TestSiteWarehouseFeedsTurnOnRefusesADatabaseWithTheFeedOfAnotherConnection(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	env.fillsIn(t, fixtures.ConnectionFeedlabBareID, fixtures.ConnectionFeedlabRestingID, warehousefeedstate.Events, nil)
	form := fakeTurnOnWarehouseFeedForm()
	params := siteapi.SiteWarehouseFeedsTurnOnParams(feedParams(fixtures.ConnectionFeedlabBareID))

	_, err := faye.SiteWarehouseFeedsTurnOn(t.Context(), form, params)

	refusal := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusConflict))
	assert.Contains(t, refusal, "tables with these names: events. This feed did not create them")
	feeds, err := env.Unscoped.WarehouseFeed.Query().Where(warehousefeed.ConnectionID(fixtures.ConnectionFeedlabBareID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, feeds)
}

// A table that somebody else made is left alone.
func TestSiteWarehouseFeedsTurnOnRefusesADatabaseWithTablesOfSomebodyElses(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	env.database(t, fixtures.ConnectionFeedlabBareID).MakeTable("events")
	form := fakeTurnOnWarehouseFeedForm()
	params := siteapi.SiteWarehouseFeedsTurnOnParams(feedParams(fixtures.ConnectionFeedlabBareID))

	_, err := faye.SiteWarehouseFeedsTurnOn(t.Context(), form, params)

	refusal := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusConflict))
	assert.Contains(t, refusal, "tables with these names: events. This feed did not create them")
	feeds, err := env.Unscoped.WarehouseFeed.Query().Where(warehousefeed.ConnectionID(fixtures.ConnectionFeedlabBareID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, feeds)
}

func TestSiteWarehouseFeedsTurnOnIsRefusedToAMember(t *testing.T) {
	env := newFeedEnv(t)
	milo := env.SiteActor(t, fixtures.FeedlabMemberMiloEmail)
	form := fakeTurnOnWarehouseFeedForm()
	params := siteapi.SiteWarehouseFeedsTurnOnParams(feedParams(fixtures.ConnectionFeedlabBareID))

	_, err := milo.SiteWarehouseFeedsTurnOn(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	feeds, err := env.Unscoped.WarehouseFeed.Query().Where(warehousefeed.ConnectionID(fixtures.ConnectionFeedlabBareID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, feeds)
}

func TestWarehouseFeedLoadSendsTheWholeHistoryFirst(t *testing.T) {
	env := newFeedEnv(t)

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabNewEventsID)

	assert.Equal(t, jobrun.Outcome{Yield: true}, out, "what was written while the history went is taken by a call after it")
	sent := fedColumn(env.database(t, fixtures.ConnectionFeedlabNewID), "events", "contact_id")
	assert.Equal(t, map[int64]any{
		fixtures.EventFeedlabOldID: int64(fixtures.ContactFeedlabTheoID), fixtures.EventFeedlabNewID: int64(fixtures.ContactFeedlabNoraID),
		fixtures.EventFeedlabMovedID: nil,
	}, sent, "without the Event of a captured message, which reached nobody")
	table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabNewEventsID)
	assert.Equal(t, warehousefeedstate.LoadFollowing, table.LoadState)
	assert.Nil(t, table.ErrorCode)
	assert.WithinDuration(t, env.clock.Now(), lo.FromPtr(table.LastLoadedAt), time.Second)
	assert.WithinDuration(t, env.clock.Now(), table.NextLoadAt, time.Second)
}

// A row that came with a dump of another cluster has a stamp that this one has yet to count to: it goes with the
// lowest version, so that a change made here beats it.
func TestWarehouseFeedLoadSendsARowOfAnotherClusterWithTheLowestVersion(t *testing.T) {
	env := newFeedEnv(t)

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabNewEventsID)

	require.NoError(t, out.Err)
	versions := fedColumn(env.database(t, fixtures.ConnectionFeedlabNewID), "events", "version")
	assert.Equal(t, map[int64]any{
		fixtures.EventFeedlabOldID: int64(100), fixtures.EventFeedlabNewID: int64(200), fixtures.EventFeedlabMovedID: int64(0),
	}, versions)
}

func TestWarehouseFeedLoadSendsAnEventWithoutTheAddressesOfItsPerson(t *testing.T) {
	env := newFeedEnv(t)

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabNewEventsID)

	require.NoError(t, out.Err)
	rows := fedRows(env.database(t, fixtures.ConnectionFeedlabNewID), "events")
	sent := rows[fixtures.EventFeedlabNewID]
	// A number that a float64 does not hold goes as it was sent.
	assert.Equal(t, map[string]any{
		"id": int64(fixtures.EventFeedlabNewID), "version": int64(200), "action": "page.viewed",
		"occurred_at": time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC), "contact_id": int64(fixtures.ContactFeedlabNoraID),
		"broadcast_id": nil, "automation_id": nil, "channel": nil, "machine": true,
		"properties": json.RawMessage(`{"external_ref":9007199254740993,"plan":"gold"}`),
	}, sent)
	none := fedDocument(rows[fixtures.EventFeedlabOldID], "properties")
	assert.Equal(t, `{}`, none)
}

// The database holds an Event that was deleted since and one of a Contact who was erased since, and lacks one.
func TestWarehouseFeedLoadFollowsTheChanges(t *testing.T) {
	env := newFeedEnv(t)
	env.gives(t, fixtures.ConnectionFeedlabFollowingID, warehousefeedstate.Events,
		fedEvent(fixtures.EventFeedlabOldID, 0), fedEvent(feedlabGoneID, 0), fedEvent(feedlabOfAnErasedID, feedlabErasedContactID))

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabFollowingEventsID)

	assert.Equal(t, jobrun.Outcome{}, out)
	left := fedColumn(env.database(t, fixtures.ConnectionFeedlabFollowingID), "events", "contact_id")
	assert.Equal(t, map[int64]any{fixtures.EventFeedlabOldID: nil, fixtures.EventFeedlabNewID: int64(fixtures.ContactFeedlabNoraID)}, left)
	table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabFollowingEventsID)
	assert.Equal(t, warehousefeedstate.LoadFollowing, table.LoadState)
	assert.WithinDuration(t, env.clock.Now(), lo.FromPtr(table.LastLoadedAt), time.Second)
	assert.WithinDuration(t, env.clock.Now().Add(feedInterval), table.NextLoadAt, time.Second)
	runs := env.feedRuns(t, fixtures.ConnectionFeedlabFollowingID)
	assert.Equal(t, []int64{1}, lo.Map(runs, func(run *ent.ConnectionSyncRun, _ int) int64 { return run.Processed }), "only the Event added is sent")
}

// Turned on again, the feed finds its tables as it left them: what was deleted and who was erased meanwhile leave them,
// and every row goes once more.
func TestWarehouseFeedLoadOfAFeedTurnedOnAgainTakesAwayWhatIsGone(t *testing.T) {
	env := newFeedEnv(t)
	env.gives(t, fixtures.ConnectionFeedlabBackID, warehousefeedstate.Events,
		fedEvent(feedlabGoneID, 0), fedEvent(feedlabOfAnErasedID, feedlabErasedContactID))

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabBackEventsID)

	require.NoError(t, out.Err)
	left := fedColumn(env.database(t, fixtures.ConnectionFeedlabBackID), "events", "contact_id")
	assert.Equal(t, map[int64]any{
		fixtures.EventFeedlabOldID: int64(fixtures.ContactFeedlabTheoID), fixtures.EventFeedlabNewID: int64(fixtures.ContactFeedlabNoraID),
		fixtures.EventFeedlabMovedID: nil,
	}, left)
	state := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabBackEventsID).LoadState
	assert.Equal(t, warehousefeedstate.LoadFollowing, state)
}

func TestWarehouseFeedLoadDoesNothingWhereNoneIsToBeMade(t *testing.T) {
	// The table that stopped has its next try ahead of it, so the clock goes past that: the stop alone holds it back.
	for name, tc := range map[string]struct {
		workspace, connection, table int64
		later                        time.Duration
	}{
		"before the interval has passed":   {workspace: fixtures.FeedlabID, connection: fixtures.ConnectionFeedlabRestingID, table: fixtures.WarehouseFeedTableFeedlabRestingEventsID},
		"of a paused feed":                 {workspace: fixtures.FeedlabID, connection: fixtures.ConnectionFeedlabPausedID, table: fixtures.WarehouseFeedTableFeedlabPausedEventsID},
		"of a paused Connection":           {workspace: fixtures.FeedlabID, connection: fixtures.ConnectionFeedlabHeldID, table: fixtures.WarehouseFeedTableFeedlabHeldEventsID},
		"of refused credentials":           {workspace: fixtures.FeedlabID, connection: fixtures.ConnectionFeedlabRefusedID, table: fixtures.WarehouseFeedTableFeedlabRefusedEventsID},
		"of a feed that is off":            {workspace: fixtures.FeedlabID, connection: fixtures.ConnectionFeedlabOffID, table: fixtures.WarehouseFeedTableFeedlabOffEventsID},
		"of a table that stopped":          {workspace: fixtures.FeedlabID, connection: fixtures.ConnectionFeedlabStoppedID, table: fixtures.WarehouseFeedTableFeedlabStoppedEventsID, later: 3 * time.Hour},
		"beside a call that may still run": {workspace: fixtures.FeedlabID, connection: fixtures.ConnectionFeedlabLeasedID, table: fixtures.WarehouseFeedTableFeedlabLeasedEventsID},
		"with columns of a later release":  {workspace: fixtures.FeedlabID, connection: fixtures.ConnectionFeedlabLaterID, table: fixtures.WarehouseFeedTableFeedlabLaterContactsID},
		"of a table of a later release":    {workspace: fixtures.FeedlabID, connection: fixtures.ConnectionFeedlabLaterID, table: fixtures.WarehouseFeedTableFeedlabLaterTableOfALaterReleaseID},
		"of a Workspace that was deleted":  {workspace: fixtures.FeedgoneID, connection: fixtures.ConnectionFeedgoneDueID, table: fixtures.WarehouseFeedTableFeedgoneDueEventsID},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			env.clock.Advance(tc.later)
			before := env.feedTable(t, tc.table).String()

			out := env.loadOf(t.Context(), tc.workspace, tc.table)

			assert.Equal(t, jobrun.Outcome{}, out)
			made := env.database(t, tc.connection).Tables()
			assert.Empty(t, made, "nothing was sent")
			after := env.feedTable(t, tc.table).String()
			assert.Equal(t, before, after)
		})
	}
}

// A suspended Workspace sends no message, and its reports go on.
func TestWarehouseFeedLoadOfASuspendedWorkspaceGoesOn(t *testing.T) {
	env := newFeedEnv(t)
	env.gives(t, fixtures.ConnectionFeedstopDueID, warehousefeedstate.Events)

	out := env.loadOf(t.Context(), fixtures.FeedstopID, fixtures.WarehouseFeedTableFeedstopDueEventsID)

	require.NoError(t, out.Err)
	table := env.feedTable(t, fixtures.WarehouseFeedTableFeedstopDueEventsID)
	assert.WithinDuration(t, env.clock.Now(), lo.FromPtr(table.LastLoadedAt), time.Second)
}

func TestSweepWarehouseFeedsQueuesTheTablesThatAreDue(t *testing.T) {
	env := newFeedEnv(t)

	env.sweepFeeds(t)

	queued := env.feedLoadsQueued(t)
	tables, err := env.Unscoped.WarehouseFeedTable.Query().Where(
		warehousefeedtable.IDIn(queued...), warehousefeedtable.TableNameEQ(warehousefeedstate.Events),
		warehousefeedtable.WorkspaceIDIn(fixtures.FeedlabID, fixtures.FeedstopID, fixtures.FeedgoneID),
	).IDs(t.Context())
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{
		fixtures.WarehouseFeedTableFeedlabNewEventsID, fixtures.WarehouseFeedTableFeedlabFollowingEventsID,
		fixtures.WarehouseFeedTableFeedlabShakyEventsID, fixtures.WarehouseFeedTableFeedlabBackEventsID,
		fixtures.WarehouseFeedTableFeedlabAskedEventsID, fixtures.WarehouseFeedTableFeedlabFillingEventsID,
		fixtures.WarehouseFeedTableFeedlabClosingEventsID, fixtures.WarehouseFeedTableFeedlabSwappingEventsID,
		fixtures.WarehouseFeedTableFeedlabStaleEventsID, fixtures.WarehouseFeedTableFeedlabStaleAnewEventsID,
		fixtures.WarehouseFeedTableFeedlabRecentEventsID, fixtures.WarehouseFeedTableFeedlabMovedEventsID,
		fixtures.WarehouseFeedTableFeedlabAheadEventsID, fixtures.WarehouseFeedTableFeedlabMovedAheadEventsID,
		fixtures.WarehouseFeedTableFeedlabLostEventsID, fixtures.WarehouseFeedTableFeedlabPartEventsID,
		fixtures.WarehouseFeedTableFeedlabDroppedEventsID, fixtures.WarehouseFeedTableFeedlabKeyedEventsID,
		fixtures.WarehouseFeedTableFeedlabExtraEventsID, fixtures.WarehouseFeedTableFeedlabWaitingAskedEventsID,
		fixtures.WarehouseFeedTableFeedstopDueEventsID,
	}, tables)
}

func TestWarehouseFeedLoadDoesNotMissAnEventCommittedLate(t *testing.T) {
	env := newFeedEnv(t, testhelper.Committed())
	env.gives(t, fixtures.ConnectionFeedlabFollowingID, warehousefeedstate.Events)
	feedlab := scoped.New(env.DB, fixtures.FeedlabID)
	var late int64
	release := env.HoldOpen(t, feedlab, func(ts *scoped.Scoped) error {
		// test writes: an Event whose transaction the test holds open, which no row can be (a state no row can hold)
		e, err := ts.Event().Create().SetAction("page.viewed").Save(t.Context())
		late = lo.FromPtr(e).ID
		return err
	})
	// test writes: an Event written after it, and committed before it, is part of the rule
	after, err := feedlab.Event().Create().SetAction("page.viewed").Save(t.Context())
	require.NoError(t, err)

	// test writes: both loads are the rule: the first passes neither Event, and the second takes both
	first := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabFollowingEventsID)
	require.NoError(t, first.Err)
	passed := lo.Keys(fedRows(env.database(t, fixtures.ConnectionFeedlabFollowingID), "events"))
	assert.Equal(t, []int64{fixtures.EventFeedlabNewID}, passed, "the one written after it is held back with it")
	release()
	env.pastHorizon(t, after.WrittenXid)
	env.clock.Advance(feedInterval)
	second := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabFollowingEventsID)

	require.NoError(t, second.Err)
	taken := lo.Keys(fedRows(env.database(t, fixtures.ConnectionFeedlabFollowingID), "events"))
	assert.ElementsMatch(t, []int64{fixtures.EventFeedlabNewID, late, after.ID}, taken)
}

// What was sent may still run in the database, so the table stays held until the deadline of the call.
func TestWarehouseFeedLoadThatIsStoppedInTheMiddleMovesNothing(t *testing.T) {
	env := newFeedEnv(t)
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	env.warehouse.stop, env.warehouse.stopAfter = stop, 1
	before := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabNewEventsID)

	out := env.load(ctx, fixtures.WarehouseFeedTableFeedlabNewEventsID)

	require.ErrorIs(t, out.Err, context.Canceled)
	written := lo.Keys(fedRows(env.database(t, fixtures.ConnectionFeedlabNewID), "events"))
	assert.Equal(t, []int64{fixtures.EventFeedlabOldID}, written)
	table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabNewEventsID)
	assert.Equal(t, []uint64{before.LoadedXid, before.RemovedXid}, []uint64{table.LoadedXid, table.RemovedXid})
	assert.True(t, lo.FromPtr(table.LeaseEndsAt).After(env.clock.Now().Add(integrations.MaxCallDuration)))
}

// The call that made the table may have been the one that was lost, so the next one takes it as it finds it.
func TestWarehouseFeedLoadAfterALostFirstAnswerSendsTheHistoryOnce(t *testing.T) {
	for name, meanwhile := range map[string]func(t *testing.T, env *feedEnv){
		"the table stands": func(t *testing.T, env *feedEnv) {
			t.Helper()
			env.gives(t, fixtures.ConnectionFeedlabLostID, warehousefeedstate.Events, fedEvent(fixtures.EventFeedlabOldID, 0))
		},
		"there is no table": func(*testing.T, *feedEnv) {},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			meanwhile(t, env)

			out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabLostEventsID)

			assert.Equal(t, jobrun.Outcome{Yield: true}, out)
			rows := lo.Keys(fedRows(env.database(t, fixtures.ConnectionFeedlabLostID), "events"))
			assert.ElementsMatch(t, []int64{fixtures.EventFeedlabOldID, fixtures.EventFeedlabNewID, fixtures.EventFeedlabMovedID}, rows)
			runs := env.feedRuns(t, fixtures.ConnectionFeedlabLostID)
			assert.Equal(t, []int64{3}, lo.Map(runs, func(run *ent.ConnectionSyncRun, _ int) int64 { return run.Processed }))
		})
	}
}

func TestSiteDataSourcesListCountsTheWarehouseFeeds(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	params := siteapi.SiteDataSourcesListParams{WorkspaceID: eid(fixtures.FeedlabID)}

	services, err := faye.SiteDataSourcesList(t.Context(), params)

	require.NoError(t, err)
	warehouses, found := lo.Find(services, func(s siteapi.SiteDataSourceSummary) bool { return s.ProviderID == integrationstest.WarehouseID })
	require.True(t, found)
	assert.Equal(t, []siteapi.ServiceUse{siteapi.ServiceUseWarehouseFeed}, warehouses.Uses)
	assert.Equal(t, int32(feedlabDatabases), warehouses.ConnectionCount)
	// The feed that stopped, the one that fails for hours, and the Connection whose credentials were refused.
	assert.Equal(t, int32(3), warehouses.AttentionCount)
	assert.WithinDuration(t, env.FixturesNow().Add(-time.Hour), time.Time(warehouses.LastActivityAt.Value), time.Second)
}
