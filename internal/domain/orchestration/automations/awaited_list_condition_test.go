package automations_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

func awaitedProductList(t *testing.T, name string) string {
	t.Helper()
	sku := siteapi.ElementPropertyLeafInput{
		Kind: siteapi.ElementPropertyLeafInputKindProperty, Key: siteapi.NewOptString("sku"),
		Test: siteapi.PropertyTestInput{OneOf: siteapi.NewTextTestInputPropertyTestInputSum(siteapi.TextTestInput{
			Kind: siteapi.TextTestInputKindText, Operator: siteapi.TextOperatorEq, Value: "Y",
		})},
	}
	return awaitedProperty(t, name, "products", siteapi.NewListTestInputEventPropertyTestInputSum(siteapi.ListTestInput{
		Kind: siteapi.ListTestInputKindList,
		Filter: siteapi.ElementFilterInput{
			Kind: siteapi.ElementFilterInputKindGroup, Combinator: siteapi.ConditionCombinatorAnd,
			Entries: []siteapi.ElementFilterNodeInput{{OneOf: siteapi.NewElementPropertyLeafInputElementFilterNodeInputSum(sku)}},
		},
	}))
}

func TestAnAwaitedListTestRefusesAnIneligibleSourceAtItsEntry(t *testing.T) {
	env := testhelper.Setup(t)
	group := func(name string) string {
		return testhelper.Document(t, conditiontree.Group{
			Kind: conditiontree.KindGroup, Combinator: conditiontree.Or, Not: true,
			Entries: []json.RawMessage{json.RawMessage(awaitedProductList(t, name))},
		})
	}
	for _, tc := range []struct {
		name  string
		path  automationstep.Path
		field string
	}{
		{
			name:  "later wait",
			path:  automationstep.Root(judging(t, group("purchase")), waitNamed(t, purchaseID, "purchase", nil)),
			field: "steps.steps[0].paths[0].condition.entries[0].entries[0].of.name",
		},
		{
			name:  "wait naming itself",
			path:  automationstep.Root(waitNamed(t, purchaseID, "purchase", []string{group("purchase")})),
			field: "steps.steps[0].awaits.condition.entries[0].entries[0].of.name",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := saveVersion(t, env, tc.path)

			fields := refusedFields(t, err)

			require.ErrorIs(t, err, automations.ErrInvalidStep)
			assert.Contains(t, fields, tc.field)
		})
	}
}

func TestBranchAndWaitForEventMatchTheOriginalAndSavedEventLists(t *testing.T) {
	// test writes: the Events enter the Automation and take both waits' arrived paths.
	flow, runID := tryEventLists(t, "Z", "Y")
	branchRecord, branch := flow.recordOf(t, runID, 1)
	waitRecord, wait := flow.recordOf(t, runID, 2)

	assert.Equal(t, branch.Payload.(automationstep.Branch).Paths[0].ID, lo.FromPtr(branchRecord.PathID))
	assert.Equal(t, wait.Payload.(automationstep.WaitForEvent).Arrived.ID, lo.FromPtr(waitRecord.PathID))
}

func TestBranchAndWaitForEventRequireBothEventListsToMatch(t *testing.T) {
	for _, tc := range []struct {
		name              string
		trigger, purchase string
	}{
		{name: "the lists are reversed", trigger: "Y", purchase: "Z"},
		{name: "only the arrival has the matching list", trigger: "Y", purchase: "Y"},
		{name: "there is no saved purchase", trigger: "Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// test writes: the Events enter the Automation but do not qualify for the Branch or the later Wait.
			flow, runID := tryEventLists(t, tc.trigger, tc.purchase)
			branchRecord, branch := flow.recordOf(t, runID, 1)
			waitRecord, _ := flow.recordOf(t, runID, 2)

			assert.Equal(t, branch.Payload.(automationstep.Branch).Otherwise.ID, lo.FromPtr(branchRecord.PathID))
			assert.Nil(t, waitRecord.PathID)
		})
	}
}

// test writes: the trigger enters the Automation, and the purchase and review try to satisfy each wait.
func tryEventLists(t *testing.T, triggerSKU, purchaseSKU string) (flow awaitedFlow, runID int64) {
	t.Helper()
	// Committed: the Steps run through the run fence, which holds a connection beside the step's own.
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.Committed())
	ctx, s := t.Context(), scoped.New(env.DB, fixtures.OrScenariosID)
	const automationID = fixtures.AutomationChecksEventListsID
	version := liveVersionOf(t, env, automationID)
	flow = awaitedFlow{env: env, automationID: automationID}
	contact := contactIn(t, s, fixtures.ContactOrScenariosBeaID)
	purchase, branch, review := version.Steps.Steps[0], version.Steps.Steps[1], version.Steps.Steps[2]
	execute := env.Steps()
	emit := func(action, sku string) {
		handStored(t, env, contact.ID, action, collected(contact.ID, action, clock.Now(), map[string]any{
			"products": []map[string]any{{"sku": sku}},
		}))
	}

	emit(version.TriggerAction, triggerSKU)
	runID = onlyRun(t, env, automationID, contact.ID).ID
	// test writes: entering the first Wait lets the purchase supply the saved Event tested later.
	require.NoError(t, execute.Step(ctx, s, runID, purchase.ID))
	if purchaseSKU == "" {
		clock.Advance(waitTimeout)
		// test writes: taking the timed-out path leaves no saved Event for the tests that follow.
		require.NoError(t, execute.Step(ctx, s, runID, purchase.ID))
	} else {
		clock.Advance(time.Minute)
		emit(awaitedAction, purchaseSKU)
	}
	// test writes: the Branch chooses the path asserted by the caller.
	require.NoError(t, execute.Step(ctx, s, runID, branch.ID))
	// test writes: entering the second Wait records whether the review Event can take its arrived path.
	require.NoError(t, execute.Step(ctx, s, runID, review.ID))
	clock.Advance(time.Minute)
	emit("list_test_reviewed", "Y")
	return flow, runID
}
