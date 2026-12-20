package mcpserver_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A tool whose body takes a place's Condition carries the place's recursive tree in `$defs` (ADR
// 0181): its group refers back to its own place, and every reference, a union's mapping included,
// resolves there.
func TestMCPToolCarriesThePlacesConditionInDefs(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeSegmentsWrite, apitokens.ScopeAutomationsWrite))
	tools := listedTools(t, s)

	for tool, place := range map[string]string{"segments_create": "SegmentCondition", "rules_create": "RuleCondition"} {
		require.Contains(t, tools, tool)
		raw, err := json.Marshal(tools[tool].InputSchema)
		require.NoError(t, err)
		var schema struct {
			Properties map[string]map[string]any `json:"properties"`
			Defs       map[string]map[string]any `json:"$defs"`
		}
		require.NoError(t, json.Unmarshal(raw, &schema))
		entries := schema.Defs[place+"Input"]["properties"].(map[string]any)["entries"].(map[string]any)
		mapping := schema.Defs[place+"NodeInput"]["discriminator"].(map[string]any)["mapping"].(map[string]any)
		unresolved := unresolvedRefs(raw, schema.Defs)

		assert.Equal(t, "#/$defs/"+place+"Input", refOf(schema.Properties["condition"]), tool)
		assert.Equal(t, "#/$defs/"+place+"NodeInput", entries["items"].(map[string]any)["$ref"], tool)
		assert.Equal(t, "#/$defs/"+place+"Input", mapping["group"], "%s: the group refers back to its own place", tool)
		assert.Empty(t, unresolved, tool)
	}
	segmentDefs := listedDefs(t, tools["segments_create"])
	assert.NotContains(t, segmentDefs, "RulePropertyLeafInput", "a Segment's tree holds no property test")
	ruleDefs := listedDefs(t, tools["rules_create"])
	assert.Contains(t, ruleDefs, "RulePropertyLeafInput")
	assert.Contains(t, segmentDefs, "EngagementTrackingLeafInput", "a Segment tests the tracking consent")
	assert.Contains(t, ruleDefs, "EngagementTrackingLeafInput", "a Rule tests the tracking consent")
	assert.Contains(t, segmentDefs, "OrderLeafInput", "a Segment tests the Contact's Orders")
	assert.Contains(t, ruleDefs, "OrderLeafInput", "a Rule tests the Contact's Orders")
	assert.Contains(t, segmentDefs, "LineFilterInput", "an order test filters the lines of the Orders")
}

// A Condition an agent sends that its place does not admit is refused, naming the offending
// leaf's path.
func TestMCPRefusesAConditionLeafByItsPath(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeSegmentsWrite))
	var condition map[string]any
	require.NoError(t, json.Unmarshal([]byte(`{"kind":"group","combinator":"and","entries":[
		{"kind":"tag","name":"vip","operator":"has"},
		{"kind":"group","combinator":"or","entries":[
			{"kind":"customField","key":"courses_completed","test":{"kind":"number","operator":"contains","value":1}}
		]}
	]}`), &condition))

	res := call(t, s, "segments_create", map[string]any{"name": "Misplaced", "condition": condition})

	assert.True(t, res.IsError)
	assert.Contains(t, res.Text, "/condition/entries/1/entries/0/test/operator")
}

// refOf is the ref a property's schema names.
func refOf(property map[string]any) any {
	return property["$ref"]
}

// listedDefs is the names of the `$defs` of a tool's input schema.
func listedDefs(t *testing.T, tool *mcp.Tool) []string {
	t.Helper()
	raw, err := json.Marshal(tool.InputSchema)
	require.NoError(t, err)
	var schema struct {
		Defs map[string]any `json:"$defs"`
	}
	require.NoError(t, json.Unmarshal(raw, &schema))
	names := make([]string, 0, len(schema.Defs))
	for name := range schema.Defs {
		names = append(names, name)
	}
	return names
}

// unresolvedRefs is every `$ref` and discriminator mapping target of a schema document that is not
// a ref to one of defs.
func unresolvedRefs(doc []byte, defs map[string]map[string]any) []string {
	var v any
	if json.Unmarshal(doc, &v) != nil {
		return []string{"<not JSON>"}
	}
	var out []string
	var walk func(n any, inMapping bool)
	walk = func(n any, inMapping bool) {
		switch x := n.(type) {
		case map[string]any:
			for k, val := range x {
				if ref, ok := val.(string); ok && (k == "$ref" || inMapping) {
					name, local := strings.CutPrefix(ref, "#/$defs/")
					if _, found := defs[name]; !local || !found {
						out = append(out, ref)
					}
					continue
				}
				walk(val, k == "mapping")
			}
		case []any:
			for _, val := range x {
				walk(val, false)
			}
		}
	}
	walk(v, false)
	return out
}

