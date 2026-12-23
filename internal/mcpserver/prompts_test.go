package mcpserver_test

import (
	"maps"
	"regexp"
	"slices"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Independent literal: the prompts sphericon ships.
var shippedPrompts = []string{"welcome", "win-back", "list-hygiene", "set-up-sending-domain"}

func listedPrompts(t *testing.T, s *mcp.ClientSession) map[string]*mcp.Prompt {
	t.Helper()
	list, err := s.ListPrompts(t.Context(), nil)
	require.NoError(t, err)
	got := map[string]*mcp.Prompt{}
	for _, p := range list.Prompts {
		got[p.Name] = p
	}
	return got
}

func promptText(t *testing.T, s *mcp.ClientSession, name string) string {
	t.Helper()
	res, err := s.GetPrompt(t.Context(), &mcp.GetPromptParams{Name: name})
	require.NoError(t, err)
	roles := make([]mcp.Role, 0, len(res.Messages))
	for _, message := range res.Messages {
		roles = append(roles, message.Role)
	}
	require.Equal(t, []mcp.Role{"user"}, roles)
	tc, ok := res.Messages[0].Content.(*mcp.TextContent)
	require.Truef(t, ok, "got %T", res.Messages[0].Content)
	return tc.Text
}

func TestMCPShippedPromptsAreListedAndRetrievable(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead))

	prompts := listedPrompts(t, s)
	for _, name := range shippedPrompts {
		p, ok := prompts[name]
		require.Truef(t, ok, "prompt %q is not listed", name)
		assert.NotEmpty(t, p.Description)
		body := promptText(t, s, name)
		assert.NotEmpty(t, body)
	}
	names := slices.Sorted(maps.Keys(prompts))
	assert.ElementsMatch(t, shippedPrompts, names)

	_, err := s.GetPrompt(t.Context(), &mcp.GetPromptParams{Name: "nonexistent"})
	assert.ErrorContains(t, err, `unknown prompt "nonexistent"`)
}

// A prompt names a tool as `tool_name()`. Every such reference must exist in the
// tool surface projected from the contract, and none may be a send-class tool: the
// agent authors, a human reviews and sends.
func TestMCPPromptsOnlyReferenceAuthoringTools(t *testing.T) {
	env := testhelper.Setup(t)
	// Every scope lists the whole generated surface, send-class tools included.
	surface := listedTools(t, env.MCPClient(t, env.ScopedBearer(t, apitokens.Scopes...)))
	for _, name := range sendTools {
		require.Contains(t, surface, name)
	}
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead))
	ref := regexp.MustCompile("`([a-z][a-z0-9_]*)\\(\\)`")

	for _, name := range shippedPrompts {
		body := promptText(t, s, name)
		refs := ref.FindAllStringSubmatch(body, -1)
		assert.NotEmptyf(t, refs, "%s references no tools", name)
		for _, m := range refs {
			assert.Containsf(t, surface, m[1], "%s references unknown tool %s", name, m[1])
			assert.Falsef(t, slices.Contains(sendTools, m[1]), "%s references send-class tool %s", name, m[1])
		}
		for _, send := range sendTools {
			assert.NotRegexpf(t, `\b`+send+`\b`, body, "%s mentions send-class tool %s", name, send)
		}
	}
}
