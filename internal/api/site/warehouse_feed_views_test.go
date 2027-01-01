package site_test

import (
	"encoding/json"
	"strings"
	"testing"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

func viewName(action string) string { return strings.ReplaceAll(action, ".", "_") }

// feedViewNames are the views over the table of Events, one for each System event.
func feedViewNames() []string {
	return lo.Map(systemevent.Actions, func(action string, _ int) string { return viewName(action) })
}

// sample is a property of the type, as an Event stores it and as a view's column reads it.
func sample(t *testing.T, property systemevent.PropertyType) (stored, read any) {
	t.Helper()
	switch property {
	case systemevent.PropertyInteger:
		return 7, int64(7)
	case systemevent.PropertyNumber:
		return 7.5, 7.5
	case systemevent.PropertyBoolean:
		return true, true
	case systemevent.PropertyObjects:
		return []any{map[string]any{"kind": "topic"}}, []json.RawMessage{json.RawMessage(`{"kind":"topic"}`)}
	case systemevent.PropertyText:
		return "said", "said"
	}
	require.Failf(t, "no sample", "of %q", property)
	return nil, nil
}

// recordEveryAction stores an Event of each System event in Feedlab with every property the contract declares for it,
// and answers what the view of its action shows of it: the Event's id and a column for each property. The typed
// columns, which these Events name nothing in, are left out, and so are the mark of a captured message, whose Events
// no feed has, and that of a machine in a view of opens or clicks.
func (e *feedEnv) recordEveryAction(t *testing.T) map[string]map[string]any {
	t.Helper()
	want := map[string]map[string]any{}
	for _, action := range systemevent.Actions {
		properties, columns := map[string]any{}, map[string]any{}
		for _, property := range systemevent.PropertiesOf(action) {
			stored, read := sample(t, property.Type)
			properties[property.Key] = stored
			if !property.ContactAddress {
				columns[lo.SnakeCase(property.Key)] = read
			}
		}
		columns = lo.OmitByKeys(columns, []string{"broadcast_id", "automation_id", "channel", events.CapturedProperty})
		if events.IsEngagement(action) {
			delete(columns, events.MachineProperty)
		}
		// test writes: an Event of every action with every property that the contract declares, which is read when the
		// test runs, so no row can hold them
		event, err := scoped.New(e.DB, fixtures.FeedlabID).Event().Create().SetAction(action).SetProperties(properties).Save(t.Context())
		require.NoError(t, err)
		columns["id"] = event.ID
		want[action] = columns
	}
	return want
}

// The actions and their properties are those the contract declares, read from what is generated of it.
func TestWarehouseFeedHasAViewForEverySystemEvent(t *testing.T) {
	env := newFeedEnv(t)
	want := env.recordEveryAction(t)

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabNewEventsID)

	require.NoError(t, out.Err)
	database := env.database(t, fixtures.ConnectionFeedlabNewID)
	typed := []string{"occurred_at", "contact_id", "broadcast_id", "automation_id", "channel"}
	shown := lo.MapValues(want, func(columns map[string]any, action string) map[string]any {
		id, _ := columns["id"].(int64)
		return lo.OmitByKeys(fedRows(database, viewName(action))[id], typed)
	})
	assert.Equal(t, want, shown)
}

// Every load names the views again, so a property that an event gains reaches a view of a table made before.
func TestWarehouseFeedLoadDescribesTheViewsOfATableThatStands(t *testing.T) {
	env := newFeedEnv(t)
	env.gives(t, fixtures.ConnectionFeedlabFollowingID, warehousefeedstate.Events)

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabFollowingEventsID)

	assert.Equal(t, jobrun.Outcome{}, out)
	made := env.database(t, fixtures.ConnectionFeedlabFollowingID).Tables()
	assert.ElementsMatch(t, append(feedViewNames(), "events"), made)
}

// A customer's own event goes whole, and a code of ours quotes nobody.
func TestWarehouseFeedSendsNoAddressOrPhoneOfASystemEvent(t *testing.T) {
	env := newFeedEnv(t)

	out := env.loadOf(t.Context(), fixtures.FeedtalkID, fixtures.WarehouseFeedTableFeedtalkNewEventsID)

	require.NoError(t, out.Err)
	database := env.database(t, fixtures.ConnectionFeedtalkNewID)
	kept := lo.MapValues(fedRows(database, "events"), func(row map[string]any, _ int64) string { return fedDocument(row, "properties") })
	delete(kept, fixtures.EventFeedtalkVisitedID)
	assert.Equal(t, map[int64]string{
		fixtures.EventFeedtalkSentID: `{"surface":"said"}`, fixtures.EventFeedtalkClickedID: `{}`, fixtures.EventFeedtalkClickedByAMachineID: `{}`,
		fixtures.EventFeedtalkTelegramUnsubscribedID: `{}`, fixtures.EventFeedtalkNumberChangedID: `{}`,
		fixtures.EventFeedtalkBouncedID: `{"bounceKind":"hard","statusCode":"5.1.1"}`, fixtures.EventFeedtalkDelayedID: `{}`,
		fixtures.EventFeedtalkDroppedID: `{}`, fixtures.EventFeedtalkUndeliveredID: `{"errorCode":"30005","reason":"dead_number"}`,
		fixtures.EventFeedtalkCustomID: `{"email":"invited@example.com"}`,
	}, kept)
	held, err := json.Marshal(lo.Map(database.Tables(), func(name string, _ int) []map[string]any { return database.Rows(name) }))
	require.NoError(t, err)
	shown := lo.Filter([]string{"moved.from@example.com", "7000123456", "+15550123", "+15550124"}, func(address string, _ int) bool {
		return strings.Contains(string(held), address)
	})
	assert.Empty(t, shown, "in no table and no view")
}

