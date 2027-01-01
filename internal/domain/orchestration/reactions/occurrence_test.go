package reactions_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/reactions"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

// A matcher says which Events it matches by action and properties alone. What an Automation adds,
// only live Events of a Contact known when they were recorded, is asked for on top of it.
func TestAMatcherCountsHistoryAndLaterLinkedEventsUnlessOnlyLiveOccurrencesAreAskedFor(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	plan := func(name string) map[string]any { return map[string]any{"plan": name} }
	const action = "lesson_finished"

	// test writes: the recording of a live and a historical Event is the operation under test: how an Event was recorded decides whether it is a live occurrence
	require.NoError(t, testhelper.Module[*eventrecording.Module](env).Record(ctx, acme, []eventrecording.Input{
		{Email: new(fixtures.ContactAliceEmail), Action: action, Properties: plan("pro"), ClientEventID: "live"},
		{Email: new(fixtures.ContactAliceEmail), Action: action, Properties: plan("pro"), ClientEventID: "history", Backfill: true, OccurredAt: time.Now().AddDate(-1, 0, 0)},
		{Email: new(fixtures.ContactAliceEmail), Action: action, Properties: plan("free"), ClientEventID: "other plan"},
	}))
	// test writes: an Event of a Visitor not yet known is the operation under test: it is linked to its Contact later
	anonymous := testhelper.CollectEvents(ctx, env.CollectAcme(t), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{VisitorID: "not-yet-known", Action: action, Properties: collectapi.NewOptNilJSONObject(collectapi.JSONObject{"plan": jx.Raw(`"pro"`)})}},
	})
	require.NoError(t, anonymous)
	// test writes: the Identify that links the recorded Event to its Contact is the operation under test
	env.IdentifyVisitor(t, "not-yet-known", fixtures.ContactAliceEmail)

	leaf, err := json.Marshal(map[string]any{
		"kind": "property", "key": "plan", "test": map[string]any{"kind": "text", "operator": "eq", "value": "pro"},
	})
	require.NoError(t, err)
	matcher := eventmatcher.Matcher{Action: action, Filter: &conditiontree.EventFilter{
		Kind: conditiontree.KindGroup, Combinator: conditiontree.And, Entries: []json.RawMessage{leaf},
	}}
	said, err := condition.EventMatching(fixtures.AcmeID, matcher)
	require.NoError(t, err)

	matched := func(where ...predicate.Event) []*ent.Event {
		rows, err := acme.Event().Query().Where(append(where, event.ContactID(fixtures.ContactAliceID))...).Order(ent.Asc(event.FieldID)).All(ctx)
		require.NoError(t, err)
		return rows
	}
	history := func(e *ent.Event) [2]bool { return [2]bool{events.WasHistory(e), e.LinkedOnRecording} }

	assert.ElementsMatch(t, [][2]bool{{false, true}, {true, true}, {false, false}}, lo.Map(matched(said), func(e *ent.Event, _ int) [2]bool { return history(e) }))
	assert.Equal(t, [][2]bool{{false, true}}, lo.Map(matched(said, reactions.LiveOccurrence()), func(e *ent.Event, _ int) [2]bool { return history(e) }))
}
