package site_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/warehousefeed"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// While an Instance is upgraded, and after an upgrade that was undone, a feed may hold what the release after this one
// stored (ADR 0368): the fixture's feed has a table that no release has yet, and its Contacts are to be loaded anew, for
// a reason of that release, with columns it added.

func TestSiteWarehouseFeedsGetShowsNothingOfALaterRelease(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	params := feedParams(fixtures.ConnectionFeedlabLaterID)

	got, err := faye.SiteWarehouseFeedsGet(t.Context(), params)

	require.NoError(t, err)
	names := feedTableNames(got.Feed)
	assert.Equal(t, []siteapi.SiteWarehouseFeedTableName{siteapi.SiteWarehouseFeedTableNameEvents, siteapi.SiteWarehouseFeedTableNameContacts}, names)
	contacts := got.Feed.Value.Tables[1]
	assert.Equal(t, siteapi.SiteWarehouseFeedLoadStateAgain, contacts.State)
	assert.True(t, contacts.StartOverReason.Null)
	assert.True(t, contacts.Error.Null)
	assert.False(t, got.Feed.Value.Loading, "nothing is about to be loaded")
}

// laterTables are what is stored of the tables that this release leaves alone.
func (e *feedEnv) laterTables(t *testing.T) []string {
	t.Helper()
	return lo.Map([]int64{
		fixtures.WarehouseFeedTableFeedlabLaterContactsID, fixtures.WarehouseFeedTableFeedlabLaterTableOfALaterReleaseID,
	}, func(id int64, _ int) string { return e.feedTable(t, id).String() })
}

// laterPausedTables are the same of the paused feed.
func (e *feedEnv) laterPausedTables(t *testing.T) []string {
	t.Helper()
	return lo.Map([]int64{
		fixtures.WarehouseFeedTableFeedlabLaterPausedContactsID, fixtures.WarehouseFeedTableFeedlabLaterPausedTableOfALaterReleaseID,
	}, func(id int64, _ int) string { return e.feedTable(t, id).String() })
}

func TestSiteWarehouseFeedLeavesTheTablesOfALaterReleaseAlone(t *testing.T) {
	// A load asked for now concerns the tables that are due later, and a new interval those due further off than it. Both
	// are asked at a moment long enough before the later ones are due.
	for name, earlier := range map[string]time.Duration{
		"load now": 2 * time.Hour, "change the interval": 2 * time.Hour, "start over": 0, "pause": 0, "turn off": 0,
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			env.clock.Advance(-earlier)
			faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
			before := env.laterTables(t)

			_, err := env.change(t, faye, name, fixtures.ConnectionFeedlabLaterID)

			require.NoError(t, err)
			after := env.laterTables(t)
			assert.Equal(t, before, after)
		})
	}
}

// A paused feed is not loaded, and still takes a new interval for the tables of this release.
func TestSiteWarehouseFeedsUpdateOfAPausedFeedMovesOnlyTheTablesOfThisRelease(t *testing.T) {
	env := newFeedEnv(t)
	env.clock.Advance(-2 * time.Hour)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	before := env.laterPausedTables(t)

	_, err := env.change(t, faye, "change the interval", fixtures.ConnectionFeedlabLaterPausedID)

	require.NoError(t, err)
	events := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabLaterPausedEventsID)
	// Half an hour, the interval of the form, after the moment of the change.
	next := env.clock.Now().Add(30 * time.Minute)
	assert.WithinDuration(t, next, events.NextLoadAt, time.Second)
	after := env.laterPausedTables(t)
	assert.Equal(t, before, after)
}

// A load is queued for every table, and the load itself passes over one of a later release (warehouse_feeds_test.go).
func TestSiteWarehouseFeedsResumeLeavesTheTablesOfALaterReleaseAlone(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	before := env.laterPausedTables(t)

	resumed, err := env.change(t, faye, "resume", fixtures.ConnectionFeedlabLaterPausedID)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteWarehouseFeedStateRunning, resumed.Feed.Value.State)
	after := env.laterPausedTables(t)
	assert.Equal(t, before, after)
}

func TestSweepWarehouseFeedsLeavesTheTablesOfALaterReleaseAlone(t *testing.T) {
	env := newFeedEnv(t)
	before := env.laterTables(t)

	env.sweepFeeds(t)

	after := env.laterTables(t)
	assert.Equal(t, before, after)
}

func TestSiteWarehouseFeedsTurnOnAgainLeavesATableWithColumnsOfALaterRelease(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	before := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabOffLaterContactsID).String()
	form := fakeTurnOnWarehouseFeedForm()
	params := siteapi.SiteWarehouseFeedsTurnOnParams(feedParams(fixtures.ConnectionFeedlabOffLaterID))

	_, err := faye.SiteWarehouseFeedsTurnOn(t.Context(), form, params)

	require.NoError(t, err)
	after := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabOffLaterContactsID).String()
	assert.Equal(t, before, after)
	feed, err := env.Unscoped.WarehouseFeed.Query().Where(warehousefeed.ConnectionID(fixtures.ConnectionFeedlabOffLaterID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, warehousefeedstate.FeedRunning, feed.FeedState)
}
