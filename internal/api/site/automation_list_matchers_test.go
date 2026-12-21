package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteAutomationKeepsListFiltersOnExitGoalAndWaitMatchers(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	filter := testhelper.ConditionInput[siteapi.EventFilterInput](t, eventFilterOfEveryTest)
	wait := `{"type":"wait_for_event","name":"purchase","timeoutSeconds":60,
		"awaits":{"kind":"event","matchers":[{"selection":{"kind":"customer","action":"order.completed"},"filter":` + eventFilterOfEveryTest + `}]},
		"arrived":{"steps":[]},"timedOut":{"steps":[]}}`

	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Purchase matchers", Trigger: testhelper.SiteTrigger("order.placed"),
		ExitEvents: []siteapi.AutomationExitMatcherInput{testhelper.SiteExitMatcher("order.cancelled", filter)},
		GoalEvent:  siteapi.NewOptNilEventMatcherInput(testhelper.SiteMatcher("order.paid", filter)),
		Steps:      testhelper.SitePathEdit(testhelper.SiteWaitForEvent(t, wait)),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)

	invalidEdit := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		body["goalEvent"].(map[string]any)["filter"] = filterNesting(t, nestedListTest)
	})))
	_, err = invalidEdit.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		GoalEvent: siteapi.NewOptNilEventMatcherInput(testhelper.SiteMatcher("order.paid", filter)),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceID: workspaceID, AutomationID: created.ID})
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/goalEvent/filter/entries/1/entries/0/test/filter/entries/0/entries/0/test")

	got, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceID: workspaceID, AutomationID: created.ID})

	require.NoError(t, err)
	draft := got.Draft.Value
	exits := testhelper.JSONOfEach(t, draft.ExitEvents)
	goal := testhelper.JSONOf(t, &draft.GoalEvent)
	types := stepTypes(draft.Steps.Steps)
	require.Equal(t, []siteapi.AutomationStepSumType{siteapi.WaitForEventStepAutomationStepSum}, types)
	matchers := draft.Steps.Steps[0].OneOf.WaitForEventStep.Awaits.OneOf.AwaitedEvent.Matchers
	awaited := testhelper.JSONOfEach(t, matchers)
	assert.JSONEq(t, `[{"selection":{"kind":"customer","action":"order.cancelled"},"filter":`+eventFilterOfEveryTest+`}]`, exits)
	assert.JSONEq(t, `{"selection":{"kind":"customer","action":"order.paid"},"filter":`+eventFilterOfEveryTest+`}`, goal)
	assert.JSONEq(t, `[{"selection":{"kind":"customer","action":"order.completed"},"filter":`+eventFilterOfEveryTest+`}]`, awaited)
}