// An agent writes a Trigger as an Event matcher and reads it back as it wrote it; a test of the
// Contact in its filter is refused, naming the leaf's path (ADR 0133, ADR 0181).
func TestMCPWritesTheTriggerAsAnEventMatcher(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	const trigger = `{"kind":"event","selection":{"kind":"customer","action":"order.completed"},"filter":{"kind":"group","combinator":"and","entries":[
		{"kind":"property","key":"categories","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
			{"kind":"property","test":{"kind":"text","operator":"eq","value":"outdoors"}}
		]}}}
	]}}`
	defs := listedDefs(t, listedTools(t, s)["automations_create"])
	assert.Contains(t, defs, "ListTestInput")
	assert.Contains(t, defs, "ElementFilterNodeInput")
	var matcher, misplaced, nested map[string]any
	require.NoError(t, json.Unmarshal([]byte(trigger), &matcher))
	require.NoError(t, json.Unmarshal([]byte(`{"kind":"event","selection":{"kind":"customer","action":"order.completed"},"filter":{"kind":"group","combinator":"and","entries":[
		{"kind":"tag","name":"vip","operator":"has"}
	]}}`), &misplaced))

	require.NoError(t, json.Unmarshal([]byte(`{"kind":"event","selection":{"kind":"customer","action":"order.completed"},"filter":{"kind":"group","combinator":"and","entries":[
		{"kind":"property","key":"products","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
			{"kind":"group","combinator":"and","entries":[
				{"kind":"property","key":"options","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[]}}}
			]}
		]}}}
	]}}`), &nested))

	created := call(t, s, "automations_create", map[string]any{"name": "Paid orders", "trigger": matcher})
	require.False(t, created.IsError, created.Text)
	var made struct {
		ID    string `json:"id"`
		Draft struct {
			Trigger json.RawMessage `json:"trigger"`
		} `json:"draft"`
	}
	require.NoError(t, json.Unmarshal([]byte(created.Text), &made))
	refused := call(t, s, "automations_create", map[string]any{"name": "Misplaced", "trigger": misplaced})

	readBack := strings.TrimSuffix(trigger, "}") + `,"entryPolicy":"once","cooldownHours":1,"enrollmentKey":""}`
	assert.JSONEq(t, readBack, string(made.Draft.Trigger))
	assert.True(t, refused.IsError)
	assert.Contains(t, refused.Text, "/trigger/filter/entries/0")
	refusedNested := call(t, s, "automations_create", map[string]any{"name": "Nested", "trigger": nested})
	assert.True(t, refusedNested.IsError)
	assert.Contains(t, refusedNested.Text, "/trigger/filter/entries/0/test/filter/entries/0/entries/0/test")
}

// An agent writes exit and goal events as Event matchers and reads them back as it wrote them; a
// test of the Contact in a goal's filter is refused, naming the leaf's path (ADR 0133, ADR 0181).
func TestMCPWritesExitAndGoalEventsAsEventMatchers(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	const exits = `[{"selection":{"kind":"customer","action":"order.closed"},"filter":{"kind":"group","combinator":"and","entries":[
		{"kind":"property","key":"status","test":{"kind":"text","operator":"eq","value":"cancelled"}}
	]}}]`
	const goal = `{"selection":{"kind":"customer","action":"order.closed"}}`
	var exitList []any
	var goalMatcher, misplaced map[string]any
	require.NoError(t, json.Unmarshal([]byte(exits), &exitList))
	require.NoError(t, json.Unmarshal([]byte(goal), &goalMatcher))
	require.NoError(t, json.Unmarshal([]byte(`{"selection":{"kind":"customer","action":"order.closed"},"filter":{"kind":"group","combinator":"and","entries":[
		{"kind":"tag","name":"vip","operator":"has"}
	]}}`), &misplaced))
	trigger := map[string]any{"kind": "event", "selection": map[string]any{"kind": "customer", "action": "order.placed"}}

	created := call(t, s, "automations_create", map[string]any{"name": "Orders", "trigger": trigger, "exitEvents": exitList, "goalEvent": goalMatcher})
	require.False(t, created.IsError, created.Text)
	var made struct {
		Draft struct {
			ExitEvents json.RawMessage `json:"exitEvents"`
			GoalEvent  json.RawMessage `json:"goalEvent"`
		} `json:"draft"`
	}
	require.NoError(t, json.Unmarshal([]byte(created.Text), &made))
	refused := call(t, s, "automations_create", map[string]any{"name": "Misplaced", "trigger": trigger, "goalEvent": misplaced})

	assert.JSONEq(t, exits, string(made.Draft.ExitEvents))
	assert.JSONEq(t, goal, string(made.Draft.GoalEvent))
	assert.True(t, refused.IsError)
	assert.Contains(t, refused.Text, "/goalEvent/filter/entries/0")
}

func TestMCPStoresAnEventCountWithAListFilter(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite))
	const def = `{"kind":"group","combinator":"and","entries":[
		{"kind":"event","selection":{"kind":"customer","action":"order.completed"},"operator":"atLeast","times":2,"withinDays":7,
		 "filter":{"kind":"group","combinator":"and","entries":[
			{"kind":"property","key":"products","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
				{"kind":"property","key":"sku","test":{"kind":"text","operator":"eq","value":"Y"}},
				{"kind":"group","combinator":"or","not":true,"entries":[
					{"kind":"property","key":"quantity","test":{"kind":"number","operator":"lte","value":1}}
				]}
			]}}}
		]}}
	]}`
	defs := listedDefs(t, listedTools(t, s)["segments_create"])
	assert.Contains(t, defs, "ListTestInput")
	assert.Contains(t, defs, "ElementFilterNodeInput")
	var condition map[string]any
	require.NoError(t, json.Unmarshal([]byte(def), &condition))

	created := call(t, s, "segments_create", map[string]any{"name": "Repeat buyers", "condition": condition})
	require.False(t, created.IsError, created.Text)
	var made struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal([]byte(created.Text), &made))
	stored := call(t, s, "segments_get", map[string]any{"segmentId": made.ID})
	require.False(t, stored.IsError, stored.Text)
	var read struct {
		Condition json.RawMessage `json:"condition"`
	}
	require.NoError(t, json.Unmarshal([]byte(stored.Text), &read))
	assert.JSONEq(t, def, string(read.Condition))
}
