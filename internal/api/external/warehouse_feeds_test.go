package external_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/warehousefeed"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// Each test starts from one feed of Feedlab (fixtures/warehouse_feeds.yml).
func newExternalFeedEnv(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, testhelper.WithEmbeddedProvider((&integrationstest.Warehouse{}).Provider()))
}

// feedlabClient is the script of Feedlab with the scope alone.
func feedlabClient(t *testing.T, env *testhelper.TestEnv, scope apitokens.Scope) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.FeedlabID, scope))
}

// externalFeedChange makes the change of that name to the feed of the Connection.
func externalFeedChange(ctx context.Context, client *externalapi.Client, name string, connectionID int64) (*externalapi.WarehouseFeed, error) {
	id := entityIDString(connectionID)
	changes := map[string]func() (*externalapi.WarehouseFeed, error){
		"turn on": func() (*externalapi.WarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test
			return client.WarehouseFeedsTurnOn(ctx, &externalapi.TurnOnWarehouseFeedInput{Interval: externalapi.WarehouseFeedInterval3h}, externalapi.WarehouseFeedsTurnOnParams{ConnectionID: id})
		},
		"load now": func() (*externalapi.WarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test
			return client.WarehouseFeedsLoad(ctx, externalapi.WarehouseFeedsLoadParams{ConnectionID: id})
		},
		"change the interval": func() (*externalapi.WarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test
			return client.WarehouseFeedsUpdate(ctx, &externalapi.UpdateWarehouseFeedInput{Interval: externalapi.WarehouseFeedInterval30m}, externalapi.WarehouseFeedsUpdateParams{ConnectionID: id})
		},
		"pause": func() (*externalapi.WarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test
			return client.WarehouseFeedsPause(ctx, externalapi.WarehouseFeedsPauseParams{ConnectionID: id})
		},
		"resume": func() (*externalapi.WarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test
			return client.WarehouseFeedsResume(ctx, externalapi.WarehouseFeedsResumeParams{ConnectionID: id})
		},
		"start over": func() (*externalapi.WarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test
			return client.WarehouseFeedsStartOver(ctx, externalapi.WarehouseFeedsStartOverParams{ConnectionID: id})
		},
		"turn off": func() (*externalapi.WarehouseFeed, error) {
			// test writes: each change of a feed is the operation under test
			return client.WarehouseFeedsTurnOff(ctx, externalapi.WarehouseFeedsTurnOffParams{ConnectionID: id})
		},
	}
	return changes[name]()
}

// storedExternalFeed is the feed stored of the Connection as its state and interval, and every table of it.
func storedExternalFeed(t *testing.T, env *testhelper.TestEnv, connectionID int64) []string {
	t.Helper()
	feeds, err := env.Unscoped.WarehouseFeed.Query().Where(warehousefeed.ConnectionID(connectionID)).All(t.Context())
	require.NoError(t, err)
	return lo.FlatMap(feeds, func(feed *ent.WarehouseFeed, _ int) []string {
		tables, err := env.Unscoped.WarehouseFeedTable.Query().Where(warehousefeedtable.FeedID(feed.ID)).
			Order(ent.Asc(warehousefeedtable.FieldID)).All(t.Context())
		require.NoError(t, err)
		return append([]string{string(feed.FeedState) + " " + string(feed.LoadInterval)},
			lo.Map(tables, func(table *ent.WarehouseFeedTable, _ int) string { return table.String() })...)
	})
}

func TestExternalWarehouseFeedsGetOfAConnectionWithoutAFeed(t *testing.T) {
	env := newExternalFeedEnv(t)
	c := feedlabClient(t, env, apitokens.ScopeIntegrationsRead)
	params := externalapi.WarehouseFeedsGetParams{ConnectionID: entityIDString(fixtures.ConnectionFeedlabBareID)}

	got, err := c.WarehouseFeedsGet(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, got.Feed.Null)
}

func TestExternalWarehouseFeedsGetReadsTheFeed(t *testing.T) {
	env := newExternalFeedEnv(t)
	c := feedlabClient(t, env, apitokens.ScopeIntegrationsRead)
	params := externalapi.WarehouseFeedsGetParams{ConnectionID: entityIDString(fixtures.ConnectionFeedlabPausedID)}

	got, err := c.WarehouseFeedsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.WarehouseFeedStatePaused, got.Feed.Value.State)
	assert.Equal(t, externalapi.WarehouseFeedInterval3h, got.Feed.Value.Interval)
}

