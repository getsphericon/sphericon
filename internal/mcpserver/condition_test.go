package mcpserver_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// tool_schema answers a place's Condition for a tool whose body takes one: the place's recursive tree
// in `$defs` (ADR 0181), whose group refers back to its own place, and every reference resolves there.
func TestMCPToolCarriesThePlacesConditionInDefs(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeSegmentsWrite, apitokens.ScopeAutomationsWrite))

	for tool, place := range map[string]string{"segments_create": "SegmentCondition", "rules_create": "RuleCondition"} {
		raw, schema := schemaOf(t, s, tool)
		entries := schema.Defs[place+"Input"]["properties"].(map[string]any)["entries"].(map[string]any)
		nodes := variants(t, schema.Defs, place+"NodeInput", "kind")
		unresolved := unresolvedRefs(raw, schema.Defs)

		assert.Equal(t, "#/$defs/"+place+"Input", refOf(schema.Properties["condition"]), tool)
		assert.Equal(t, "#/$defs/"+place+"NodeInput", entries["items"].(map[string]any)["$ref"], tool)
		assert.Equal(t, "#/$defs/"+place+"Input", nodes["group"], "%s: the group refers back to its own place", tool)
		assert.Empty(t, unresolved, tool)
	}
	segmentDefs := schemaDefs(t, s, "segments_create")
	assert.NotContains(t, segmentDefs, "RulePropertyLeafInput", "a Segment's tree holds no property test")
	ruleDefs := schemaDefs(t, s, "rules_create")
	assert.Contains(t, ruleDefs, "RulePropertyLeafInput")
	assert.Contains(t, segmentDefs, "EngagementTrackingLeafInput", "a Segment tests the tracking consent")
	assert.Contains(t, ruleDefs, "EngagementTrackingLeafInput", "a Rule tests the tracking consent")
	assert.Contains(t, segmentDefs, "OrderLeafInput", "a Segment tests the Contact's Orders")
	assert.Contains(t, ruleDefs, "OrderLeafInput", "a Rule tests the Contact's Orders")
	assert.Contains(t, segmentDefs, "LineFilterInput", "an order test filters the lines of the Orders")
	assert.Contains(t, segmentDefs, "ListTestInput", "an event filter tests a list property")
	assert.Contains(t, segmentDefs, "ElementFilterNodeInput")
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

// schemaOf is the schema tool_schema answers for a tool, as text and as these tests read it.
func schemaOf(t *testing.T, s *mcp.ClientSession, tool string) (raw []byte, schema toolInput) {
	t.Helper()
	res := call(t, s, "tool_schema", map[string]any{"tool": tool})
	require.False(t, res.IsError, res.Text)
	raw = []byte(res.Text)
	require.NoError(t, json.Unmarshal(raw, &schema))
	return raw, schema
}

// schemaDefs is the names of the `$defs` of the schema tool_schema answers for a tool.
func schemaDefs(t *testing.T, s *mcp.ClientSession, tool string) []string {
	t.Helper()
	_, schema := schemaOf(t, s, tool)
	return lo.Keys(schema.Defs)
}

// variants is the ref of each member of a union among defs, by the value its field key takes.
func variants(t *testing.T, defs map[string]map[string]any, union, key string) map[string]string {
	t.Helper()
	members, _ := defs[union]["oneOf"].([]any)
	require.NotEmpty(t, members, "%s is a union", union)
	out := map[string]string{}
	for _, member := range members {
		ref, _ := member.(map[string]any)["$ref"].(string)
		field := object(t, object(t, defs[strings.TrimPrefix(ref, "#/$defs/")], "properties"), key)
		values, _ := field["enum"].([]any)
		require.NotEmpty(t, values, "%s says its %s", ref, key)
		for _, value := range values {
			out[value.(string)] = ref
		}
	}
	return out
}

// unresolvedRefs is every `$ref` of a schema document that is not a ref to one of defs.
func unresolvedRefs(doc []byte, defs map[string]map[string]any) []string {
	var v any
	if json.Unmarshal(doc, &v) != nil {
		return []string{"<not JSON>"}
	}
	var out []string
	var walk func(n any)
	walk = func(n any) {
		switch x := n.(type) {
		case map[string]any:
			for k, val := range x {
				if ref, ok := val.(string); ok && k == "$ref" {
					name, local := strings.CutPrefix(ref, "#/$defs/")
					if _, found := defs[name]; !local || !found {
						out = append(out, ref)
					}
					continue
				}
				walk(val)
			}
		case []any:
			for _, val := range x {
				walk(val)
			}
		}
	}
	walk(v)
	return out
}
