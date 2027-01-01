package site_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// feedChange is a change a Member makes to a feed that is turned on.
type feedChange struct {
	name string
	make func(ctx context.Context) (*siteapi.SiteWarehouseFeed, error)
}

// feedChanges are all of them, in an order a running feed takes.
func feedChanges(client *siteapi.Client, workspace, connection siteapi.EntityID) []feedChange {
	params := siteapi.SiteWarehouseFeedsGetParams{WorkspaceID: workspace, ConnectionID: connection}
	return []feedChange{
		{"load now", func(ctx context.Context) (*siteapi.SiteWarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test
			return client.SiteWarehouseFeedsLoad(ctx, siteapi.SiteWarehouseFeedsLoadParams(params))
		}},
		{"change the interval", func(ctx context.Context) (*siteapi.SiteWarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test
			return client.SiteWarehouseFeedsUpdate(ctx, fakeUpdateWarehouseFeedForm(), siteapi.SiteWarehouseFeedsUpdateParams(params))
		}},
		{"start over", func(ctx context.Context) (*siteapi.SiteWarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test
			return client.SiteWarehouseFeedsStartOver(ctx, siteapi.SiteWarehouseFeedsStartOverParams(params))
		}},
		{"pause", func(ctx context.Context) (*siteapi.SiteWarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test
			return client.SiteWarehouseFeedsPause(ctx, siteapi.SiteWarehouseFeedsPauseParams(params))
		}},
		{"resume", func(ctx context.Context) (*siteapi.SiteWarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test
			return client.SiteWarehouseFeedsResume(ctx, siteapi.SiteWarehouseFeedsResumeParams(params))
		}},
		{"turn off", func(ctx context.Context) (*siteapi.SiteWarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test
			return client.SiteWarehouseFeedsTurnOff(ctx, siteapi.SiteWarehouseFeedsTurnOffParams(params))
		}},
	}
}

// change makes the change of that name to a feed of Feedlab.
func (e *feedEnv) change(t *testing.T, client *siteapi.Client, name string, connectionID int64) (*siteapi.SiteWarehouseFeed, error) {
	t.Helper()
	found, ok := lo.Find(feedChanges(client, eid(fixtures.FeedlabID), eid(connectionID)), func(c feedChange) bool { return c.name == name })
	require.True(t, ok, name)
	return found.make(t.Context())
}

// feedAudit is what the Audit log says of the changes of Feedlab's feeds.
func (e *feedEnv) feedAudit(t *testing.T, actions ...auditaction.Action) []map[string]any {
	t.Helper()
	return lo.Map(e.AuditEntries(t, fixtures.FeedlabID, actions...), func(entry *events.AuditEntry, _ int) map[string]any { return entry.Diff })
}

func TestSiteWarehouseFeedsLoadComesBesideTheInterval(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	params := siteapi.SiteWarehouseFeedsLoadParams(feedParams(fixtures.ConnectionFeedlabRestingID))

	asked, err := faye.SiteWarehouseFeedsLoad(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, asked.Feed.Value.Loading)
	next := time.Time(asked.Feed.Value.Tables[0].NextLoadAt.Value)
	assert.WithinDuration(t, env.FixturesNow().Add(2*time.Hour), next, time.Second, "the load of the interval stays when it was")
	tables := env.feedTables(t, fixtures.WarehouseFeedFeedlabRestingID)
	stamped := lo.Map(tables, func(row *ent.WarehouseFeedTable, _ int) bool { return row.ExtraLoadAt != nil })
	assert.Equal(t, []bool{true, true}, stamped)
	queued := env.feedLoadsQueued(t)
	assert.ElementsMatch(t, []int64{
		fixtures.WarehouseFeedTableFeedlabRestingEventsID, fixtures.WarehouseFeedTableFeedlabRestingContactsID,
	}, queued)
}

