package site_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/analyticsremoval"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// A table that is loaded anew gets its history in a table beside the present one, which stays readable: every row
// (the state again), then the removals written meanwhile (closing), then the swap.

func TestSiteWarehouseFeedsStartOverLoadsEveryTableAnew(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	params := siteapi.SiteWarehouseFeedsStartOverParams(feedParams(fixtures.ConnectionFeedlabRestingID))

	started, err := faye.SiteWarehouseFeedsStartOver(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, started.Feed.Value.Loading)
	type state struct {
		name   siteapi.SiteWarehouseFeedTableName
		state  siteapi.SiteWarehouseFeedLoadState
		reason siteapi.SiteWarehouseFeedStartOverReason
		sent   siteapi.NilInt64
	}
	tables := lo.Map(started.Feed.Value.Tables, func(table siteapi.SiteWarehouseFeedTable, _ int) state {
		return state{table.Name, table.State, table.StartOverReason.Value, table.RowsSent}
	})
	const again, byHand = siteapi.SiteWarehouseFeedLoadStateAgain, siteapi.SiteWarehouseFeedStartOverReasonByHand
	assert.Equal(t, []state{
		{siteapi.SiteWarehouseFeedTableNameEvents, again, byHand, siteapi.NewNilInt64(0)},
		{siteapi.SiteWarehouseFeedTableNameContacts, again, byHand, siteapi.NewNilInt64(0)},
	}, tables)
	rows := env.feedTables(t, fixtures.WarehouseFeedFeedlabRestingID)
	stored := lo.Map(rows, func(row *ent.WarehouseFeedTable, _ int) string {
		return string(row.LoadState) + " " + string(lo.FromPtr(row.StartOverReason))
	})
	anew := string(warehousefeedstate.LoadAgain) + " " + string(warehousefeedstate.ByHand)
	assert.Equal(t, []string{anew, anew}, stored)
	queued := env.feedLoadsQueued(t)
	assert.ElementsMatch(t, []int64{
		fixtures.WarehouseFeedTableFeedlabRestingEventsID, fixtures.WarehouseFeedTableFeedlabRestingContactsID,
	}, queued)
	recorded := auditTargetIDs(env.AuditEntries(t, fixtures.FeedlabID, auditaction.WarehouseFeedStartOver))
	assert.Equal(t, []string{strconv.FormatInt(fixtures.WarehouseFeedFeedlabRestingID, 10)}, recorded, "the feed, not its Connection")
}

// The fixture's load anew has sent rows, and its run is under way.
func TestSiteWarehouseFeedsStartOverDuringALoadAnewCountsFromZero(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	params := siteapi.SiteWarehouseFeedsStartOverParams(feedParams(fixtures.ConnectionFeedlabFillingID))

	started, err := faye.SiteWarehouseFeedsStartOver(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilInt64(0), started.Feed.Value.Tables[0].RowsSent)
	runs := env.feedRuns(t, fixtures.ConnectionFeedlabFillingID)
	last := runs[len(runs)-1]
	assert.Equal(t, syncrun.Stopped, last.RunState)
}

func TestSiteWarehouseFeedsStartOverTriesAgainWhatStopped(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	params := siteapi.SiteWarehouseFeedsStartOverParams(feedParams(fixtures.ConnectionFeedlabStoppedID))

	started, err := faye.SiteWarehouseFeedsStartOver(t.Context(), params)

	require.NoError(t, err)
	table := started.Feed.Value.Tables[0]
	assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateAgain, table.State)
	assert.True(t, table.StoppedAt.Null)
	assert.True(t, table.Error.Null)
	assert.WithinDuration(t, env.FixturesNow(), time.Time(table.NextLoadAt.Value), time.Second)
	stored := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabStoppedEventsID)
	assert.Equal(t, warehousefeedstate.LoadAgain, stored.LoadState)
	assert.Nil(t, stored.StoppedAt)
	assert.Nil(t, stored.ErrorCode)
}

