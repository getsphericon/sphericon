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
	const document = `{"name":"Purchase matchers","trigger":{"kind":"event","selection":{"kind":"customer","action":"order.placed"}},
		"exitEvents":[{"selection":{"kind":"customer","action":"order.cancelled"},"filter":` + productsFilter + `}],
		"goalEvent":{"selection":{"kind":"customer","action":"order.paid"},"filter":` + productsFilter + `},
		"steps":{"steps":[{"type":"wait_for_event","name":"purchase","timeoutSeconds":60,
			"awaits":{"kind":"event","matchers":[{"selection":{"kind":"customer","action":"order.completed"},"filter":` + productsFilter + `}]},
			"arrived":{"steps":[]},"timedOut":{"steps":[]}}]}}`
	var args map[string]any
	require.NoError(t, json.Unmarshal([]byte(document), &args))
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
	assert.JSONEq(t, `[{"selection":{"kind":"customer","action":"order.cancelled"},"filter":`+productsFilter+`}]`, string(read.Draft.ExitEvents))
	assert.JSONEq(t, `{"selection":{"kind":"customer","action":"order.paid"},"filter":`+productsFilter+`}`, string(read.Draft.GoalEvent))
	kinds := fieldValues(read.Draft.Steps.Steps, "type")
	require.Equal(t, []any{"wait_for_event"}, kinds)
	awaits, err := json.Marshal(read.Draft.Steps.Steps[0]["awaits"])
	require.NoError(t, err)
	assert.JSONEq(t, `{"kind":"event","matchers":[{"selection":{"kind":"customer","action":"order.completed"},"filter":`+productsFilter+`}]}`, string(awaits))
}

const productsFilter = `{"kind":"group","combinator":"and","entries":[
	{"kind":"property","key":"products","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
		{"kind":"property","key":"sku","test":{"kind":"text","operator":"eq","value":"Y"}},
		{"kind":"property","key":"quantity","test":{"kind":"number","operator":"gt","value":1}}
	]}}}
]}`