// One that failed is loaded before its next try, and one that waits for the interval after its table was dropped too.
func TestSiteWarehouseFeedsLoadBringsTheNextLoadToNow(t *testing.T) {
	for name, tc := range map[string]struct{ connection, table int64 }{
		"one that failed":             {fixtures.ConnectionFeedlabAwayID, fixtures.WarehouseFeedTableFeedlabAwayEventsID},
		"one whose table was dropped": {fixtures.ConnectionFeedlabWaitingID, fixtures.WarehouseFeedTableFeedlabWaitingEventsID},
		"one with a call under way":   {fixtures.ConnectionFeedlabLeasedID, fixtures.WarehouseFeedTableFeedlabLeasedEventsID},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
			params := siteapi.SiteWarehouseFeedsLoadParams(feedParams(tc.connection))

			asked, err := faye.SiteWarehouseFeedsLoad(t.Context(), params)

			require.NoError(t, err)
			assert.True(t, asked.Feed.Value.Loading)
			extra := env.feedTable(t, tc.table).ExtraLoadAt
			assert.WithinDuration(t, env.clock.Now(), lo.FromPtr(extra), time.Second)
		})
	}
}

func TestSiteWarehouseFeedIsLoadedOnlyWhileItsConnectionTakesCalls(t *testing.T) {
	const (
		paused     = "The feed is paused: resume it first"
		connection = "The connection is paused: resume it first"
		held       = "The connection cannot be used now: test it and correct its settings first"
	)
	for name, tc := range map[string]struct {
		change     string
		connection int64
		want       string
	}{
		"load a paused feed":                     {"load now", fixtures.ConnectionFeedlabPausedID, paused},
		"start a paused feed over":               {"start over", fixtures.ConnectionFeedlabPausedID, paused},
		"load the feed of a paused Connection":   {"load now", fixtures.ConnectionFeedlabHeldID, connection},
		"resume the feed of a paused Connection": {"resume", fixtures.ConnectionFeedlabHeldID, connection},
		"load with refused credentials":          {"load now", fixtures.ConnectionFeedlabRefusedID, held},
		"start over with refused credentials":    {"start over", fixtures.ConnectionFeedlabRefusedID, held},
		"load a feed whose every table is stopped": {
			"load now", fixtures.ConnectionFeedlabStoppedID,
			"Every table of the feed has stopped. Fix the cause, then save this connection's credentials again",
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
			before := lo.Map(env.tablesOn(t, tc.connection), feedTableText)

			_, err := env.change(t, faye, tc.change, tc.connection)

			refusal := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusConflict))
			assert.Equal(t, tc.want, refusal)
			after := lo.Map(env.tablesOn(t, tc.connection), feedTableText)
			assert.Equal(t, before, after)
		})
	}
}

func feedTableText(row *ent.WarehouseFeedTable, _ int) string { return row.String() }

func TestSiteWarehouseFeedIsNotChangedWhileItIsOff(t *testing.T) {
	for _, name := range []string{"load now", "change the interval", "start over", "pause", "resume", "turn off"} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
			before := lo.Map(env.tablesOn(t, fixtures.ConnectionFeedlabOffID), feedTableText)

			_, err := env.change(t, faye, name, fixtures.ConnectionFeedlabOffID)

			refusal := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusConflict))
			assert.Equal(t, "The feed is not turned on in this connection", refusal)
			after := lo.Map(env.tablesOn(t, fixtures.ConnectionFeedlabOffID), feedTableText)
			assert.Equal(t, before, after)
			feed, err := env.Unscoped.WarehouseFeed.Get(t.Context(), fixtures.WarehouseFeedFeedlabOffID)
			require.NoError(t, err)
			assert.Equal(t, warehousefeedstate.FeedOff, feed.FeedState)
			assert.Equal(t, warehousefeedstate.Every3Hours, feed.LoadInterval)
		})
	}
}

