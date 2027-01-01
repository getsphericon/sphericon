package automations_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

// A Branch path's and a Wait for event's Condition test the Event an earlier Wait for event arrived
// on, which the Enrollment keeps under its name (ADR 0136), by a property test whose subject is
// `awaited` (ADR 0181).

// The Steps of the versions the save tests write.
var (
	purchaseID = automationstep.MustParseID("6b1e4d7f-9c2d-4f4b-8a8e-000000000001")
	reviewID   = automationstep.MustParseID("6b1e4d7f-9c2d-4f4b-8a8e-000000000002")
	judgeID    = automationstep.MustParseID("6b1e4d7f-9c2d-4f4b-8a8e-000000000003")
)

// awaitedOver100 is a test that the property total of the Event the Wait for event name arrived on
// is over 100.
func awaitedOver100(t *testing.T, name string) string {
	t.Helper()
	return awaitedProperty(t, name, "total", siteapi.NewNumberTestInputEventPropertyTestInputSum(siteapi.NumberTestInput{
		Kind: siteapi.NumberTestInputKindNumber, Operator: siteapi.NumberOperatorGt, Value: 100,
	}))
}

// awaitedProperty is a test of the property key of the Event the Wait for event name arrived on.
func awaitedProperty(t *testing.T, name, key string, test siteapi.EventPropertyTestInputSum) string {
	t.Helper()
	return testhelper.JSONOf(t, &siteapi.BranchPropertyLeafInput{
		Kind: siteapi.BranchPropertyLeafInputKindProperty,
		Of: siteapi.BranchPropertySourceInput{OneOf: siteapi.NewAwaitedSourceInputBranchPropertySourceInputSum(siteapi.AwaitedSourceInput{
			Kind: siteapi.AwaitedSourceInputKindAwaited, Name: siteapi.StepName(name),
		})},
		Key: key, Test: siteapi.EventPropertyTestInput{OneOf: test},
	})
}

// waitNamed is the Wait for event id, named name, for an order.created, its Condition the leaves
// written as JSON (none for no Condition), its `arrived` path holding the Steps given.
func waitNamed(t *testing.T, id automationstep.ID, name string, cond []string, arrived ...automationstep.Step) automationstep.Step {
	t.Helper()
	awaits := automationstep.AwaitedEvent{Matchers: []eventmatcher.Matcher{{Action: awaitedAction}}}
	if len(cond) > 0 {
		awaits.Condition = waitCondition(t, cond...)
	}
	return automationstep.Step{ID: id, Payload: automationstep.WaitForEvent{
		Name: name, TimeoutSeconds: int(waitTimeout / time.Second), Awaits: awaits,
		Arrived: automationstep.Root(arrived...), TimedOut: automationstep.Root(),
	}}
}

// judging is the Branch judgeID whose one path holds the leaves written as JSON.
func judging(t *testing.T, leaves ...string) automationstep.Step {
	t.Helper()
	return automationstep.Step{ID: judgeID, Payload: automationstep.Branch{
		Paths:     []automationstep.BranchPath{{Condition: conditiontree.Branch{Group: groupOf(t, leaves...)}, Steps: []automationstep.Step{}}},
		Otherwise: automationstep.Root(),
	}}
}

// A Branch or a Wait for event may test the Event of a Wait for event that can come before it: one
// earlier in its path, or one whose `arrived` path holds it.
func TestATestOfTheAwaitedEventNamesAWaitForEventBeforeIt(t *testing.T) {
	env := testhelper.Setup(t)
	for name, steps := range map[string]automationstep.Path{
		"a Branch after the Wait for event": automationstep.Root(
			waitNamed(t, purchaseID, "purchase", nil), judging(t, awaitedOver100(t, "purchase"))),
		"a Branch on the Wait for event's arrived path": automationstep.Root(
			waitNamed(t, purchaseID, "purchase", nil, judging(t, awaitedOver100(t, "purchase")))),
		"a later Wait for event's Condition": automationstep.Root(
			waitNamed(t, purchaseID, "purchase", nil), waitNamed(t, reviewID, "review", []string{awaitedOver100(t, "purchase")})),
	} {
		t.Run(name, func(t *testing.T) {
			err := saveVersion(t, env, steps)

			require.NoError(t, err)
		})
	}
}

