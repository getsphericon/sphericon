package site_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automation"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// An Event filter as a client writes it: every property test, nested and negated.
const eventFilterOfEveryTest = `{"kind":"group","combinator":"and","entries":[
	{"kind":"property","key":"status","test":{"kind":"text","operator":"eq","value":"paid"}},
	{"kind":"group","combinator":"or","not":true,"entries":[
		{"kind":"property","key":"cart.total","test":{"kind":"number","operator":"lt","value":10}},
		{"kind":"property","key":"coupon","test":{"kind":"presence","operator":"set"}}
	]},
	{"kind":"property","key":"products","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
		{"kind":"property","key":"sku","test":{"kind":"text","operator":"eq","value":"Y"}},
		{"kind":"group","combinator":"or","not":true,"entries":[
			{"kind":"property","key":"quantity","test":{"kind":"number","operator":"lt","value":2}}
		]}
	]}}},
	{"kind":"property","key":"categories","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
		{"kind":"property","test":{"kind":"text","operator":"eq","value":"outdoors"}}
	]}}}
]}`

const nestedListTest = `{"kind":"property","key":"products","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
	{"kind":"group","combinator":"or","entries":[
		{"kind":"property","key":"options","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[]}}}
	]}
]}}}`

// A version's Trigger is a union by kind (ADR 0133): an Event matcher is stored as sent, with every
// kind of test its filter may hold.
func TestSiteAutomationsCreateKeepsTheFilterOfTheTrigger(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	filter := testhelper.ConditionInput[siteapi.EventFilterInput](t, eventFilterOfEveryTest)
	form := fakeNewAutomationForm(gofakeit.New(1))
	form.Trigger = testhelper.SiteTrigger("order.completed", filter)

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	trigger := testhelper.JSONOf(t, &created.Draft.Value.Trigger)
	// The Trigger as sent, with what the server fills in.
	stored := form.Trigger.OneOf.EventTriggerInput
	stored.EntryPolicy = siteapi.NewOptEntryPolicy(siteapi.EntryPolicyOnce)
	stored.CooldownHours = siteapi.NewOptEntryCooldownHours(1)
	stored.EnrollmentKey = siteapi.NewOptString("")
	want := testhelper.JSONOf(t, &stored)
	assert.JSONEq(t, want, trigger)
}

// A Trigger replaces its filter with it: one written without a filter has none.
func TestSiteAutomationsUpdateRemovesTheFilterWithTheTrigger(t *testing.T) {
	env := testhelper.Setup(t)
	dora := env.SiteActor(t, fixtures.DrafteryOwnerDoraEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.DrafteryID), AutomationID: eid(fixtures.AutomationDrafteryEditedID)}
	form := fakeAutomationForm(gofakeit.New(1))
	form.Trigger = siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger("order.refunded"))

	updated, err := dora.SiteAutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	trigger := testhelper.JSONOf(t, &updated.Draft.Value.Trigger)
	assert.JSONEq(t, `{"kind":"event","selection":{"kind":"customer","action":"order.refunded"},"entryPolicy":"once","cooldownHours":1,"enrollmentKey":""}`, trigger)
}

// A filter says which Event, never which Contact: a test of the Contact, or a property test that names
// a subject, is refused with a 400 naming the leaf's path (ADR 0148, ADR 0181).
func TestSiteTriggerFilterRefusesWhatAFilterDoesNotHoldByItsPath(t *testing.T) {
	for name, tc := range map[string]struct{ leaf, path string }{
		"a test of a Contact field":      {`{"kind":"attribute","attribute":"email","test":{"kind":"text","operator":"eq","value":"x"}}`, "trigger.filter.entries[1].entries[0]"},
		"a test of the Contact's Tag":    {`{"kind":"tag","name":"vip","operator":"has"}`, "trigger.filter.entries[1].entries[0]"},
		"a property test with a subject": {`{"kind":"property","of":{"kind":"trigger"},"key":"url","test":{"kind":"text","operator":"eq","value":"x"}}`, "trigger.filter.entries[1].entries[0].of"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			filter := filterNesting(t, tc.leaf)
			john := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
				body["trigger"].(map[string]any)["filter"] = filter
			})))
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

// triggerWhere is a Trigger on the Event action whose property key is value.
func triggerWhere(action, key, value string) siteapi.AutomationTriggerInput {
	return testhelper.SiteTrigger(action, propertyIs(key, value))
}

// A filter that names a definition names one of the catalogue: a Tag of contact.untagged or a Custom
// field of contact.field_changed.
func TestSiteAutomationsCreateWithAFilterOnAKnownDefinition(t *testing.T) {
	for name, trigger := range map[string]siteapi.AutomationTriggerInput{
		"tag":          triggerWhere(systemevent.ContactUntagged, "tag", "vip"),
		"custom field": triggerWhere(systemevent.ContactFieldChanged, "customFieldKey", "plan"),
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewAutomationForm(gofakeit.New(1))
			form.Trigger = trigger

			created, err := john.SiteAutomationsCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.True(t, created.Draft.Value.Trigger.OneOf.EventTrigger.Filter.Set)
		})
	}
}

