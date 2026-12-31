package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The matchers of an exit, of the goal and of a Wait for event hold every kind of test a Trigger's
// filter does, the list test included.
func TestSiteAutomationsCreateKeepsListFiltersOnExitGoalAndWaitMatchers(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	filter := testhelper.ConditionInput[siteapi.EventFilterInput](t, eventFilterOfEveryTest)
	form := fakeNewAutomationForm(gofakeit.New(1))
	form.ExitEvents = []siteapi.AutomationExitMatcherInput{testhelper.SiteExitMatcher("order.cancelled", filter)}
	form.GoalEvent = siteapi.NewOptNilEventMatcherInput(testhelper.SiteMatcher("order.paid", filter))
	form.Steps = testhelper.SitePathEdit(testhelper.SiteWaitForEvent(t, `{"type":"wait_for_event","name":"purchase","timeoutSeconds":60,
		"awaits":{"kind":"event","matchers":[{"selection":{"kind":"customer","action":"order.completed"},"filter":`+eventFilterOfEveryTest+`}]},
		"arrived":{"steps":[]},"timedOut":{"steps":[]}}`))

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	draft := created.Draft.Value
	require.Equal(t, []siteapi.AutomationStepSumType{siteapi.WaitForEventStepAutomationStepSum}, stepTypes(draft.Steps.Steps))
	exits := testhelper.JSONOfEach(t, draft.ExitEvents)
	goal := testhelper.JSONOf(t, &draft.GoalEvent)
	awaited := testhelper.JSONOfEach(t, draft.Steps.Steps[0].OneOf.WaitForEventStep.Awaits.OneOf.AwaitedEvent.Matchers)
	assert.JSONEq(t, `[{"selection":{"kind":"customer","action":"order.cancelled"},"filter":`+eventFilterOfEveryTest+`}]`, exits)
	assert.JSONEq(t, `{"selection":{"kind":"customer","action":"order.paid"},"filter":`+eventFilterOfEveryTest+`}`, goal)
	assert.JSONEq(t, `[{"selection":{"kind":"customer","action":"order.completed"},"filter":`+eventFilterOfEveryTest+`}]`, awaited)
}

// The goal's list test holds no list test inside it either: the refusal names its path, and the draft
// stays with no goal.
func TestSiteAutomationsUpdateRefusesANestedListFilterOfTheGoal(t *testing.T) {
	env := testhelper.Setup(t)
	filter := filterNesting(t, nestedListTest)
	dora := env.SiteActorVia(t, fixtures.DrafteryOwnerDoraEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		body["goalEvent"].(map[string]any)["filter"] = filter
	})))
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.DrafteryID), AutomationID: eid(fixtures.AutomationDrafteryEditedID)}
	form := fakeAutomationForm(gofakeit.New(1))
	form.GoalEvent = siteapi.NewOptNilEventMatcherInput(testhelper.SiteMatcher("order.paid"))

	_, err := dora.SiteAutomationsUpdate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "goalEvent.filter.entries[1].entries[0].test.filter.entries[0].entries[0].test")
	assertDrafteryEditedKept(t, env)
}