func TestSiteWarehouseFeedIsNotChangedByAMemberWhoOnlySeesIt(t *testing.T) {
	for _, name := range []string{"load now", "change the interval", "start over", "pause", "resume", "turn off"} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			milo := env.SiteActor(t, fixtures.FeedlabMemberMiloEmail)
			before := lo.Map(env.tablesOn(t, fixtures.ConnectionFeedlabRestingID), feedTableText)

			_, err := env.change(t, milo, name, fixtures.ConnectionFeedlabRestingID)

			testhelper.SiteRefusal(t, err, http.StatusForbidden)
			feed, err := env.Unscoped.WarehouseFeed.Get(t.Context(), fixtures.WarehouseFeedFeedlabRestingID)
			require.NoError(t, err)
			assert.Equal(t, warehousefeedstate.FeedRunning, feed.FeedState)
			assert.Equal(t, warehousefeedstate.Every3Hours, feed.LoadInterval)
			after := lo.Map(env.tablesOn(t, fixtures.ConnectionFeedlabRestingID), feedTableText)
			assert.Equal(t, before, after)
		})
	}
}

// The next load of the fixture is two hours away: a shorter interval brings it nearer, and a longer one leaves it.
func TestSiteWarehouseFeedsUpdateChangesTheInterval(t *testing.T) {
	for name, tc := range map[string]struct {
		interval siteapi.SiteWarehouseFeedInterval
		next     time.Duration
	}{
		"a shorter one": {siteapi.SiteWarehouseFeedInterval30m, 30 * time.Minute},
		"a longer one":  {siteapi.SiteWarehouseFeedInterval24h, 2 * time.Hour},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
			form := fakeUpdateWarehouseFeedForm()
			form.Interval = tc.interval
			params := siteapi.SiteWarehouseFeedsUpdateParams(feedParams(fixtures.ConnectionFeedlabRestingID))

			updated, err := faye.SiteWarehouseFeedsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.interval, updated.Feed.Value.Interval)
			next := time.Time(updated.Feed.Value.Tables[0].NextLoadAt.Value)
			assert.WithinDuration(t, env.FixturesNow().Add(tc.next), next, time.Second)
			feed, err := env.Unscoped.WarehouseFeed.Get(t.Context(), fixtures.WarehouseFeedFeedlabRestingID)
			require.NoError(t, err)
			assert.Equal(t, string(tc.interval), string(feed.LoadInterval))
			recorded := env.feedAudit(t, auditaction.WarehouseFeedUpdate)
			assert.Equal(t, []map[string]any{{"interval": map[string]any{"from": "3h", "to": string(tc.interval)}}}, recorded)
		})
	}
}

func TestSiteWarehouseFeedsUpdateToTheIntervalItHasRecordsNothing(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	form := fakeUpdateWarehouseFeedForm()
	form.Interval = siteapi.SiteWarehouseFeedInterval3h
	params := siteapi.SiteWarehouseFeedsUpdateParams(feedParams(fixtures.ConnectionFeedlabRestingID))

	updated, err := faye.SiteWarehouseFeedsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteWarehouseFeedInterval3h, updated.Feed.Value.Interval)
	feed, err := env.Unscoped.WarehouseFeed.Get(t.Context(), fixtures.WarehouseFeedFeedlabRestingID)
	require.NoError(t, err)
	assert.Equal(t, warehousefeedstate.Every3Hours, feed.LoadInterval)
	recorded := env.feedAudit(t, auditaction.WarehouseFeedUpdate)
	assert.Empty(t, recorded)
}

func TestSiteWarehouseFeedsPauseHoldsTheLoads(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	params := siteapi.SiteWarehouseFeedsPauseParams(feedParams(fixtures.ConnectionFeedlabFollowingID))

	paused, err := faye.SiteWarehouseFeedsPause(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteWarehouseFeedStatePaused, paused.Feed.Value.State)
	assert.False(t, paused.Feed.Value.Loading)
	feed, err := env.Unscoped.WarehouseFeed.Get(t.Context(), fixtures.WarehouseFeedFeedlabFollowingID)
	require.NoError(t, err)
	assert.Equal(t, warehousefeedstate.FeedPaused, feed.FeedState)
	recorded := env.feedAudit(t, auditaction.WarehouseFeedPause)
	assert.Equal(t, []map[string]any{{"state": map[string]any{"from": "running", "to": "paused"}}}, recorded)
}