// A feed that stood still for longer than removals are kept lacks some of them, and a restored database has positions
// of its own. Reports show the state from before until the swap.
func TestWarehouseFeedLoadStartsOverWhereItCannotGoOn(t *testing.T) {
	const old = 77
	for name, tc := range map[string]struct {
		connection, table int64
		reason            warehousefeedstate.StartOverReason
	}{
		"after it stood still for too long": {
			fixtures.ConnectionFeedlabStaleID, fixtures.WarehouseFeedTableFeedlabStaleEventsID, warehousefeedstate.StoodStill,
		},
		"in a cluster that has counted past the position": {
			fixtures.ConnectionFeedlabMovedID, fixtures.WarehouseFeedTableFeedlabMovedEventsID, warehousefeedstate.DatabaseMoved,
		},
		"in a cluster that has counted less": {
			fixtures.ConnectionFeedlabMovedAheadID, fixtures.WarehouseFeedTableFeedlabMovedAheadEventsID, warehousefeedstate.DatabaseMoved,
		},
		"in a database restored to an earlier point": {
			fixtures.ConnectionFeedlabAheadID, fixtures.WarehouseFeedTableFeedlabAheadEventsID, warehousefeedstate.DatabaseMoved,
		},
		"as a Member asked": {
			fixtures.ConnectionFeedlabAskedID, fixtures.WarehouseFeedTableFeedlabAskedEventsID, warehousefeedstate.ByHand,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			env.gives(t, tc.connection, warehousefeedstate.Events, fedEvent(old, 0))
			before := env.feedTable(t, tc.table)

			out := env.load(t.Context(), tc.table)

			assert.Equal(t, jobrun.Outcome{Yield: true}, out)
			database := env.database(t, tc.connection)
			present, beside := lo.Keys(fedRows(database, "events")), lo.Keys(fedRows(database, "events__new"))
			assert.Equal(t, []int64{old}, present)
			assert.ElementsMatch(t, []int64{fixtures.EventFeedlabOldID, fixtures.EventFeedlabNewID, fixtures.EventFeedlabMovedID}, beside)
			table := env.feedTable(t, tc.table)
			assert.Equal(t, warehousefeedstate.LoadClosing, table.LoadState)
			assert.Equal(t, tc.reason, lo.FromPtr(table.StartOverReason))
			assert.Equal(t, before.LastLoadedAt, table.LastLoadedAt, "reports show the state from before")
		})
	}
}

// A removal is kept for thirty days, and a server that did not name its cluster before takes one sign of a move away
// and nothing else: the fixture knows no cluster.
func TestWarehouseFeedLoadGoesOnFromItsPositionAfterStandingStillForLess(t *testing.T) {
	env := newFeedEnv(t)
	env.gives(t, fixtures.ConnectionFeedlabRecentID, warehousefeedstate.Events, fedEvent(fixtures.EventFeedlabOldID, 0), fedEvent(feedlabGoneID, 0))

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabRecentEventsID)

	assert.Equal(t, jobrun.Outcome{}, out)
	rows := lo.Keys(fedRows(env.database(t, fixtures.ConnectionFeedlabRecentID), "events"))
	assert.ElementsMatch(t, []int64{fixtures.EventFeedlabOldID, fixtures.EventFeedlabNewID}, rows)
	table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabRecentEventsID)
	assert.Equal(t, warehousefeedstate.LoadFollowing, table.LoadState)
	cluster, err := postgres.Cluster(t.Context(), env.Unscoped)
	require.NoError(t, err)
	assert.Equal(t, cluster, table.Cluster, "the cluster is known from now on")
}

// The part before sent the rows up to 100. What is sent of the history goes on from there.
func TestWarehouseFeedLoadAnewGoesOnWithTheNextPart(t *testing.T) {
	env := newFeedEnv(t)
	env.fills(t, fixtures.ConnectionFeedlabFillingID, warehousefeedstate.Events, &v1.WarehouseReload{Name: feedReload, First: true},
		fedEvent(fixtures.EventFeedlabOldID, 0), fedEvent(feedlabGoneID, 0))

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabFillingEventsID)

	assert.Equal(t, jobrun.Outcome{Yield: true}, out)
	beside := lo.Keys(fedRows(env.database(t, fixtures.ConnectionFeedlabFillingID), "events__new"))
	assert.ElementsMatch(t, []int64{fixtures.EventFeedlabOldID, fixtures.EventFeedlabNewID, fixtures.EventFeedlabMovedID}, beside)
	state := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabFillingEventsID).LoadState
	assert.Equal(t, warehousefeedstate.LoadClosing, state)
	runs := env.feedRuns(t, fixtures.ConnectionFeedlabFillingID)
	assert.Equal(t, int64(3), runs[len(runs)-1].Processed, "one row before and two now")
}

// Nobody who was erased while the history went is swapped in.
func TestWarehouseFeedLoadAnewClosesWithTheRemovalsWrittenMeanwhile(t *testing.T) {
	env := newFeedEnv(t)
	env.fills(t, fixtures.ConnectionFeedlabClosingID, warehousefeedstate.Events, &v1.WarehouseReload{Name: feedReload, First: true},
		fedEvent(fixtures.EventFeedlabOldID, 0), fedEvent(feedlabGoneID, 0), fedEvent(feedlabOfAnErasedID, feedlabErasedContactID))

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabClosingEventsID)

	assert.Equal(t, jobrun.Outcome{Yield: true}, out)
	beside := lo.Keys(fedRows(env.database(t, fixtures.ConnectionFeedlabClosingID), "events__new"))
	assert.Equal(t, []int64{fixtures.EventFeedlabOldID}, beside)
	state := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabClosingEventsID).LoadState
	assert.Equal(t, warehousefeedstate.LoadSwapping, state)
}

