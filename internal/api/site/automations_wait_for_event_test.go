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
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Wait for event (ADR 0124) is stored as it was written, its name, its filter, its Condition and its
// two paths.
func TestSiteAutomationsCreateKeepsAWaitForEvent(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	written := `{"id":"7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c11","type":"wait_for_event","name":"purchase","timeoutSeconds":259200,
		"awaits":{"kind":"event","matchers":[{"selection":{"kind":"customer","action":"order.created"},"filter":{"kind":"group","combinator":"and","entries":[
		{"kind":"property","key":"total","test":{"kind":"number","operator":"gt","value":100}}]}}],
		"condition":{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"vip","operator":"has"}]}},
		"arrived":{"id":"7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c12","steps":[{"id":"7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c13","type":"apply_tag","tag":"buyer"}]},
		"timedOut":{"id":"7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c14","steps":[]}}`
	form := fakeNewAutomationForm(gofakeit.New(1))
	form.Steps = testhelper.SitePathEdit(testhelper.SiteWaitForEvent(t, written))

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	steps := created.Draft.Value.Steps.Steps
	require.Equal(t, []siteapi.AutomationStepSumType{siteapi.WaitForEventStepAutomationStepSum}, stepTypes(steps))
	stored := testhelper.JSONOf(t, &steps[0].OneOf.WaitForEventStep)
	assert.JSONEq(t, written, stored)
}

// A Wait for event's Condition holding the test of the Enrollment's own message, a Branch's alone
// (ADR 0181), is refused by /ui with a 400 naming its path.
func TestSiteAutomationsCreateRefusesAWaitForEventTestingTheEnrollmentsOwnMessage(t *testing.T) {
	env := testhelper.Setup(t)
	ownMessage := testhelper.NestedCondition(t, `{"kind":"stepMessage","step":"7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c13","engagement":"opened"}`)
	john := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		step := body["steps"].(map[string]any)["steps"].([]any)[0].(map[string]any)
		step["awaits"].(map[string]any)["condition"] = ownMessage
	})))
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewAutomationForm(gofakeit.New(1))
	form.Steps = testhelper.SitePathEdit(purchaseWait(t))

	_, err := john.SiteAutomationsCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"steps.steps[0].awaits.condition.entries[1].entries[1]"}, slices.Collect(maps.Keys(map[string]string(refused.Fields))))
	stored := env.Unscoped.Automation.Query().Where(automation.Name(string(form.Name))).IDsX(t.Context())
	assert.Empty(t, stored)
}

// A property test of `awaited` (ADR 0136, ADR 0181) names the Wait for event and the key each in a
// field of its own: a Branch path after the Wait for event and a later Wait for event's Condition
// hold it, and both are stored as written.
func TestSiteAutomationsCreateKeepsATestOfTheAwaitedEvent(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	purchase := `{"id":"7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c21","type":"wait_for_event","name":"purchase","timeoutSeconds":259200,
		"awaits":{"kind":"event","matchers":[{"selection":{"kind":"customer","action":"order.created"}}]},
		"arrived":{"id":"7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c22","steps":[]},"timedOut":{"id":"7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c23","steps":[]}}`
	review := `{"id":"7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c24","type":"wait_for_event","name":"review","timeoutSeconds":259200,
		"awaits":{"kind":"event","matchers":[{"selection":{"kind":"customer","action":"review.posted"}}],
		"condition":{"kind":"group","combinator":"and","entries":[{"kind":"property","of":{"kind":"awaited","name":"purchase"},"key":"order.total","test":{"kind":"number","operator":"gt","value":100}},
		{"kind":"property","of":{"kind":"awaited","name":"purchase"},"key":"products","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"sku","test":{"kind":"text","operator":"eq","value":"Y"}}]}}}]}},
		"arrived":{"id":"7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c25","steps":[]},"timedOut":{"id":"7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c26","steps":[]}}`
	branch := `{"id":"7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c27","type":"branch","paths":[{"id":"7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c28",
		"condition":{"kind":"group","combinator":"and","entries":[{"kind":"property","of":{"kind":"awaited","name":"purchase"},"key":"order.total","test":{"kind":"number","operator":"gt","value":100}},
		{"kind":"property","of":{"kind":"awaited","name":"purchase"},"key":"products","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"sku","test":{"kind":"text","operator":"eq","value":"Y"}}]}}}]},"steps":[]}],
		"otherwise":{"id":"7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c29","steps":[]}}`
	form := fakeNewAutomationForm(gofakeit.New(1))
	form.Steps = testhelper.SitePathEdit(testhelper.SiteWaitForEvent(t, purchase), testhelper.SiteWaitForEvent(t, review), testhelper.SiteBranch(t, branch))

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	steps := created.Draft.Value.Steps.Steps
	ids := siteStepIDs(created.Draft.Value.Steps)
	require.Equal(t, []string{
		"7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c21", "7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c24", "7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c27",
	}, ids)
	storedReview := testhelper.JSONOf(t, &steps[1].OneOf.WaitForEventStep)
	assert.JSONEq(t, review, storedReview)
	storedBranch := testhelper.JSONOf(t, &steps[2].OneOf.BranchStep)
	assert.JSONEq(t, branch, storedBranch)
}
