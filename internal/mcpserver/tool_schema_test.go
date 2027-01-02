package mcpserver_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/mcpserver"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// treeDoc is a contract whose one write takes a small argument and a tree too large for the list.
var treeDoc = string(lo.Must(json.Marshal(map[string]any{
	"openapi": "3.2.0",
	"components": map[string]any{"schemas": map[string]any{
		"Tree": map[string]any{
			"type": "object", "discriminator": map[string]any{"propertyName": "kind"},
			"description": strings.Repeat("A tree. ", 2000),
			"properties":  map[string]any{"entries": map[string]any{"type": "array", "items": map[string]any{"$ref": "#/components/schemas/Tree"}}},
		},
		"Label": map[string]any{"type": "string", "maxLength": 9, "description": "A short text"},
	}},
	"paths": map[string]any{"/trees": map[string]any{"post": map[string]any{
		"operationId": "Trees_create", "x-effect": "create",
		"requestBody": map[string]any{"required": true, "content": map[string]any{"application/json": map[string]any{"schema": map[string]any{
			"type": "object", "required": []string{"label", "tree"}, "properties": map[string]any{
				"label": map[string]any{"$ref": "#/components/schemas/Label", "description": "What to call it"},
				"tree":  map[string]any{"allOf": []any{map[string]any{"$ref": "#/components/schemas/Tree"}}, "description": "What to plant"},
			},
		}}}},
		"responses": map[string]any{"200": map[string]any{"description": "ok"}},
	}}},
})))

func treeSession(t *testing.T, api *stubAPI) *mcp.ClientSession {
	t.Helper()
	tools, err := mcpserver.Project([]byte(treeDoc))
	require.NoError(t, err)
	return projectedSession(t, tools, api)
}

// An argument whose schema is large leaves it out of the list and says which tool answers it; a small
// one of the same tool keeps its own.
func TestALargeArgumentSchemaIsReadOnDemand(t *testing.T) {
	s := treeSession(t, &stubAPI{reply: okJSON(`{}`)})

	listed := inputOf(t, listedTools(t, s)["trees_create"])
	res := call(t, s, "tool_schema", map[string]any{"tool": "trees_create"})

	assert.Equal(t, []string{"label", "tree"}, listed.Required)
	assert.Equal(t, map[string]any{"type": "string", "maxLength": float64(9), "description": "What to call it"}, listed.Properties["label"],
		"a scalar definition is written out, under the argument's own description")
	assert.NotContains(t, listed.Defs, "Tree")
	assert.Equal(t, map[string]any{"type": "object", "description": "What to plant. Read its schema with tool_schema first."}, listed.Properties["tree"])
	require.False(t, res.IsError, res.Text)
	var full toolInput
	require.NoError(t, json.Unmarshal([]byte(res.Text), &full))
	assert.NotContains(t, full.Properties, "label", "an argument the list describes is not repeated")
	assert.Equal(t, []any{map[string]any{"$ref": "#/$defs/Tree"}}, full.Properties["tree"]["allOf"])
	require.Contains(t, full.Defs, "Tree")
	assert.NotContains(t, full.Defs["Tree"], "discriminator", "OpenAPI's keyword is none of JSON Schema's")
}

func TestAnArgumentWhoseSchemaIsReadOnDemandReachesTheAPIAsGiven(t *testing.T) {
	api := &stubAPI{reply: okJSON(`{}`)}
	s := treeSession(t, api)

	res := call(t, s, "trees_create", map[string]any{"label": "oak", "tree": map[string]any{"entries": []any{map[string]any{}}}})

	require.False(t, res.IsError, res.Text)
	sent := api.seen()
	assert.Equal(t, http.MethodPost, sent.method)
	assert.JSONEq(t, `{"label":"oak","tree":{"entries":[{}]}}`, sent.body)
}

func TestToolSchemaRefusesAToolItDoesNotAnswerFor(t *testing.T) {
	s := treeSession(t, &stubAPI{reply: okJSON(`{}`)})

	res := call(t, s, "tool_schema", map[string]any{"tool": "nope"})

	assert.True(t, res.IsError)
	assert.Contains(t, res.Text, "trees_create", "the refusal names the tools it answers for")
}

// tool_schema is listed to a token that may call a tool it answers for, and answers for no other.
func TestMCPToolSchemaFollowsTheTokensTools(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead))
	author := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeSegmentsWrite))

	refused := call(t, author, "tool_schema", map[string]any{"tool": "automations_create"})
	readers, authors := listedTools(t, reader), listedTools(t, author)

	assert.NotContains(t, readers, "tool_schema")
	assert.Contains(t, authors, "tool_schema")
	assert.True(t, refused.IsError)
	assert.Contains(t, refused.Text, "segments_create")
	assert.NotContains(t, refused.Text, "rules_create")
}

// toolInput is the input schema of a tool, as far as these tests read it.
type toolInput struct {
	Properties map[string]map[string]any `json:"properties"`
	Required   []string                  `json:"required"`
	Defs       map[string]map[string]any `json:"$defs"`
}

func inputOf(t *testing.T, tool *mcp.Tool) toolInput {
	t.Helper()
	require.NotNil(t, tool)
	raw, err := json.Marshal(tool.InputSchema)
	require.NoError(t, err)
	var in toolInput
	require.NoError(t, json.Unmarshal(raw, &in))
	return in
}
