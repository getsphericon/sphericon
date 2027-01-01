package external_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestExternalAutomationKeepsListFiltersOnExitGoalAndWaitMatchers(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	ctx := t.Context()
	filter := testhelper.ConditionInput[externalapi.EventFilterInput](t, paidOrderFilter)
	wait := testhelper.ExternalWaitForEvent(t, `{"type":"wait_for_event","name":"purchase","timeoutSeconds":60,
		"awaits":{"kind":"event","matchers":[{"selection":{"kind":"customer","action":"order.completed"}}]},
		"arrived":{"steps":[]},"timedOut":{"steps":[]}}`)
	purchases := wait.Awaits.OneOf.AwaitedEventInput.Matchers
	purchases[0].Filter = externalapi.NewOptEventFilterInput(filter)
	exit := testhelper.ExternalExitMatcher("order.cancelled", filter)
	paid := testhelper.ExternalMatcher("order.paid", filter)

	// The answer is the Automation read back from storage.
	created, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name: "Purchase matchers", Trigger: testhelper.ExternalTrigger("order.placed"),
		ExitEvents: []externalapi.AutomationExitMatcherInput{exit},
		GoalEvent:  externalapi.NewOptNilEventMatcherInput(paid),
		Steps:      externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(wait)),
	}, externalapi.AutomationsCreateParams{})

	require.NoError(t, err)
	draft := created.Response.Draft.Value
	exits := testhelper.JSONOfEach(t, draft.ExitEvents)
	goal := testhelper.JSONOf(t, &draft.GoalEvent)
	types := stepTypes(draft.Steps.Steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.WaitForEventStepAutomationStepSum}, types)
	matchers := draft.Steps.Steps[0].OneOf.WaitForEventStep.Awaits.OneOf.AwaitedEvent.Matchers
	awaited := testhelper.JSONOfEach(t, matchers)
	wantExits := testhelper.JSONOfEach(t, []externalapi.AutomationExitMatcherInput{exit})
	wantGoal := testhelper.JSONOf(t, &paid)
	wantAwaited := testhelper.JSONOfEach(t, purchases)
	assert.JSONEq(t, wantExits, exits)
	assert.JSONEq(t, wantGoal, goal)
	assert.JSONEq(t, wantAwaited, awaited)
	assertStoredAutomation(t, env, &created.Response, "Purchase matchers")
}