// The swap puts the views over the new table, one that was dropped too, and leaves no table beside.
func TestWarehouseFeedLoadAnewEndsWithTheSwap(t *testing.T) {
	env := newFeedEnv(t)
	env.gives(t, fixtures.ConnectionFeedlabSwappingID, warehousefeedstate.Events, fedEvent(feedlabGoneID, 0))
	env.fills(t, fixtures.ConnectionFeedlabSwappingID, warehousefeedstate.Events,
		&v1.WarehouseReload{Name: feedReload, First: true, Last: true}, fedEvent(fixtures.EventFeedlabOldID, 0))

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabSwappingEventsID)

	assert.Equal(t, jobrun.Outcome{Yield: true}, out, "what was written since the load anew began is read once more")
	database := env.database(t, fixtures.ConnectionFeedlabSwappingID)
	rows := lo.Keys(fedRows(database, "events"))
	assert.Equal(t, []int64{fixtures.EventFeedlabOldID}, rows)
	made := database.Tables()
	assert.ElementsMatch(t, append(feedViewNames(), "events"), made)
	table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabSwappingEventsID)
	assert.Equal(t, warehousefeedstate.LoadFollowing, table.LoadState)
	assert.Nil(t, table.StartOverReason)
	assert.Empty(t, table.Reload)
	assert.Equal(t, uint64(100), table.LoadedXid, "the next call reads from where the load anew began")
}

func TestWarehouseFeedLoadAsksForASwapAgainWhoseAnswerWasLost(t *testing.T) {
	env := newFeedEnv(t)
	env.fills(t, fixtures.ConnectionFeedlabSwappingID, warehousefeedstate.Events,
		&v1.WarehouseReload{Name: feedReload, First: true, Last: true}, fedEvent(fixtures.EventFeedlabOldID, 0))
	env.database(t, fixtures.ConnectionFeedlabSwappingID).LoseAnswer("events")
	// test writes: the swap whose answer was lost and the one asked for after it are the rule together
	lost := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabSwappingEventsID)
	require.NoError(t, lost.Err)
	failed := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabSwappingEventsID).ErrorCode
	require.Equal(t, syncrun.ServiceUnavailable, lo.FromPtr(failed))
	env.clock.Advance(integrations.MaxCallDuration + 5*time.Minute)

	again := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabSwappingEventsID)

	require.NoError(t, again.Err)
	rows := lo.Keys(fedRows(env.database(t, fixtures.ConnectionFeedlabSwappingID), "events"))
	assert.Equal(t, []int64{fixtures.EventFeedlabOldID}, rows)
	table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabSwappingEventsID)
	assert.Equal(t, warehousefeedstate.LoadFollowing, table.LoadState)
	assert.Nil(t, table.ErrorCode)
	sent := lo.SumBy(env.feedRuns(t, fixtures.ConnectionFeedlabSwappingID), func(run *ent.ConnectionSyncRun) int64 { return run.Processed })
	assert.Equal(t, int64(0), sent, "the history is not sent once more")
}

// A table that is not full is never swapped in: the next call begins the load anew again, under another name.
func TestWarehouseFeedLoadAnewBeginsAgainWhenTheNewTableIsGone(t *testing.T) {
	for name, tc := range map[string]struct{ connection, table int64 }{
		"before the last part": {fixtures.ConnectionFeedlabClosingID, fixtures.WarehouseFeedTableFeedlabClosingEventsID},
		"before the swap":      {fixtures.ConnectionFeedlabSwappingID, fixtures.WarehouseFeedTableFeedlabSwappingEventsID},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			env.gives(t, tc.connection, warehousefeedstate.Events, fedEvent(fixtures.EventFeedlabOldID, 0))

			out := env.load(t.Context(), tc.table)

			assert.Equal(t, jobrun.Outcome{}, out)
			present := lo.Keys(fedRows(env.database(t, tc.connection), "events"))
			assert.Equal(t, []int64{fixtures.EventFeedlabOldID}, present)
			table := env.feedTable(t, tc.table)
			assert.Equal(t, syncrun.RequestRefused, lo.FromPtr(table.ErrorCode))
			assert.Nil(t, table.StoppedAt)
			assert.Empty(t, table.Reload)
			assert.WithinDuration(t, env.clock.Now().Add(5*time.Minute), table.NextLoadAt, time.Second)
		})
	}
}

