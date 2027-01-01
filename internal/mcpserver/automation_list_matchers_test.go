package mcpserver_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestMCPKeepsListFiltersOnExitGoalAndWaitMatchers(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	matcher := func(action string) map[string]any {
		return map[string]any{"selection": map[string]any{"kind": "customer", "action": action}, "filter": json.RawMessage(productsFilter)}
	}
	awaited := map[string]any{"kind": "event", "matchers": []any{matcher("order.completed")}}
	args := map[string]any{
		"name":       "Purchase matchers",
		"trigger":    map[string]any{"kind": "event", "selection": map[string]any{"kind": "customer", "action": "order.placed"}},
		"exitEvents": []any{matcher("order.cancelled")},
		"goalEvent":  matcher("order.paid"),
		"steps": map[string]any{"steps": []any{map[string]any{
			"type": "wait_for_event", "name": "purchase", "timeoutSeconds": 60, "awaits": awaited,
			"arrived": map[string]any{"steps": []any{}}, "timedOut": map[string]any{"steps": []any{}},
		}}},
	}
	created := call(t, s, "automations_create", args)
	require.False(t, created.IsError, created.Text)
	var made struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal([]byte(created.Text), &made))

	got := call(t, s, "automations_get", map[string]any{"automationId": made.ID})

	require.False(t, got.IsError, got.Text)
	var read struct {
		Draft struct {
			ExitEvents json.RawMessage `json:"exitEvents"`
			GoalEvent  json.RawMessage `json:"goalEvent"`
			Steps      readSteps       `json:"steps"`
		} `json:"draft"`
	}
	require.NoError(t, json.Unmarshal([]byte(got.Text), &read))
	wantExits := testhelper.Document(t, []any{matcher("order.cancelled")})
	assert.JSONEq(t, wantExits, string(read.Draft.ExitEvents))
	wantGoal := testhelper.Document(t, matcher("order.paid"))
	assert.JSONEq(t, wantGoal, string(read.Draft.GoalEvent))
	kinds := fieldValues(read.Draft.Steps.Steps, "type")
	require.Equal(t, []any{"wait_for_event"}, kinds)
	awaits, err := json.Marshal(read.Draft.Steps.Steps[0]["awaits"])
	require.NoError(t, err)
	wantAwaited := testhelper.Document(t, awaited)
	assert.JSONEq(t, wantAwaited, string(awaits))
}

const productsFilter = `{"kind":"group","combinator":"and","entries":[
	{"kind":"property","key":"products","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
		{"kind":"property","key":"sku","test":{"kind":"text","operator":"eq","value":"Y"}},
		{"kind":"property","key":"quantity","test":{"kind":"number","operator":"gt","value":1}}
	]}}}
]}`
