package mcpserver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestMCPDiscoversAndWritesARuleListCondition(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	tools := listedTools(t, session)
	for _, tool := range []string{"rules_create", "rules_update"} {
		require.Contains(t, tools, tool)
		schema := decode(t, testhelper.Document(t, tools[tool].InputSchema))
		defs := object(t, schema, "$defs")
		leaf := object(t, defs, "RulePropertyLeafInput")
		leafTest := object(t, object(t, leaf, "properties"), "test")
		testRef := refOf(leafTest)
		assert.Equal(t, "#/$defs/EventPropertyTestInput", testRef)
		propertyTest := object(t, defs, "EventPropertyTestInput")
		mapping := object(t, object(t, propertyTest, "discriminator"), "mapping")
		assert.Equal(t, "#/$defs/ListTestInput", mapping["list"])
		assert.Contains(t, defs, "ElementFilterNodeInput")
	}

	condition := decode(t, `{"kind":"group","combinator":"and","entries":[
		{"kind":"property","of":{"kind":"trigger"},"key":"products","test":{"kind":"list","filter":{"kind":"group","combinator":"or","entries":[
			{"kind":"property","key":"quantity","test":{"kind":"number","operator":"gt","value":2}},
			{"kind":"property","key":"sku","test":{"kind":"text","operator":"eq","value":"Y"}}
		]}}}
	]}`)
	created := call(t, session, "rules_create", map[string]any{
		"name": "Qualifying products", "triggerEvents": []any{map[string]any{"selection": map[string]any{"kind": "customer", "action": "checkout"}}}, "condition": condition,
		"actions": []any{map[string]any{"type": "apply_tag", "tag": "qualified"}},
	})
	require.False(t, created.IsError, created.Text)
	made := decode(t, created.Text)
	madeDraft := object(t, made, "draft")
	assert.Equal(t, condition, madeDraft["condition"])
	id := made["id"]
	revision := int64(made["revision"].(float64))

	nested := decode(t, `{"kind":"group","combinator":"and","entries":[
		{"kind":"property","of":{"kind":"trigger"},"key":"products","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
			{"kind":"group","combinator":"and","entries":[
				{"kind":"property","key":"options","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[]}}}
			]}
		]}}}
	]}`)
	refused := call(t, session, "rules_update", map[string]any{
		"ruleId": id, "ifMatch": testhelper.ETag(revision), "condition": nested,
	})
	require.True(t, refused.IsError, refused.Text)
	assert.Contains(t, refused.Text, "/condition/entries/0/test/filter/entries/0/entries/0/test")

	read := call(t, session, "rules_get", map[string]any{"ruleId": id})
	require.False(t, read.IsError, read.Text)
	saved := decode(t, read.Text)
	savedDraft := object(t, saved, "draft")
	savedRevision := int64(saved["revision"].(float64))
	assert.Equal(t, condition, savedDraft["condition"])
	assert.Equal(t, revision, savedRevision)
}