// A load anew that itself stood still for longer than removals are kept lacks some of them.
func TestWarehouseFeedLoadAnewThatStoodStillBeginsAgain(t *testing.T) {
	env := newFeedEnv(t)
	env.fills(t, fixtures.ConnectionFeedlabStaleAnewID, warehousefeedstate.Events,
		&v1.WarehouseReload{Name: feedReload, First: true}, fedEvent(feedlabOfAnErasedID, feedlabErasedContactID))

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabStaleAnewEventsID)

	assert.Equal(t, jobrun.Outcome{Yield: true}, out)
	beside := lo.Keys(fedRows(env.database(t, fixtures.ConnectionFeedlabStaleAnewID), "events__new"))
	assert.ElementsMatch(t, []int64{fixtures.EventFeedlabOldID, fixtures.EventFeedlabNewID, fixtures.EventFeedlabMovedID}, beside)
	table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabStaleAnewEventsID)
	assert.Equal(t, warehousefeedstate.LoadClosing, table.LoadState)
	assert.Equal(t, warehousefeedstate.StoodStill, lo.FromPtr(table.StartOverReason))
}

// The passes of a load anew are the rule here: who is erased after the rows went is in no table once it is swapped in,
// and an Event committed behind the place the load had reached comes with the call after the swap.
func TestWarehouseFeedLoadAnewMissesNothingWrittenWhileItRuns(t *testing.T) {
	const table = fixtures.WarehouseFeedTableFeedlabAskedEventsID
	env := newFeedEnv(t, testhelper.Committed())
	env.gives(t, fixtures.ConnectionFeedlabAskedID, warehousefeedstate.Events, fedEvent(fixtures.EventFeedlabOldID, fixtures.ContactFeedlabTheoID))
	feedlab := scoped.New(env.DB, fixtures.FeedlabID)
	var late int64
	release := env.HoldOpen(t, feedlab, func(ts *scoped.Scoped) error {
		// test writes: an Event whose transaction the test holds open, which no row can be (a state no row can hold)
		e, err := ts.Event().Create().SetAction("page.viewed").Save(t.Context())
		late = lo.FromPtr(e).ID
		return err
	})
	database := env.database(t, fixtures.ConnectionFeedlabAskedID)

	// test writes: the calls of one load anew, and what is written between them, are the rule (earlier writes that are
	// part of the rule)
	rows := env.load(t.Context(), table)
	require.Equal(t, jobrun.Outcome{Yield: true}, rows)
	release()
	// test writes: the Erasure between two calls is part of the rule
	err := testhelper.Module[*contacterasure.UseCase](env.TestEnv).Erase(t.Context(), feedlab,
		contacterasure.Identifier{ContactID: fixtures.ContactFeedlabTheoID}, contacterasure.Requester{Kind: contactevents.RequestedByAPIToken, ID: 1})
	require.NoError(t, err)
	erasure, err := env.Unscoped.AnalyticsRemoval.Query().Where(analyticsremoval.SubjectID(fixtures.ContactFeedlabTheoID)).Only(t.Context())
	require.NoError(t, err)
	erased, err := feedlab.Event().Query().Where(event.Action(systemevent.ContactErased)).OnlyID(t.Context())
	require.NoError(t, err)
	env.pastHorizon(t, erasure.WrittenXid)
	removals := env.load(t.Context(), table)
	require.Equal(t, jobrun.Outcome{Yield: true}, removals)
	readable := fedColumn(database, "events", "contact_id")
	assert.Equal(t, map[int64]any{fixtures.EventFeedlabOldID: int64(fixtures.ContactFeedlabTheoID)}, readable, "the old table until the swap")
	swap := env.load(t.Context(), table)
	require.Equal(t, jobrun.Outcome{Yield: true}, swap)
	swapped := fedColumn(database, "events", "contact_id")
	assert.Equal(t, map[int64]any{fixtures.EventFeedlabNewID: int64(fixtures.ContactFeedlabNoraID), fixtures.EventFeedlabMovedID: nil}, swapped)
	after := env.load(t.Context(), table)

	assert.Equal(t, jobrun.Outcome{}, after)
	left := fedColumn(database, "events", "contact_id")
	assert.Equal(t, map[int64]any{
		fixtures.EventFeedlabNewID: int64(fixtures.ContactFeedlabNoraID), fixtures.EventFeedlabMovedID: nil, late: nil, erased: nil,
	}, left, "the Erasure is told without the person")
}