func TestSiteAutomationsCreateRefusesAFilterOnAnUnknownDefinition(t *testing.T) {
	for name, tc := range map[string]struct {
		trigger siteapi.AutomationTriggerInput
		named   string
	}{
		"tag":          {triggerWhere(systemevent.ContactTagged, "tag", "no-such-tag"), `"no-such-tag"`},
		"custom field": {triggerWhere(systemevent.ContactFieldChanged, "customFieldKey", "no_such_field"), `"no_such_field"`},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewAutomationForm(gofakeit.New(1))
			form.Name = "Refused"
			form.Trigger = tc.trigger

			_, err := john.SiteAutomationsCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.SiteMessage(refused), tc.named)
			stored := env.Unscoped.Automation.Query().Where(automation.Name("Refused")).IDsX(t.Context())
			assert.Empty(t, stored)
		})
	}
}

// filterNesting is an Event filter holding leaf at entries[1].entries[0], behind a valid test.
func filterNesting(t *testing.T, leaf string) map[string]any {
	t.Helper()
	var filter map[string]any
	const valid = `{"kind":"property","key":"status","test":{"kind":"text","operator":"eq","value":"paid"}}`
	nesting := testhelper.GroupOf(t, conditiontree.And, valid, testhelper.GroupOf(t, conditiontree.Or, leaf))
	require.NoError(t, json.Unmarshal([]byte(nesting), &filter))
	return filter
}

// assertDrafteryEditedKept asserts that a refused update left the names, the goal, the Trigger and the steps of
// Draftery's edited draft as the fixtures store them.
func assertDrafteryEditedKept(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	kept := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationDrafteryEditedID)
	draft := env.Unscoped.AutomationVersion.GetX(t.Context(), fixtures.AutomationDrafteryEditedDraftVersionID)
	filter := testhelper.Document(t, draft.TriggerFilter)
	steps := testhelper.Document(t, draft.Steps)
	assert.Equal(t, fixtures.AutomationDrafteryEditedName, kept.Name)
	assert.Empty(t, kept.PublicName)
	assert.Empty(t, draft.Goal)
	assert.Equal(t, "order_paid_again", draft.TriggerAction)
	paid := propertyIs("status", "paid")
	wantFilter := testhelper.JSONOf(t, &paid)
	assert.JSONEq(t, wantFilter, filter)
	assert.JSONEq(t, `{"id":"35000040-0000-4000-8000-000000000001","steps":[{"id":"35000040-0000-4000-8000-000000000002","type":"wait","seconds":60}]}`, steps)
}

// A list test holds no list test inside it: the refusal names its path, and the saved filter stays.
func TestSiteAutomationsUpdateRefusesANestedListFilter(t *testing.T) {
	env := testhelper.Setup(t)
	filter := filterNesting(t, nestedListTest)
	dora := env.SiteActorVia(t, fixtures.DrafteryOwnerDoraEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		body["trigger"].(map[string]any)["filter"] = filter
	})))
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.DrafteryID), AutomationID: eid(fixtures.AutomationDrafteryEditedID)}
	form := fakeAutomationForm(gofakeit.New(1))

	_, err := dora.SiteAutomationsUpdate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "trigger.filter.entries[1].entries[0].test.filter.entries[0].entries[0].test")
	assertDrafteryEditedKept(t, env)
}

// The entries of a list test count towards the size of the filter that holds it.
func TestSiteAutomationsUpdateRefusesAnOversizedListFilter(t *testing.T) {
	env := testhelper.Setup(t)
	dora := env.SiteActor(t, fixtures.DrafteryOwnerDoraEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.DrafteryID), AutomationID: eid(fixtures.AutomationDrafteryEditedID)}
	entry := siteapi.ElementFilterNodeInput{OneOf: siteapi.NewElementPropertyLeafInputElementFilterNodeInputSum(siteapi.ElementPropertyLeafInput{
		Kind: siteapi.ElementPropertyLeafInputKindProperty,
		Test: siteapi.PropertyTestInput{OneOf: siteapi.NewPresenceTestInputPropertyTestInputSum(siteapi.PresenceTestInput{
			Kind: siteapi.PresenceTestInputKindPresence, Operator: siteapi.PresenceOperatorSet,
		})},
	})}
	list := siteapi.ListTestInput{Kind: siteapi.ListTestInputKindList, Filter: siteapi.ElementFilterInput{
		Kind: siteapi.ElementFilterInputKindGroup, Combinator: siteapi.ConditionCombinatorAnd,
		Entries: slices.Repeat([]siteapi.ElementFilterNodeInput{entry}, condition.MaxNodes),
	}}
	oversized := siteapi.EventFilterInput{
		Kind: siteapi.EventFilterInputKindGroup, Combinator: siteapi.ConditionCombinatorAnd,
		Entries: []siteapi.EventFilterNodeInput{{OneOf: siteapi.NewFilterPropertyLeafInputEventFilterNodeInputSum(siteapi.FilterPropertyLeafInput{
			Kind: siteapi.FilterPropertyLeafInputKindProperty, Key: "products",
			Test: siteapi.EventPropertyTestInput{OneOf: siteapi.NewListTestInputEventPropertyTestInputSum(list)},
		})}},
	}
	form := fakeAutomationForm(gofakeit.New(1))
	form.Trigger = siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger("order.completed", oversized))

	_, err := dora.SiteAutomationsUpdate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "trigger.filter")
	assertDrafteryEditedKept(t, env)
}
