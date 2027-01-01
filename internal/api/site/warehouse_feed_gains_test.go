package site_test

import (
	"context"
	"errors"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/hook"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// A feed that was turned on by the release before has no table of ad spend, and its table of Contacts has no column of
// a Source: the fixture's feeds named Behind have the Events and the Contacts alone.

func (e *feedEnv) storedTableNames(t *testing.T, feedID int64) []string {
	t.Helper()
	return lo.Map(e.feedTables(t, feedID), func(table *ent.WarehouseFeedTable, _ int) string { return string(table.TableName) })
}

// The history of the Contacts goes again whole, so who was merged before, when no removal was kept of them, leaves the
// database too. Whatever the feed was doing when the app was upgraded, it is given the same.
func TestSweepWarehouseFeedsGivesAFeedWhatThisReleaseAdded(t *testing.T) {
	for name, tc := range map[string]struct{ feed, events, contacts int64 }{
		"a running one": {
			fixtures.WarehouseFeedFeedlabBehindID, fixtures.WarehouseFeedTableFeedlabBehindEventsID, fixtures.WarehouseFeedTableFeedlabBehindContactsID,
		},
		"a paused one": {
			fixtures.WarehouseFeedFeedlabBehindPausedID, fixtures.WarehouseFeedTableFeedlabBehindPausedEventsID,
			fixtures.WarehouseFeedTableFeedlabBehindPausedContactsID,
		},
		"one in its first load": {
			fixtures.WarehouseFeedFeedlabBackID, fixtures.WarehouseFeedTableFeedlabBackEventsID, fixtures.WarehouseFeedTableFeedlabBackContactsID,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			before := env.feedTable(t, tc.events).String()

			env.sweepFeeds(t)

			tables := env.storedTableNames(t, tc.feed)
			assert.ElementsMatch(t, warehousefeedstate.Table("").Values(), tables)
			workspaces := lo.Uniq(lo.Map(env.feedTables(t, tc.feed), func(table *ent.WarehouseFeedTable, _ int) int64 { return table.WorkspaceID }))
			assert.Equal(t, []int64{fixtures.FeedlabID}, workspaces)
			contacts := env.feedTable(t, tc.contacts)
			assert.Equal(t, warehousefeedstate.LoadAgain, contacts.LoadState)
			assert.Equal(t, warehousefeedstate.ColumnsGained, lo.FromPtr(contacts.StartOverReason))
			after := env.feedTable(t, tc.events).String()
			assert.Equal(t, before, after, "the others go on")
		})
	}
}

// The Contacts are loaded anew once: the fixture's feed that rests was loaded with every column.
func TestSweepWarehouseFeedsLeavesAFeedThatHasEveryColumn(t *testing.T) {
	env := newFeedEnv(t)
	before := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabRestingContactsID).String()

	env.sweepFeeds(t)

	after := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabRestingContactsID).String()
	assert.Equal(t, before, after)
}

// The feed before it cannot be given what it lacks.
func TestSweepWarehouseFeedsGivesAFeedBesideOneThatFails(t *testing.T) {
	env := newFeedEnv(t)
	env.Unscoped.WarehouseFeedTable.Use(func(next ent.Mutator) ent.Mutator {
		return hook.WarehouseFeedTableFunc(func(ctx context.Context, m *ent.WarehouseFeedTableMutation) (ent.Value, error) {
			if feed, _ := m.FeedID(); m.Op().Is(ent.OpCreate) && feed == fixtures.WarehouseFeedFeedlabBehindID {
				return nil, errors.New("the table cannot be added")
			}
			return next.Mutate(ctx, m)
		})
	})

	env.sweepFeeds(t)

	without := env.storedTableNames(t, fixtures.WarehouseFeedFeedlabBehindID)
	assert.Equal(t, []string{"events", "contacts"}, without)
	given := env.storedTableNames(t, fixtures.WarehouseFeedFeedlabBehindPausedID)
	assert.ElementsMatch(t, warehousefeedstate.Table("").Values(), given)
}