func TestSiteWarehouseFeedsPauseLeavesAPausedFeedAsItIs(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	params := siteapi.SiteWarehouseFeedsPauseParams(feedParams(fixtures.ConnectionFeedlabPausedID))

	paused, err := faye.SiteWarehouseFeedsPause(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteWarehouseFeedStatePaused, paused.Feed.Value.State)
	feed, err := env.Unscoped.WarehouseFeed.Get(t.Context(), fixtures.WarehouseFeedFeedlabPausedID)
	require.NoError(t, err)
	assert.Equal(t, warehousefeedstate.FeedPaused, feed.FeedState)
	recorded := env.feedAudit(t, auditaction.WarehouseFeedPause)
	assert.Empty(t, recorded)
}

// Nothing written during the pause is missed: the feed goes on from the position it had.
func TestSiteWarehouseFeedsResumeGoesOnFromWhereItWas(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	params := siteapi.SiteWarehouseFeedsResumeParams(feedParams(fixtures.ConnectionFeedlabPausedID))

	resumed, err := faye.SiteWarehouseFeedsResume(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteWarehouseFeedStateRunning, resumed.Feed.Value.State)
	assert.True(t, resumed.Feed.Value.Loading)
	feed, err := env.Unscoped.WarehouseFeed.Get(t.Context(), fixtures.WarehouseFeedFeedlabPausedID)
	require.NoError(t, err)
	assert.Equal(t, warehousefeedstate.FeedRunning, feed.FeedState)
	queued := env.feedLoadsQueued(t)
	assert.Equal(t, []int64{fixtures.WarehouseFeedTableFeedlabPausedEventsID}, queued)
	table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabPausedEventsID)
	assert.Equal(t, []uint64{100, 100}, []uint64{table.LoadedXid, table.RemovedXid})
	recorded := env.feedAudit(t, auditaction.WarehouseFeedResume)
	assert.Equal(t, []map[string]any{{"state": map[string]any{"from": "paused", "to": "running"}}}, recorded)
}

// The customer keeps the tables, and the positions stay for a feed that is turned on again.
func TestSiteWarehouseFeedsTurnOffEndsTheFeed(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	env.gives(t, fixtures.ConnectionFeedlabFillingID, warehousefeedstate.Events, fedEvent(fixtures.EventFeedlabOldID, 0))
	params := siteapi.SiteWarehouseFeedsTurnOffParams(feedParams(fixtures.ConnectionFeedlabFillingID))

	turnedOff, err := faye.SiteWarehouseFeedsTurnOff(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, turnedOff.Feed.Null)
	feed, err := env.Unscoped.WarehouseFeed.Get(t.Context(), fixtures.WarehouseFeedFeedlabFillingID)
	require.NoError(t, err)
	assert.Equal(t, warehousefeedstate.FeedOff, feed.FeedState)
	kept := lo.Keys(fedRows(env.database(t, fixtures.ConnectionFeedlabFillingID), "events"))
	assert.Equal(t, []int64{fixtures.EventFeedlabOldID}, kept)
	table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabFillingEventsID)
	assert.Equal(t, []uint64{100, 100}, []uint64{table.LoadedXid, table.RemovedXid})
	runs := env.feedRuns(t, fixtures.ConnectionFeedlabFillingID)
	states := lo.Map(runs, func(run *ent.ConnectionSyncRun, _ int) syncrun.State { return run.RunState })
	assert.Equal(t, []syncrun.State{syncrun.Succeeded, syncrun.Failed, syncrun.Stopped}, states, "the load under way ends short of its end")
	recorded := env.feedAudit(t, auditaction.WarehouseFeedTurnOff)
	assert.Equal(t, []map[string]any{{"state": map[string]any{"from": "running", "to": "off"}}}, recorded)
}

