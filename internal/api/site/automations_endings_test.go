package site_test

import (
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationversion"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// propertyIs is the Event filter whose one test is that the Event's property key is value.
func propertyIs(key, value string) siteapi.EventFilterInput {
	return siteapi.EventFilterInput{
		Kind: siteapi.EventFilterInputKindGroup, Combinator: siteapi.ConditionCombinatorAnd,
		Entries: []siteapi.EventFilterNodeInput{{OneOf: siteapi.NewFilterPropertyLeafInputEventFilterNodeInputSum(siteapi.FilterPropertyLeafInput{
			Kind: siteapi.FilterPropertyLeafInputKindProperty, Key: key,
			Test: siteapi.EventPropertyTestInput{OneOf: siteapi.NewTextTestInputEventPropertyTestInputSum(siteapi.TextTestInput{
				Kind: siteapi.TextTestInputKindText, Operator: siteapi.TextOperatorEq, Value: value,
			})},
		})}},
	}
}

// The exit and goal events of the fixture Payment recovery's live version.
const (
	paymentRecoveryExits = `[{"selection":{"kind":"customer","action":"account_closed"}},{"selection":{"kind":"customer","action":"plan_downgraded"}},{"selection":{"kind":"system","action":"message.clicked"}}]`
	paymentRecoveryGoal  = `{"selection":{"kind":"customer","action":"payment_succeeded"}}`
)

// Exit and goal events are Event matchers (ADR 0133) written to the draft (#751, ADR 0065): the live
// version keeps its own. An exit and the goal may share an action with each other and with the Trigger.
func TestSiteAutomationsUpdateWritesTheExitAndGoalEventsOfTheDraft(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationPaymentRecoveryID)}
	cancelled := propertyIs("status", "cancelled")
	paid := propertyIs("status", "paid")
	form := &siteapi.SiteUpdateAutomationInput{
		ExitEvents: []siteapi.AutomationExitMatcherInput{testhelper.SiteExitMatcher("payment_failed"), testhelper.SiteExitMatcher("order.closed", cancelled)},
		GoalEvent:  siteapi.NewOptNilEventMatcherInput(testhelper.SiteMatcher("order.closed", paid)),
	}

	updated, err := john.SiteAutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	wantExits := testhelper.JSONOfEach(t, form.ExitEvents)
	wantGoal := testhelper.JSONOf(t, &form.GoalEvent)
	draftExits := testhelper.JSONOfEach(t, updated.Draft.Value.ExitEvents)
	draftGoal := testhelper.JSONOf(t, &updated.Draft.Value.GoalEvent)
	liveExits := testhelper.JSONOfEach(t, updated.Live.Value.ExitEvents)
	liveGoal := testhelper.JSONOf(t, &updated.Live.Value.GoalEvent)
	assert.JSONEq(t, wantExits, draftExits)
	assert.JSONEq(t, wantGoal, draftGoal)
	assert.JSONEq(t, paymentRecoveryExits, liveExits)
	assert.JSONEq(t, paymentRecoveryGoal, liveGoal)
}

// An explicit null removes the goal event, and an omitted list of exits is kept.
func TestSiteAutomationsUpdateRemovesTheGoalAndKeepsTheExits(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationPaymentRecoveryID)}
	form := &siteapi.SiteUpdateAutomationInput{GoalEvent: siteapi.OptNilEventMatcherInput{Set: true, Null: true}}

	updated, err := john.SiteAutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, updated.Draft.Value.GoalEvent.Null)
	draftExits := testhelper.JSONOfEach(t, updated.Draft.Value.ExitEvents)
	assert.JSONEq(t, paymentRecoveryExits, draftExits)
}

// An empty list removes every exit of the draft, and an omitted goal event is kept.
func TestSiteAutomationsUpdateRemovesTheExitsAndKeepsTheGoal(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationPaymentRecoveryID)}
	form := &siteapi.SiteUpdateAutomationInput{ExitEvents: []siteapi.AutomationExitMatcherInput{}}

	_, err := john.SiteAutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	live := env.Unscoped.AutomationVersion.GetX(t.Context(), fixtures.AutomationPaymentRecoveryVersionID)
	draft := env.Unscoped.AutomationVersion.Query().
		Where(automationversion.AutomationID(fixtures.AutomationPaymentRecoveryID), automationversion.IDNEQ(live.ID)).OnlyX(t.Context())
	assert.Empty(t, draft.Exits)
	assert.Equal(t, live.Goal, draft.Goal)
	assert.NotEmpty(t, live.Exits, "the live version keeps its own")
}

// An exit's or the goal's filter says which Event, never which Contact: a test of the Contact is
// refused with a 400 naming the leaf's path (ADR 0148, ADR 0181).
func TestSiteEndingFilterRefusesATestOfTheContactByItsPath(t *testing.T) {
	const leaf = `{"kind":"tag","name":"vip","operator":"has"}`
	for name, tc := range map[string]struct {
		edit func(body map[string]any, ending map[string]any)
		path string
	}{
		"in an exit": {
			func(body, ending map[string]any) { body["exitEvents"] = []any{ending} },
			"exitEvents[0].filter.entries[1].entries[0]",
		},
		"in the goal": {
			func(body, ending map[string]any) { body["goalEvent"] = ending },
			"goalEvent.filter.entries[1].entries[0]",
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ending := map[string]any{"selection": map[string]any{"kind": "customer", "action": "order.closed"}, "filter": filterNesting(t, leaf)}
			john := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) { tc.edit(body, ending) })))
			params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewAutomationForm(gofakeit.New(1))

			_, err := john.SiteAutomationsCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{tc.path}, slices.Collect(maps.Keys(map[string]string(refused.Fields))))
			stored := env.Unscoped.Automation.Query().Where(automation.Name(string(form.Name))).IDsX(t.Context())
			assert.Empty(t, stored)
		})
	}
}

// An exit on an opt-out may count only the opt-outs that cover the Automation's own email.
func TestSiteAutomationsCreateKeepsAScopedUnsubscribeExit(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	exit := testhelper.SiteExitMatcher(systemevent.EmailUnsubscribed)
	exit.CoversAutomationEmail = siteapi.NewOptBool(true)
	form := fakeNewAutomationForm(gofakeit.New(1))
	form.ExitEvents = []siteapi.AutomationExitMatcherInput{exit}

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	exits := testhelper.JSONOfEach(t, created.Draft.Value.ExitEvents)
	assert.JSONEq(t, `[{"selection":{"kind":"system","action":"email.unsubscribed"},"coversAutomationEmail":true}]`, exits)
}

// Publish carries the scoped exit into the live version with the Channel it stands for.
func TestSiteAutomationsPublishFreezesTheChannelOfAScopedExit(t *testing.T) {
	env := testhelper.Setup(t)
	dora := env.SiteActor(t, fixtures.DrafteryOwnerDoraEmail)
	params := siteapi.SiteAutomationsPublishParams{WorkspaceID: eid(fixtures.DrafteryID), AutomationID: eid(fixtures.AutomationDrafteryScopedExitID)}
	form := &siteapi.RevisionInput{Revision: 1}

	published, err := dora.SiteAutomationsPublish(t.Context(), form, params)

	require.NoError(t, err)
	exits := testhelper.JSONOfEach(t, published.Live.Value.ExitEvents)
	assert.JSONEq(t, `[{"selection":{"kind":"system","action":"email.unsubscribed","channels":["email"]},"coversAutomationEmail":true}]`, exits)
}
