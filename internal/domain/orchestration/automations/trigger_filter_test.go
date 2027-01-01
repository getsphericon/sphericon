package automations_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// propertyEq is the filter whose one test is that the Event's property key is value.
func propertyEq(t *testing.T, key, value string) *conditiontree.EventFilter {
	t.Helper()
	leaf, err := json.Marshal(map[string]any{
		"kind": "property", "key": key, "test": map[string]any{"kind": "text", "operator": "eq", "value": value},
	})
	require.NoError(t, err)
	return &conditiontree.EventFilter{Kind: conditiontree.KindGroup, Combinator: conditiontree.And, Entries: []json.RawMessage{leaf}}
}

// handStored publishes the event of the action, which stores its row, and hands that stored Event
// to the Automations as its trigger job does.
func handStored(t *testing.T, env *testhelper.TestEnv, contactID int64, action string, ev events.DomainEvent) {
	t.Helper()
	handStoredAs(t, env, contactID, action, events.Cause{}, ev)
}

// handStoredAs is handStored with ev published as brought by cause (events.WithCause): a Backfill
// or an import's is history.
func handStoredAs(t *testing.T, env *testhelper.TestEnv, contactID int64, action string, cause events.Cause, ev events.DomainEvent) {
	t.Helper()
	// test writes: the Event is the operation under test: every caller hands the Event whose arrival (an entry, an exit, a goal) it asserts
	require.NoError(t, env.Bus.Publish(events.WithCause(t.Context(), cause), ev))
	in := lastStored(t, env, contactID, action)
	// test writes: OnEvent is the operation under test: every caller asserts whether the Event entered, exited or reached the goal
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(t.Context(), scoped.New(env.DB, fixtures.OrScenariosID), in))
}

// lastStored is the last stored Event of the action, as its trigger job hands it to the Automations.
func lastStored(t *testing.T, env *testhelper.TestEnv, contactID int64, action string) automations.OnEventInput {
	t.Helper()
	stored := env.StoredEvents(t, action)
	require.NotEmpty(t, stored)
	last := stored[len(stored)-1]
	return automations.OnEventInput{ContactID: contactID, Event: automations.Event{Action: last.Action, SourceID: *last.SourceID, OccurredAt: last.OccurredAt}}
}

// tagged is contact.tagged of the Tag for the Contact.
func tagged(contactID int64, tag string) *contactevents.ContactTagChange {
	return &contactevents.ContactTagChange{Action: systemevent.ContactTagged, WorkspaceID: fixtures.OrScenariosID, ContactID: contactID, Tag: tag}
}

// A Trigger on contact.tagged where tag is trial enrolls on that Tag only: another Tag enrolls no
// one and is not a skipped entry (ADR 0133).
func TestATriggerFilterOnTheTagEnrollsOnThatTagOnly(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.OrScenariosID)
	id := int64(fixtures.AutomationFilteredOnTagID)
	onTrial, onVip := contactIn(t, s, fixtures.ContactOrScenariosBeaID), contactIn(t, s, fixtures.ContactOrScenariosCydID)

	handStored(t, env, onVip.ID, systemevent.ContactTagged, tagged(onVip.ID, "vip"))
	handStored(t, env, onTrial.ID, systemevent.ContactTagged, tagged(onTrial.ID, "trial"))

	onVipRuns := runsOf(t, env, id, onVip.ID)
	assert.Empty(t, onVipRuns, "another Tag enrolls no one")
	onVipSkipped := skippedOf(t, env, id, onVip.ID)
	assert.Empty(t, onVipSkipped, "a filter miss is no skipped entry")
	onTrialRuns := runsOf(t, env, id, onTrial.ID)
	triggers := lo.Map(onTrialRuns, func(r *ent.AutomationRun, _ int) string { return lo.FromPtr(r.EventAction) })
	assert.Equal(t, []string{systemevent.ContactTagged}, triggers)
}

// filteredOrderCompleted is the action AutomationFilteredOnStatus starts on.
const filteredOrderCompleted = "filtered_order_completed"

