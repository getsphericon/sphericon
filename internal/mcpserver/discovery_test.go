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
	"github.com/getsphericon/sphericon/internal/kernel/tokenscope"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The lists answer what the connecting token may see, so a client keeps them for that token alone
// (cacheScope `private`) and for a minute.
func TestTheListsArePrivateToTheTokenForAMinute(t *testing.T) {
	s := specSession(t, &stubAPI{reply: okJSON(`{}`)})

	tools, err := s.ListTools(t.Context(), nil)
	require.NoError(t, err)
	prompts, err := s.ListPrompts(t.Context(), nil)
	require.NoError(t, err)

	want := mcp.Cacheable{TTLMs: 60_000, CacheScope: "private"}
	assert.Equal(t, want, tools.Cacheable)
	assert.Equal(t, want, prompts.Cacheable)
}

// A stateless server that answers JSON sends no notification, so it promises none: neither a changed
// list nor a log message.
func TestTheServerDeclaresOnlyWhatItDoes(t *testing.T) {
	s := specSession(t, &stubAPI{reply: okJSON(`{}`)})

	declared, err := json.Marshal(s.InitializeResult().Capabilities)

	require.NoError(t, err)
	assert.JSONEq(t, `{"tools":{},"prompts":{}}`, string(declared))
}

// A client may load the whole list into the model's context, so its size is a budget: an Agent
// connection with the scopes granted by default lists under 180 KB. An operation that breaks it needs
// a smaller schema or shorter words, not a larger budget.
func TestMCPListOfADefaultConnectionFitsItsBudget(t *testing.T) {
	env := testhelper.Setup(t)
	scopes := lo.Map(tokenscope.GrantableScopes, func(s tokenscope.GrantableScope, _ int) apitokens.Scope { return apitokens.Scope(s) })
	tools, err := env.MCPClient(t, env.ScopedBearer(t, scopes...)).ListTools(t.Context(), nil)
	require.NoError(t, err)

	raw, err := json.Marshal(tools)

	require.NoError(t, err)
	names := lo.Map(tools.Tools, func(tool *mcp.Tool, _ int) string { return tool.Name })
	assert.Contains(t, names, "automations_create")
	// The size of the document is the property under test, not a count of its tools.
	// ast-grep-ignore: no-go-quantity-assertions
	assert.Less(t, len(raw), 180_000)
}

// An operation of an Organization takes an Organization token, which /mcp refuses (ADR 0412): a
// Workspace's connection is offered none of them.
func TestMCPOffersNoOrganizationTool(t *testing.T) {
	env := testhelper.Setup(t)
	scopes := lo.Map(tokenscope.GrantableScopes, func(s tokenscope.GrantableScope, _ int) apitokens.Scope { return apitokens.Scope(s) })

	tools, err := env.MCPClient(t, env.ScopedBearer(t, scopes...)).ListTools(t.Context(), nil)

	require.NoError(t, err)
	names := lo.Map(tools.Tools, func(tool *mcp.Tool, _ int) string { return tool.Name })
	ofOrganization := lo.Filter(names, func(name string, _ int) bool { return strings.HasPrefix(name, "organization") })
	assert.Empty(t, ofOrganization)
}
