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
	wait := `{"type":"wait_for_event","name":"purchase","timeoutSeconds":60,
		"awaits":{"kind":"event","matchers":[{"selection":{"kind":"customer","action":"order.completed"},"filter":` + paidOrderFilter + `}]},
		"arrived":{"steps":[]},"timedOut":{"steps":[]}}`

	created, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name: "Purchase matchers", Trigger: testhelper.ExternalTrigger("order.placed"),
		ExitEvents: []externalapi.AutomationExitMatcherInput{testhelper.ExternalExitMatcher("order.cancelled", filter)},
		GoalEvent:  externalapi.NewOptNilEventMatcherInput(testhelper.ExternalMatcher("order.paid", filter)),
		Steps:      externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(testhelper.ExternalWaitForEvent(t, wait))),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)

	got, err := c.AutomationsGet(ctx, externalapi.AutomationsGetParams{AutomationId: created.Response.ID})

	require.NoError(t, err)
	draft := got.Response.Draft.Value
	exits := testhelper.JSONOfEach(t, draft.ExitEvents)
	goal := testhelper.JSONOf(t, &draft.GoalEvent)
	types := stepTypes(draft.Steps.Steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.WaitForEventStepAutomationStepSum}, types)
	matchers := draft.Steps.Steps[0].OneOf.WaitForEventStep.Awaits.OneOf.AwaitedEvent.Matchers
	awaited := testhelper.JSONOfEach(t, matchers)
	assert.JSONEq(t, `[{"selection":{"kind":"customer","action":"order.cancelled"},"filter":`+paidOrderFilter+`}]`, exits)
	assert.JSONEq(t, `{"selection":{"kind":"customer","action":"order.paid"},"filter":`+paidOrderFilter+`}`, goal)
	assert.JSONEq(t, `[{"selection":{"kind":"customer","action":"order.completed"},"filter":`+paidOrderFilter+`}]`, awaited)
}