func TestExternalWarehouseFeedsTurnOnStartsAFeed(t *testing.T) {
	env := newExternalFeedEnv(t)
	c := feedlabClient(t, env, apitokens.ScopeIntegrationsWrite)

	changed, err := externalFeedChange(t.Context(), c, "turn on", fixtures.ConnectionFeedlabBareID)

	require.NoError(t, err)
	assert.True(t, changed.Feed.Value.Loading)
	assert.Equal(t, externalapi.WarehouseFeedInterval3h, changed.Feed.Value.Interval)
	stored := env.Unscoped.WarehouseFeed.Query().Where(warehousefeed.ConnectionID(fixtures.ConnectionFeedlabBareID)).OnlyX(t.Context())
	assert.Equal(t, warehousefeedstate.FeedRunning, stored.FeedState)
	assert.Equal(t, warehousefeedstate.Every3Hours, stored.LoadInterval)
}

func TestExternalWarehouseFeedsLoadAsksForALoadNow(t *testing.T) {
	env := newExternalFeedEnv(t)
	c := feedlabClient(t, env, apitokens.ScopeIntegrationsWrite)

	changed, err := externalFeedChange(t.Context(), c, "load now", fixtures.ConnectionFeedlabRestingID)

	require.NoError(t, err)
	assert.True(t, changed.Feed.Value.Loading)
	tables := env.Unscoped.WarehouseFeedTable.Query().Where(warehousefeedtable.FeedID(fixtures.WarehouseFeedFeedlabRestingID)).AllX(t.Context())
	asked := lo.SliceToMap(tables, func(table *ent.WarehouseFeedTable) (int64, bool) { return table.ID, table.ExtraLoadAt != nil })
	assert.Equal(t, map[int64]bool{
		fixtures.WarehouseFeedTableFeedlabRestingEventsID: true, fixtures.WarehouseFeedTableFeedlabRestingContactsID: true,
	}, asked)
}

func TestExternalWarehouseFeedsUpdateChangesTheInterval(t *testing.T) {
	env := newExternalFeedEnv(t)
	c := feedlabClient(t, env, apitokens.ScopeIntegrationsWrite)

	changed, err := externalFeedChange(t.Context(), c, "change the interval", fixtures.ConnectionFeedlabRestingID)

	require.NoError(t, err)
	assert.Equal(t, externalapi.WarehouseFeedInterval30m, changed.Feed.Value.Interval)
	stored := env.Unscoped.WarehouseFeed.GetX(t.Context(), fixtures.WarehouseFeedFeedlabRestingID)
	assert.Equal(t, warehousefeedstate.Every30Minutes, stored.LoadInterval)
}

func TestExternalWarehouseFeedsPauseHoldsTheFeed(t *testing.T) {
	env := newExternalFeedEnv(t)
	c := feedlabClient(t, env, apitokens.ScopeIntegrationsWrite)

	changed, err := externalFeedChange(t.Context(), c, "pause", fixtures.ConnectionFeedlabRestingID)

	require.NoError(t, err)
	assert.Equal(t, externalapi.WarehouseFeedStatePaused, changed.Feed.Value.State)
	stored := env.Unscoped.WarehouseFeed.GetX(t.Context(), fixtures.WarehouseFeedFeedlabRestingID)
	assert.Equal(t, warehousefeedstate.FeedPaused, stored.FeedState)
}

func TestExternalWarehouseFeedsResumeRunsTheFeedAgain(t *testing.T) {
	env := newExternalFeedEnv(t)
	c := feedlabClient(t, env, apitokens.ScopeIntegrationsWrite)

	changed, err := externalFeedChange(t.Context(), c, "resume", fixtures.ConnectionFeedlabPausedID)

	require.NoError(t, err)
	assert.Equal(t, externalapi.WarehouseFeedStateRunning, changed.Feed.Value.State)
	stored := env.Unscoped.WarehouseFeed.GetX(t.Context(), fixtures.WarehouseFeedFeedlabPausedID)
	assert.Equal(t, warehousefeedstate.FeedRunning, stored.FeedState)
}

