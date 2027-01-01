package external_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// tagIsVip is the Event filter whose one test is that the Event's tag is vip.
const tagIsVip = `{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"tag","test":{"kind":"text","operator":"eq","value":"vip"}}]}`

// Exit and goal events are Event matchers (ADR 0133) that go into the draft of a new Automation
// (#751) and are read back as written; the goal may share the Trigger's action.
func TestExternalAutomationExitAndGoalEvents(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	ctx := t.Context()
	vip := testhelper.ConditionInput[externalapi.EventFilterInput](t, tagIsVip)

	created, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name: "Upsell", Trigger: testhelper.ExternalTrigger(systemevent.ContactTagged),
		ExitEvents: []externalapi.AutomationExitMatcherInput{testhelper.ExternalExitMatcher("account_closed")},
		GoalEvent:  externalapi.NewOptNilEventMatcherInput(testhelper.ExternalMatcher(systemevent.ContactTagged, vip)),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)

	exits := testhelper.JSONOfEach(t, created.Response.Draft.Value.ExitEvents)
	assert.JSONEq(t, `[{"selection":{"kind":"customer","action":"account_closed"}}]`, exits)
	goal := testhelper.JSONOf(t, &created.Response.Draft.Value.GoalEvent)
	tagged := testhelper.ExternalMatcher(systemevent.ContactTagged, vip)
	wantGoal := testhelper.JSONOf(t, &tagged)
	assert.JSONEq(t, wantGoal, goal)
}

// On a published Automation an edit of the exit and goal events writes the draft (ADR 0065): the
// live version, which new Enrollments begin on, keeps its own until a Publish.
func TestExternalAutomationEndingsEditOfAPublishedAutomationWritesTheDraft(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	ctx := t.Context()

	res, err := c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{ExitEvents: []externalapi.AutomationExitMatcherInput{testhelper.ExternalExitMatcher("card_removed")},
		GoalEvent: externalapi.NewOptNilEventMatcherInput(testhelper.ExternalMatcher("invoice_paid")),
	}, externalapi.AutomationsUpdateParams{AutomationID: entityIDString(fixtures.AutomationPaymentRecoveryID), IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, testhelper.Key(entityIDString(fixtures.AutomationPaymentRecoveryID))))})
	require.NoError(t, err)

	live, draft := res.Response.Live.Value, res.Response.Draft.Value
	liveExits := testhelper.JSONOfEach(t, live.ExitEvents)
	wantLiveExits := testhelper.JSONOfEach(t, []externalapi.AutomationExitMatcherInput{
		testhelper.ExternalExitMatcher("account_closed"),
		testhelper.ExternalExitMatcher("plan_downgraded"),
		testhelper.ExternalExitMatcher(systemevent.MessageClicked),
	})
	assert.JSONEq(t, wantLiveExits, liveExits)
	liveGoal := testhelper.JSONOf(t, &live.GoalEvent)
	assert.JSONEq(t, `{"selection":{"kind":"customer","action":"payment_succeeded"}}`, liveGoal)
	draftExits := testhelper.JSONOfEach(t, draft.ExitEvents)
	assert.JSONEq(t, `[{"selection":{"kind":"customer","action":"card_removed"}}]`, draftExits)
	draftGoal := testhelper.JSONOf(t, &draft.GoalEvent)
	assert.JSONEq(t, `{"selection":{"kind":"customer","action":"invoice_paid"}}`, draftGoal)
}
