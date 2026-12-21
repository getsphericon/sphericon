package site_test

import (
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// statusIs is the Event filter whose one test is that the Event's status is value.
func statusIs(value string) string {
	return `{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"status","test":{"kind":"text","operator":"eq","value":"` + value + `"}}]}`
}

// Exit and goal events are Event matchers (ADR 0133), read on each version and written to the
// draft (#751, ADR 0065): the live version keeps its own, an explicit null removes the goal, an
// omitted list is kept, and an exit and the goal may share an action with each other and with the
// Trigger.
func TestSiteAutomationExitAndGoalEventsWriteTheDraft(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: idStr(fixtures.AutomationPaymentRecoveryID)}
	cancelled := testhelper.ConditionInput[siteapi.EventFilterInput](t, statusIs("cancelled"))
	paid := testhelper.ConditionInput[siteapi.EventFilterInput](t, statusIs("paid"))

	edited, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		ExitEvents: []siteapi.AutomationExitMatcherInput{testhelper.SiteExitMatcher("payment_failed"), testhelper.SiteExitMatcher("order.closed", cancelled)},
		GoalEvent:  siteapi.NewOptNilEventMatcherInput(testhelper.SiteMatcher("order.closed", paid)),
	}, params)
	require.NoError(t, err)
	noGoal := siteapi.OptNilEventMatcherInput{}
	noGoal.SetToNull()
	cleared, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{GoalEvent: noGoal}, params)
	require.NoError(t, err)

	liveExits := testhelper.JSONOfEach(t, edited.Live.Value.ExitEvents)
	assert.JSONEq(t, `[{"selection":{"kind":"customer","action":"account_closed"}},{"selection":{"kind":"customer","action":"plan_downgraded"}},{"selection":{"kind":"system","action":"`+systemevent.MessageClicked+`"}}]`, liveExits)
	liveGoal := testhelper.JSONOf(t, &edited.Live.Value.GoalEvent)
	assert.JSONEq(t, `{"selection":{"kind":"customer","action":"payment_succeeded"}}`, liveGoal)
	draftExits := testhelper.JSONOfEach(t, edited.Draft.Value.ExitEvents)
	assert.JSONEq(t, `[{"selection":{"kind":"customer","action":"payment_failed"}},{"selection":{"kind":"customer","action":"order.closed"},"filter":`+statusIs("cancelled")+`}]`, draftExits)
	draftGoal := testhelper.JSONOf(t, &edited.Draft.Value.GoalEvent)
	assert.JSONEq(t, `{"selection":{"kind":"customer","action":"order.closed"},"filter":`+statusIs("paid")+`}`, draftGoal)
	assert.True(t, cleared.Draft.Value.GoalEvent.Null, "null removes the goal event")
	keptExits := testhelper.JSONOfEach(t, cleared.Draft.Value.ExitEvents)
	assert.JSONEq(t, draftExits, keptExits, "an omitted list is kept")
}

// An exit's or the goal's filter says which Event, never which Contact: a test of the Contact is
// refused with a 400 naming the leaf's path (ADR 0148, ADR 0181).
func TestSiteEndingFilterRefusesATestOfTheContactByItsPath(t *testing.T) {
	const leaf = `{"kind":"tag","name":"vip","operator":"has"}`
	for _, tc := range []struct {
		name string
		edit func(body map[string]any, filter map[string]any)
		path string
	}{
		{"in an exit", func(body, filter map[string]any) {
			body["exitEvents"] = []any{map[string]any{"selection": map[string]any{"kind": "customer", "action": "order.closed"}, "filter": filter}}
		}, "/exitEvents/0/filter/entries/1/entries/0"},
		{"in the goal", func(body, filter map[string]any) {
			body["goalEvent"] = map[string]any{"selection": map[string]any{"kind": "customer", "action": "order.closed"}, "filter": filter}
		}, "/goalEvent/filter/entries/1/entries/0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			edited := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
				tc.edit(body, filterNesting(t, leaf))
			})))

			_, err := edited.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{Name: "Misplaced", Trigger: testhelper.SiteTrigger("order.placed")},
				siteapi.SiteAutomationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{tc.path}, slices.Collect(maps.Keys(testhelper.FieldDetails(refused.Errors))))
		})
	}
}

// A goal's filter that names a Tag the Workspace lacks is refused: it would never match.
func TestSiteGoalFilterRefusesAnUnknownTag(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	unknown := testhelper.ConditionInput[siteapi.EventFilterInput](t,
		`{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"tag","test":{"kind":"text","operator":"eq","value":"no-such-tag"}}]}`)

	_, err := c.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{Name: "Named", Trigger: testhelper.SiteTrigger("order.placed"),
		GoalEvent: siteapi.NewOptNilEventMatcherInput(testhelper.SiteMatcher(systemevent.ContactTagged, unknown))},
		siteapi.SiteAutomationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), `"no-such-tag"`)
}

// An exit or goal event is a closed object (ADR 0148): a property the contract does not declare is
// a 400 naming its path.
func TestSiteEndingRefusesAPropertyTheContractDoesNotDeclare(t *testing.T) {
	env := testhelper.Setup(t)
	edited := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		body["exitEvents"] = []any{map[string]any{"selection": map[string]any{"kind": "customer", "action": "order.closed"}, "kind": "event"}}
	})))

	_, err := edited.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{Name: "Typo", Trigger: testhelper.SiteTrigger("order.placed")},
		siteapi.SiteAutomationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{unknownProperty}, testhelper.FieldDetails(refused.Errors)["/exitEvents/0/kind"])
}

func TestSiteScopedUnsubscribeExitRoundTrips(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	const exit = `[{"selection":{"kind":"system","action":"email.unsubscribed"},"coversAutomationEmail":true}]`

	scopedExit := testhelper.SiteExitMatcher(systemevent.EmailUnsubscribed)
	scopedExit.CoversAutomationEmail = siteapi.NewOptBool(true)
	// test writes: the API stores the scoped exit on the authored draft.
	created, err := c.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{
		Name: "Scoped exit", Trigger: testhelper.SiteTrigger("order.placed"),
		ExitEvents: []siteapi.AutomationExitMatcherInput{scopedExit},
		Steps:      testhelper.SitePathEdit(siteapi.EndStepInput{}),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	require.False(t, created.Draft.Null)
	draftExits := testhelper.JSONOfEach(t, created.Draft.Value.ExitEvents)
	assert.JSONEq(t, exit, draftExits)

	// test writes: publishing carries the scoped exit into the live version.
	published, err := c.SiteAutomationsPublish(t.Context(), &siteapi.RevisionInput{Revision: created.Revision},
		siteapi.SiteAutomationsPublishParams{WorkspaceID: workspaceID, AutomationID: created.ID})
	require.NoError(t, err)
	require.False(t, published.Live.Null)
	liveExits := testhelper.JSONOfEach(t, published.Live.Value.ExitEvents)
	assert.JSONEq(t, `[{"selection":{"kind":"system","action":"email.unsubscribed","channels":["email"]},"coversAutomationEmail":true}]`, liveExits)
}