// A save is refused, naming the Step, when a test of the awaited Event names no Wait for event that
// can come before the Branch or the Wait for event holding it: a later one, the Wait for event
// itself, or none of the version; or names one on an open or a click, which keeps no copy (ADR
// 0136).
func TestATestOfTheAwaitedEventNamingNoWaitForEventBeforeItIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	for name, c := range map[string]struct {
		steps automationstep.Path
		names string
	}{
		"a Branch before the Wait for event": {
			automationstep.Root(judging(t, awaitedOver100(t, "purchase")), waitNamed(t, purchaseID, "purchase", nil)),
			"step " + judgeID.String() + ` (branch): path 1: the awaited event test names "purchase", which is no wait for event before the branch`,
		},
		"a Branch naming no Wait for event of the version": {
			automationstep.Root(waitNamed(t, purchaseID, "purchase", nil), judging(t, awaitedOver100(t, "refund"))),
			"step " + judgeID.String() + ` (branch): path 1: the awaited event test names "refund", which is no wait for event before the branch`,
		},
		"a Wait for event naming itself": {
			automationstep.Root(waitNamed(t, purchaseID, "purchase", []string{awaitedOver100(t, "purchase")})),
			"step " + purchaseID.String() + ` (wait_for_event): the condition: the awaited event test names "purchase", which is no wait for event before it`,
		},
		"a Branch naming a wait for an open, which keeps no Event": {
			automationstep.Root(emailStep(emailID), waitingFor(emailID, conditiontree.MessageOpened), judging(t, awaitedOver100(t, "welcome_open"))),
			"step " + judgeID.String() + ` (branch): path 1: the awaited event test names "welcome_open", a wait for an open or a click, which keeps no event`,
		},
		"a Wait for event naming a wait for a click": {
			automationstep.Root(emailStep(emailID), waitingFor(emailID, conditiontree.MessageClicked), waitNamed(t, purchaseID, "purchase", []string{awaitedOver100(t, "welcome_open")})),
			"step " + purchaseID.String() + ` (wait_for_event): the condition: the awaited event test names "welcome_open", a wait for an open or a click, which keeps no event`,
		},
		"a Wait for event naming a later one": {
			automationstep.Root(waitNamed(t, purchaseID, "purchase", []string{awaitedOver100(t, "review")}), waitNamed(t, reviewID, "review", nil)),
			"step " + purchaseID.String() + ` (wait_for_event): the condition: the awaited event test names "review", which is no wait for event before it`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := saveVersion(t, env, c.steps)

			require.ErrorIs(t, err, automations.ErrInvalidStep)
			require.ErrorContains(t, err, c.names)
		})
	}
}

// recordOf is the Enrollment's record of the Step the version's root path holds at i.
func (f awaitedFlow) recordOf(t *testing.T, runID int64, i int) (*ent.AutomationStepRecord, automationstep.Step) {
	t.Helper()
	ctx, s := t.Context(), scoped.New(f.env.DB, fixtures.OrScenariosID)
	m := testhelper.Module[*automations.Module](f.env)
	live, err := m.Get(ctx, s, f.automationID)
	require.NoError(t, err)
	version, _ := versioneddefinition.LiveAndDraft(live)
	st := version.Steps.Steps[i]
	record, err := f.env.Unscoped.AutomationStepRecord.Query().
		Where(automationsteprecord.RunID(runID), automationsteprecord.StepID(st.ID)).
		Only(ctx)
	require.NoError(t, err, "one record of the Step")
	return record, st
}

// A Branch testing that the awaited order's total is over 100 routes an order of 150 to its path and
// one of 50 to `otherwise`; after `timed_out` there is no copy, the test fails and `otherwise` is
// taken. The Step record keeps each path's outcome, never the value tested.
func TestABranchRoutesByTheAwaitedEvent(t *testing.T) {
	for name, c := range map[string]struct {
		runID   int64
		wait    time.Duration
		listed  bool
		outcome conditiontree.Truth
	}{
		"an order of 150": {fixtures.AutomationRunArrivedJudged150ID, 0, true, conditiontree.TruthTrue},
		"an order of 50":  {fixtures.AutomationRunArrivedJudged50ID, 0, false, conditiontree.TruthFalse},
		"no order":        {fixtures.AutomationRunAwaitedJudgedID, waitTimeout, false, conditiontree.TruthFalse},
	} {
		t.Run(name, func(t *testing.T) {
			f := awaitFlow(t, c.runID)
			runID := f.runID

			f.clock.Advance(c.wait)
			f.run(t)

			record, st := f.recordOf(t, runID, 1)
			b := st.Payload.(automationstep.Branch)
			took := lo.FromPtr(record.PathID)
			want := lo.Ternary(c.listed, b.Paths[0].ID, b.Otherwise.ID)
			assert.Equal(t, want, took)
			assert.Equal(t, map[automationstep.ID]conditiontree.Truth{b.Paths[0].ID: c.outcome}, record.PathOutcomes)
		})
	}
}

// A Wait for event whose Condition tests the order an earlier Wait for event arrived on takes
// `arrived` only when the test holds: after an order of 150 a review takes `arrived`, after one of 50
// the review leaves the Enrollment waiting.
func TestAWaitForEventsConditionReadsTheEarlierAwaitedEvent(t *testing.T) {
	const reviewed = "review.posted"
	for name, c := range map[string]struct {
		runID   int64
		arrived bool
	}{
		"an order of 150": {fixtures.AutomationRunArrivedReviewed150ID, true},
		"an order of 50":  {fixtures.AutomationRunArrivedReviewed50ID, false},
	} {
		t.Run(name, func(t *testing.T) {
			f := awaitFlow(t, c.runID)
			contact, runID := f.contact, f.runID

			f.clock.Advance(time.Minute)
			// test writes: the review's arrival is the operation under test: it wakes the second Wait for event
			handStored(t, f.env, contact.ID, reviewed, collected(contact.ID, reviewed, f.clock.Now(), map[string]any{"stars": 5}))

			record, st := f.recordOf(t, runID, 1)
			took := lo.FromPtr(record.PathID)
			want := lo.Ternary(c.arrived, st.Payload.(automationstep.WaitForEvent).Arrived.ID, automationstep.ID{})
			assert.Equal(t, want, took)
		})
	}
}
