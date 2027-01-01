package external_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/getsphericon/sphericon/internal/fixtures"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An Event filter as a client writes it.
const paidOrderFilter = `{"kind":"group","combinator":"and","entries":[
	{"kind":"property","key":"status","test":{"kind":"text","operator":"eq","value":"paid"}},
	{"kind":"property","key":"categories","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
		{"kind":"property","test":{"kind":"text","operator":"eq","value":"outdoors"}}
	]}}}
]}`

// The Trigger round-trips through /api as {kind: "event", action, filter} (ADR 0133), with the
// default Entry policy when it was written without one (ADR 0127).
func TestExternalTriggerIsReadBackAsAnEventMatcher(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	written := testhelper.ExternalTrigger("order.completed", testhelper.ConditionInput[externalapi.EventFilterInput](t, paidOrderFilter))

	created, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{Name: "Paid orders",
		Trigger: written}, externalapi.AutomationsCreateParams{})

	require.NoError(t, err)
	readTrigger := testhelper.JSONOf(t, &created.Response.Draft.Value.Trigger)
	want := written.OneOf.EventTriggerInput
	want.EntryPolicy = externalapi.NewOptEntryPolicy(externalapi.EntryPolicyOnce)
	want.CooldownHours = externalapi.NewOptEntryCooldownHours(1)
	want.EnrollmentKey = externalapi.NewOptString("")
	wantTrigger := testhelper.JSONOf(t, &want)
	assert.JSONEq(t, wantTrigger, readTrigger)
	assertStoredAutomation(t, env, &created.Response, "Paid orders")
}

// A test of the Contact in a filter, and a field the Trigger does not declare, are refused with a
// 400 naming the path (ADR 0148, ADR 0181).
func TestExternalTriggerRefusesWhatItDoesNotHoldByItsPath(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(trigger map[string]any)
		path string
	}{
		{"a test of a Contact field in the filter", func(trigger map[string]any) {
			var filter map[string]any
			require.NoError(t, json.Unmarshal([]byte(`{"kind":"group","combinator":"and","entries":[
				{"kind":"attribute","attribute":"email","test":{"kind":"text","operator":"eq","value":"x"}}
			]}`), &filter))
			trigger["filter"] = filter
		}, "/trigger/filter/entries/0"},
		{"a nested list test", func(trigger map[string]any) {
			var filter map[string]any
			require.NoError(t, json.Unmarshal([]byte(`{"kind":"group","combinator":"and","entries":[
				{"kind":"property","key":"products","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
					{"kind":"group","combinator":"and","entries":[
						{"kind":"property","key":"options","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[]}}}
					]}
				]}}}
			]}`), &filter))
			trigger["filter"] = filter
		}, "/trigger/filter/entries/0/test/filter/entries/0/entries/0/test"},
		{"an unknown field of the Trigger", func(trigger map[string]any) { trigger["event"] = "order.completed" }, "/trigger/event"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			edited := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeAutomationsWrite), externalapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
				tc.edit(body["trigger"].(map[string]any))
			})))

			_, err := edited.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{Name: "Misplaced", Trigger: testhelper.ExternalTrigger("order.completed")}, externalapi.AutomationsCreateParams{})

			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{tc.path}, slices.Collect(maps.Keys(testhelper.FieldDetails(refused.Errors))))
			assertNoAutomationNamed(t, env, fixtures.AcmeID, "Misplaced")
		})
	}
}