func TestExternalWarehouseFeedsStartOverReadsEveryTableAgain(t *testing.T) {
	env := newExternalFeedEnv(t)
	c := feedlabClient(t, env, apitokens.ScopeIntegrationsWrite)

	changed, err := externalFeedChange(t.Context(), c, "start over", fixtures.ConnectionFeedlabRestingID)

	require.NoError(t, err)
	states := lo.SliceToMap(changed.Feed.Value.Tables, func(table externalapi.WarehouseFeedTable) (externalapi.WarehouseFeedTableName, lo.Tuple2[externalapi.WarehouseFeedLoadState, externalapi.WarehouseFeedStartOverReason]) {
		return table.Name, lo.T2(table.State, table.StartOverReason.Value)
	})
	again := lo.T2(externalapi.WarehouseFeedLoadStateAgain, externalapi.WarehouseFeedStartOverReasonByHand)
	assert.Equal(t, map[externalapi.WarehouseFeedTableName]lo.Tuple2[externalapi.WarehouseFeedLoadState, externalapi.WarehouseFeedStartOverReason]{
		externalapi.WarehouseFeedTableNameEvents: again, externalapi.WarehouseFeedTableNameContacts: again,
	}, states)
	names := lo.Map(changed.Feed.Value.Tables, func(table externalapi.WarehouseFeedTable, _ int) externalapi.WarehouseFeedTableName {
		return table.Name
	})
	assert.ElementsMatch(t, []externalapi.WarehouseFeedTableName{externalapi.WarehouseFeedTableNameEvents, externalapi.WarehouseFeedTableNameContacts}, names)
	tables := env.Unscoped.WarehouseFeedTable.Query().Where(warehousefeedtable.FeedID(fixtures.WarehouseFeedFeedlabRestingID)).AllX(t.Context())
	reasons := lo.SliceToMap(tables, func(table *ent.WarehouseFeedTable) (int64, string) {
		return table.ID, string(lo.FromPtr(table.StartOverReason))
	})
	assert.Equal(t, map[int64]string{
		fixtures.WarehouseFeedTableFeedlabRestingEventsID: "by_hand", fixtures.WarehouseFeedTableFeedlabRestingContactsID: "by_hand",
	}, reasons)
}

func TestExternalWarehouseFeedsTurnOffEndsTheFeed(t *testing.T) {
	env := newExternalFeedEnv(t)
	c := feedlabClient(t, env, apitokens.ScopeIntegrationsWrite)

	changed, err := externalFeedChange(t.Context(), c, "turn off", fixtures.ConnectionFeedlabRestingID)

	require.NoError(t, err)
	assert.True(t, changed.Feed.Null)
	stored := env.Unscoped.WarehouseFeed.GetX(t.Context(), fixtures.WarehouseFeedFeedlabRestingID)
	assert.Equal(t, warehousefeedstate.FeedOff, stored.FeedState)
}

func TestExternalWarehouseFeedsListSyncRunsShowsTheLoadsOfATable(t *testing.T) {
	env := newExternalFeedEnv(t)
	c := feedlabClient(t, env, apitokens.ScopeIntegrationsWrite)
	params := externalapi.WarehouseFeedsListSyncRunsParams{
		ConnectionID: entityIDString(fixtures.ConnectionFeedlabRestingID), Table: externalapi.WarehouseFeedTableNameEvents,
	}

	runs, err := c.WarehouseFeedsListSyncRuns(t.Context(), params)

	require.NoError(t, err)
	shown := lo.Map(runs.Items, func(r externalapi.SyncRun, _ int) lo.Tuple3[externalapi.EntityID, externalapi.SyncRunKind, externalapi.SyncRunState] {
		return lo.T3(r.ID, r.Kind, r.RunState)
	})
	assert.Equal(t, []lo.Tuple3[externalapi.EntityID, externalapi.SyncRunKind, externalapi.SyncRunState]{
		lo.T3(entityIDString(fixtures.SyncRunFeedlabThirdID), externalapi.SyncRunKindWarehouseFeed, externalapi.SyncRunStateSucceeded),
		lo.T3(entityIDString(fixtures.SyncRunFeedlabSecondID), externalapi.SyncRunKindWarehouseFeed, externalapi.SyncRunStateFailed),
		lo.T3(entityIDString(fixtures.SyncRunFeedlabFirstID), externalapi.SyncRunKindWarehouseFeed, externalapi.SyncRunStateSucceeded),
	}, shown)
}

