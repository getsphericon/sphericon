package automations_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/samber/lo"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

func awaitedProductList(name string) string {
	return fmt.Sprintf(`{"kind":"property","of":{"kind":"awaited","name":%q},"key":"products","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"sku","test":{"kind":"text","operator":"eq","value":"Y"}}]}}}`, name)
}

func TestAnAwaitedListTestRefusesAnIneligibleSourceAtItsEntry(t *testing.T) {
	env := testhelper.Setup(t)
	group := func(name string) string {
		return `{"kind":"group","combinator":"or","not":true,"entries":[` + awaitedProductList(name) + `]}`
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

			require.ErrorIs(t, err, automations.ErrInvalidStep)
			assert.Contains(t, refusedFields(t, err), tc.field)
		})
	}
}

func TestBranchAndWaitForEventTestTheOriginalAndSavedEventLists(t *testing.T) {
	const started, reviewed = "list_test_started", "list_test_reviewed"
	const triggerHasZ = `{"kind":"property","of":{"kind":"trigger"},"key":"products","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"sku","test":{"kind":"text","operator":"eq","value":"Z"}}]}}}`
	for _, tc := range []struct {
		name              string
		trigger, purchase string
		matches           bool
	}{
		{name: "each test reads its own source", trigger: "Z", purchase: "Y", matches: true},
		{name: "the lists are reversed", trigger: "Y", purchase: "Z"},
		{name: "only the arrival has the matching list", trigger: "Y", purchase: "Y"},
		{name: "there is no saved purchase", trigger: "Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env, clock := awaitedEnv(t)
			ctx, s := t.Context(), env.DB.Scoped(fixtures.OrScenariosID)
			m := testhelper.Module[*automations.Module](env)
			contact := contactIn(t, s, fixtures.ContactOrScenariosBeaID)

			productTests := []string{triggerHasZ, awaitedProductList("purchase")}
			review := automationstep.Step{ID: reviewID, Payload: automationstep.WaitForEvent{
				Name: "review", TimeoutSeconds: int(waitTimeout / time.Second),
				Awaits: automationstep.AwaitedEvent{
					Matchers: []eventmatcher.Matcher{{Action: reviewed}}, Condition: waitCondition(t, productTests...),
				},
				Arrived: automationstep.Root(), TimedOut: automationstep.Root(),
			}}
			steps := automationstep.Root(waitNamed(t, purchaseID, "purchase", nil), judging(t, productTests...), review)
			draft, err := m.Create(ctx, s, automations.CreateInput{
				Name: "Checks the original order and purchase", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: started}}, Steps: &steps,
			})
			require.NoError(t, err)
			_, err = m.Publish(ctx, s, draft.ID, draft.Revision)
			require.NoError(t, err)

			flow := awaitedFlow{env: env, automationID: draft.ID}
			execute := env.Steps()
			emit := func(action, sku string) {
				handStored(t, env, contact.ID, action, collected(contact.ID, action, clock.Now(), map[string]any{
					"products": []map[string]any{{"sku": sku}},
				}))
			}
			// test writes: the three Events enter the Enrollment and try to take each wait's arrived path.
			emit(started, tc.trigger)
			runID := onlyRun(t, env, draft.ID, contact.ID).ID
			require.NoError(t, execute.Step(ctx, s, runID, purchaseID))
			if tc.purchase == "" {
				clock.Advance(waitTimeout)
				require.NoError(t, execute.Step(ctx, s, runID, purchaseID))
			} else {
				clock.Advance(time.Minute)
				emit(awaitedAction, tc.purchase)
			}
			require.NoError(t, execute.Step(ctx, s, runID, judgeID))
			require.NoError(t, execute.Step(ctx, s, runID, reviewID))
			branchRecord, branch := flow.recordOf(t, runID, 1)
			payload := branch.Payload.(automationstep.Branch)
			want := payload.Otherwise.ID
			if tc.matches {
				want = payload.Paths[0].ID
			}
			assert.Equal(t, want, lo.FromPtr(branchRecord.PathID))

			clock.Advance(time.Minute)
			emit(reviewed, "Y")
			waitRecord, wait := flow.recordOf(t, runID, 2)
			if tc.matches {
				assert.Equal(t, wait.Payload.(automationstep.WaitForEvent).Arrived.ID, lo.FromPtr(waitRecord.PathID))
			} else {
				assert.Nil(t, waitRecord.PathID)
			}
		})
	}
}