// A load asked for while one runs may lack what was written since that one began, so another follows at once.
func TestWarehouseFeedLoadFollowsAtOnceWhenAskedForDuringACall(t *testing.T) {
	for name, tc := range map[string]struct {
		answer func(env *feedEnv)
		failed *syncrun.ErrorCode
	}{
		"that is answered": {answer: func(*feedEnv) {}},
		"that fails":       {answer: func(env *feedEnv) { env.warehouse.Refuse(feedServerIsAway) }, failed: new(syncrun.ServiceUnavailable)},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
			env.gives(t, fixtures.ConnectionFeedlabFollowingID, warehousefeedstate.Events)
			params := siteapi.SiteWarehouseFeedsLoadParams(feedParams(fixtures.ConnectionFeedlabFollowingID))
			env.warehouse.during = func() {
				env.clock.Advance(time.Second)
				// test writes: the request in the middle of the call is the rule
				_, err := faye.SiteWarehouseFeedsLoad(t.Context(), params)
				require.NoError(t, err)
				tc.answer(env)
			}

			out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabFollowingEventsID)

			require.NoError(t, out.Err)
			assert.True(t, out.Yield, "the next call follows at once")
			table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabFollowingEventsID)
			assert.WithinDuration(t, env.clock.Now(), lo.FromPtr(table.ExtraLoadAt), time.Second)
			assert.Equal(t, tc.failed, table.ErrorCode)
		})
	}
}

// A load asked for beside the interval leaves that of the interval when it was.
func TestWarehouseFeedLoadAskedForKeepsTheNextOne(t *testing.T) {
	env := newFeedEnv(t)
	env.gives(t, fixtures.ConnectionFeedlabExtraID, warehousefeedstate.Events)

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabExtraEventsID)

	assert.Equal(t, jobrun.Outcome{}, out)
	table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabExtraEventsID)
	assert.Nil(t, table.ExtraLoadAt)
	assert.WithinDuration(t, env.FixturesNow().Add(2*time.Hour), table.NextLoadAt, time.Second)
	assert.WithinDuration(t, env.clock.Now(), lo.FromPtr(table.LastLoadedAt), time.Second)
}

// The answer of the call is the feed's only while the feed is the one that made it: one that is paused goes on from
// after the call, one that was turned off has no position to move, and one that was started over or turned on again has
// another load, which waits until nothing of the call can still run.
func TestWarehouseFeedLoadTakesItsAnswerByWhatAMemberDidDuringTheCall(t *testing.T) {
	type position struct {
		state  warehousefeedstate.LoadState
		loaded bool
		held   bool
		// more says that another call follows at once.
		more bool
	}
	for name, tc := range map[string]struct {
		changes []string
		want    position
	}{
		"paused":                      {[]string{"pause"}, position{warehousefeedstate.LoadFollowing, true, false, true}},
		"turned off":                  {[]string{"turn off"}, position{warehousefeedstate.LoadFirst, false, false, false}},
		"turned off and on again":     {[]string{"turn off", "turn on"}, position{warehousefeedstate.LoadFirst, false, true, false}},
		"started over":                {[]string{"start over"}, position{warehousefeedstate.LoadAgain, false, true, false}},
		"deleted with its Connection": {[]string{"delete the Connection"}, position{warehousefeedstate.LoadFirst, false, false, false}},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
			env.warehouse.during = func() {
				for _, change := range tc.changes {
					// test writes: what the Member does in the middle of the call is the rule
					err := env.changeOrEnd(t, faye, change, fixtures.ConnectionFeedlabNewID)
					require.NoError(t, err, change)
				}
			}

			out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabNewEventsID)

			require.NoError(t, out.Err)
			table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabNewEventsID)
			got := position{table.LoadState, table.LastLoadedAt != nil, table.LeaseEndsAt != nil, out.Yield}
			assert.Equal(t, tc.want, got)
		})
	}
}

// changeOrEnd is change, which also turns the feed on and deletes its Connection.
func (e *feedEnv) changeOrEnd(t *testing.T, client *siteapi.Client, name string, connectionID int64) error {
	t.Helper()
	params := feedParams(connectionID)
	switch name {
	case "turn on":
		// test writes: the change is the caller's
		_, err := client.SiteWarehouseFeedsTurnOn(t.Context(), fakeTurnOnWarehouseFeedForm(), siteapi.SiteWarehouseFeedsTurnOnParams(params))
		return err
	case "delete the Connection":
		// test writes: the change is the caller's
		return client.SiteConnectionsDelete(t.Context(), siteapi.SiteConnectionsDeleteParams(params))
	}
	_, err := e.change(t, client, name, connectionID)
	return err
}