// The view counts people: it leaves out the clicks of machines, which the table keeps.
func TestWarehouseFeedViewOfClicksLeavesOutThoseOfMachines(t *testing.T) {
	env := newFeedEnv(t)

	out := env.loadOf(t.Context(), fixtures.FeedtalkID, fixtures.WarehouseFeedTableFeedtalkNewEventsID)

	require.NoError(t, out.Err)
	database := env.database(t, fixtures.ConnectionFeedtalkNewID)
	clicks := lo.Keys(fedRows(database, viewName(systemevent.MessageClicked)))
	assert.Equal(t, []int64{fixtures.EventFeedtalkClickedID}, clicks)
	machine := fedRows(database, "events")[fixtures.EventFeedtalkClickedByAMachineID]["machine"]
	assert.Equal(t, true, machine)
}

// The Event keeps what the platform sent, and the view reads it as the app does (ADR 0427).
func TestWarehouseFeedViewLeavesAnUnfilledPlaceholderOutOfTheVisits(t *testing.T) {
	env := newFeedEnv(t)

	out := env.loadOf(t.Context(), fixtures.FeedtalkID, fixtures.WarehouseFeedTableFeedtalkNewEventsID)

	require.NoError(t, out.Err)
	database := env.database(t, fixtures.ConnectionFeedtalkNewID)
	campaign := lo.PickByKeys(fedRows(database, viewName(systemevent.VisitStarted))[fixtures.EventFeedtalkVisitedID],
		[]string{"utm_source", "utm_campaign", "utm_term", "utm_content"})
	assert.Equal(t, map[string]any{"utm_source": "tiktok", "utm_campaign": nil, "utm_term": nil, "utm_content": nil}, campaign)
	raw := fedDocument(fedRows(database, "events")[fixtures.EventFeedtalkVisitedID], "properties")
	assert.Contains(t, raw, `"utm_campaign":"__CAMPAIGN_NAME__"`)
}

// The names go whole in every load: one that changed, and an archived one, since what it sent stays in the other tables.
// A Tag that was deleted leaves the database.
func TestWarehouseFeedLoadSendsTheNamesWhole(t *testing.T) {
	const first, second, gone = 4202001, 4202002, 4202004
	for name, tc := range map[string]struct {
		table  int64
		kind   warehousefeedstate.Table
		stands []*v1.WarehouseRow
		want   map[int64]any
	}{
		"of Broadcasts": {
			table: fixtures.WarehouseFeedTableFeedlabFollowingBroadcastsID, kind: warehousefeedstate.Broadcasts,
			stands: []*v1.WarehouseRow{{Row: &v1.WarehouseRow_Broadcast{Broadcast: &v1.WarehouseBroadcast{Id: first, Version: 1, Name: "Old name"}}}},
			want:   map[int64]any{first: "Spring newsletter", second: "Winter newsletter"},
		},
		"of Automations": {
			table: fixtures.WarehouseFeedTableFeedlabFollowingAutomationsID, kind: warehousefeedstate.Automations,
			stands: []*v1.WarehouseRow{{Row: &v1.WarehouseRow_Automation{Automation: &v1.WarehouseAutomation{Id: first, Version: 1, Name: "Old name"}}}},
			want:   map[int64]any{first: "Welcome", second: "Retired drip"},
		},
		"of Tags": {
			table: fixtures.WarehouseFeedTableFeedlabFollowingTagsID, kind: warehousefeedstate.Tags,
			stands: []*v1.WarehouseRow{
				{Row: &v1.WarehouseRow_Tag{Tag: &v1.WarehouseTag{Id: first, Version: 1, Name: "Old name"}}},
				{Row: &v1.WarehouseRow_Tag{Tag: &v1.WarehouseTag{Id: gone, Version: 1, Name: "Deleted"}}},
			},
			want: map[int64]any{first: "Trial"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			env.gives(t, fixtures.ConnectionFeedlabFollowingID, tc.kind, tc.stands...)

			out := env.load(t.Context(), tc.table)

			assert.Equal(t, jobrun.Outcome{}, out)
			names := fedColumn(env.database(t, fixtures.ConnectionFeedlabFollowingID), string(tc.kind), "name")
			assert.Equal(t, tc.want, names)
		})
	}
}