// A token that only reads integrations changes no feed.
func TestExternalAWarehouseFeedIsNotChangedByATokenThatOnlyReads(t *testing.T) {
	for name, connection := range map[string]int64{
		"turn on": fixtures.ConnectionFeedlabBareID, "load now": fixtures.ConnectionFeedlabRestingID,
		"change the interval": fixtures.ConnectionFeedlabRestingID, "pause": fixtures.ConnectionFeedlabRestingID,
		"resume": fixtures.ConnectionFeedlabPausedID, "start over": fixtures.ConnectionFeedlabRestingID,
		"turn off": fixtures.ConnectionFeedlabRestingID,
	} {
		t.Run(name, func(t *testing.T) {
			env := newExternalFeedEnv(t)
			c := feedlabClient(t, env, apitokens.ScopeIntegrationsRead)
			before := storedExternalFeed(t, env, connection)

			_, err := externalFeedChange(t.Context(), c, name, connection)

			testhelper.ExternalRefusal(t, err, http.StatusForbidden)
			after := storedExternalFeed(t, env, connection)
			assert.Equal(t, before, after)
		})
	}
}

// A script is told what a Member is (the frontend's messages are in warehouse_feed_operations_test.go).
func TestExternalAWarehouseFeedRefusesAChangeItCannotTake(t *testing.T) {
	const (
		on         = "The feed is already turned on in this connection"
		off        = "The feed is not turned on in this connection"
		paused     = "The feed is paused: resume it first"
		connection = "The connection is paused: resume it first"
	)
	for name, tc := range map[string]struct {
		change     string
		connection int64
		want       string
	}{
		"load without a feed":                        {"load now", fixtures.ConnectionFeedlabBareID, off},
		"change the interval without a feed":         {"change the interval", fixtures.ConnectionFeedlabBareID, off},
		"pause without a feed":                       {"pause", fixtures.ConnectionFeedlabBareID, off},
		"resume without a feed":                      {"resume", fixtures.ConnectionFeedlabBareID, off},
		"start over without a feed":                  {"start over", fixtures.ConnectionFeedlabBareID, off},
		"turn off without a feed":                    {"turn off", fixtures.ConnectionFeedlabBareID, off},
		"turn on a feed that is on":                  {"turn on", fixtures.ConnectionFeedlabRestingID, on},
		"load a paused feed":                         {"load now", fixtures.ConnectionFeedlabPausedID, paused},
		"start a paused feed over":                   {"start over", fixtures.ConnectionFeedlabPausedID, paused},
		"load the feed of a paused Connection":       {"load now", fixtures.ConnectionFeedlabHeldID, connection},
		"start over the feed of a paused Connection": {"start over", fixtures.ConnectionFeedlabHeldID, connection},
		"resume the feed of a paused Connection":     {"resume", fixtures.ConnectionFeedlabHeldID, connection},
	} {
		t.Run(name, func(t *testing.T) {
			env := newExternalFeedEnv(t)
			c := feedlabClient(t, env, apitokens.ScopeIntegrationsWrite)
			before := storedExternalFeed(t, env, tc.connection)

			_, err := externalFeedChange(t.Context(), c, tc.change, tc.connection)

			problem := testhelper.ExternalRefusal(t, err, http.StatusConflict)
			assert.Equal(t, tc.want, problem.Detail.Value)
			after := storedExternalFeed(t, env, tc.connection)
			assert.Equal(t, before, after)
		})
	}
}

// A Connection whose provider takes no feed, Rebuy's SMTP one, has none turned on.
func TestExternalAWarehouseFeedIsNotTurnedOnForAProviderWithoutOne(t *testing.T) {
	env := newExternalFeedEnv(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RebuyID, apitokens.ScopeIntegrationsWrite))

	_, err := externalFeedChange(t.Context(), c, "turn on", fixtures.ConnectionRebuySmtpID)

	problem := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Equal(t, "This connection cannot take a warehouse feed", problem.Detail.Value)
	stored := storedExternalFeed(t, env, fixtures.ConnectionRebuySmtpID)
	assert.Empty(t, stored)
}