// A Trigger on filtered_order_completed, the action AutomationFilteredOnStatus starts on, where status is paid enrolls on a paid order and not on a failed
// one.
func TestATriggerFilterOnAPropertyEnrollsOnAMatchingEventOnly(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.OrScenariosID)
	id := int64(fixtures.AutomationFilteredOnStatusID)
	paid, failed := contactIn(t, s, fixtures.ContactOrScenariosBeaID), contactIn(t, s, fixtures.ContactOrScenariosCydID)
	order := func(contactID int64, status string) *events.CollectedEvent {
		return &events.CollectedEvent{WorkspaceID: fixtures.OrScenariosID, ContactID: contactID, Action: filteredOrderCompleted,
			Properties: map[string]any{"status": status}, OccurredAt: time.Now()}
	}

	handStored(t, env, failed.ID, filteredOrderCompleted, order(failed.ID, "failed"))
	handStored(t, env, paid.ID, filteredOrderCompleted, order(paid.ID, "paid"))

	failedRuns := runsOf(t, env, id, failed.ID)
	assert.Empty(t, failedRuns)
	failedSkipped := skippedOf(t, env, id, failed.ID)
	assert.Empty(t, failedSkipped)
	paidRuns := runsOf(t, env, id, paid.ID)
	statuses := lo.Map(paidRuns, func(r *ent.AutomationRun, _ int) any { return r.EventProperties["status"] })
	assert.Equal(t, []any{"paid"}, statuses)
}

// Fixtures: one Automation starts on filtered_order_completed and two on list_filter_order_completed,
// each with a filter that an order with no properties fails.
func TestAnEventRunsTheSameQueriesForOneTriggerFilterAndSeveral(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.OrScenariosID)
	const buyer = fixtures.ContactOrScenariosBeaID
	const sharedAction = "list_filter_order_completed"
	order := func(action string) automations.OnEventInput {
		// test writes: a Trigger filter runs on the stored Event
		require.NoError(t, env.Bus.Publish(t.Context(), &events.CollectedEvent{
			WorkspaceID: fixtures.OrScenariosID, ContactID: buyer, Action: action, OccurredAt: time.Now(),
		}))
		return lastStored(t, env, buyer, action)
	}
	one, several := order(filteredOrderCompleted), order(sharedAction)
	steps := testhelper.Module[*automations.StepExecution](env)
	n := testhelper.CountQueries(env)

	require.NoError(t, steps.OnEvent(t.Context(), s, one))
	oneQueries := n.Swap(0)
	require.NoError(t, steps.OnEvent(t.Context(), s, several))
	severalQueries := n.Load()

	assert.Positive(t, oneQueries)
	assert.Equal(t, oneQueries, severalQueries)
}

func TestAListFilterOnlyEnrollsOnTheArrivingEvent(t *testing.T) {
	env := testhelper.Setup(t)
	const action = "list_filter_order_completed"
	const together = fixtures.AutomationOneQualifyingProductID
	const independent = fixtures.AutomationIndependentProductMatchesID
	const buyer = fixtures.ContactOrScenariosBeaID
	now := env.FixturesNow()
	order := func(at time.Time, products ...map[string]any) *events.CollectedEvent {
		return &events.CollectedEvent{
			WorkspaceID: fixtures.OrScenariosID, ContactID: buyer, Action: action,
			Properties: map[string]any{"products": products}, OccurredAt: at,
		}
	}
	y1 := map[string]any{"sku": "Y", "quantity": 1}
	y2 := map[string]any{"sku": "Y", "quantity": 2}
	z3 := map[string]any{"sku": "Z", "quantity": 3}

	// The buyer already has a matching purchase from yesterday in the Event history.
	handStored(t, env, buyer, action, order(now, y1, z3))
	missed := runsOf(t, env, together, buyer)
	skipped := skippedOf(t, env, together, buyer)
	splitMatches := runsOf(t, env, independent, buyer)
	triggers := lo.Map(splitMatches, func(r *ent.AutomationRun, _ int) string { return lo.FromPtr(r.EventAction) })
	assert.Empty(t, missed)
	assert.Empty(t, skipped)
	assert.Equal(t, []string{action}, triggers)

	handStored(t, env, buyer, action, order(now.Add(time.Second), z3, y2))
	runs := runsOf(t, env, together, buyer)
	enrolledProducts := lo.Map(runs, func(r *ent.AutomationRun, _ int) any { return r.EventProperties["products"] })
	products, err := json.Marshal(enrolledProducts)
	require.NoError(t, err)
	assert.JSONEq(t, `[[{"sku":"Z","quantity":3},{"sku":"Y","quantity":2}]]`, string(products))
}
