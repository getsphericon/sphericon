package mcpserver_test

import (
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// templateScopes are what a Connection that drafts Templates is granted: no send.
var templateScopes = []apitokens.Scope{apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite}

// sendTransactional sends a Transactional email of the Acme Template id through a hand-made token,
// so that a Transactional send references it from then on.
func sendTransactional(t *testing.T, env *testhelper.TestEnv, id int64) {
	t.Helper()
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeMcpSend, apitokens.ScopeEmailsSend))
	res := call(t, s, "emails_send", map[string]any{"templateId": testhelper.ID(id), "destination": fixtures.ContactAliceEmail})
	require.False(t, res.IsError, text(t, res))
}

// renameSubject reads the Template id through s and writes a new subject on the revision it read.
func renameSubject(t *testing.T, s *mcp.ClientSession, id int64) *mcp.CallToolResult {
	t.Helper()
	read := call(t, s, "templates_get", map[string]any{"id": testhelper.ID(id)})
	require.False(t, read.IsError, text(t, read))
	revision := decode(t, text(t, read))["revision"]
	return call(t, s, "templates_update", map[string]any{"id": testhelper.ID(id), "revision": revision, "subject": "Changed by an agent"})
}

// A Template a Transactional send referenced is send-class over MCP (ADR 0132): a Connection without
// mcp:send is refused when it edits it, with a refusal that names mcp:send. Fixture: Acme's
// TemplateWithLink, which no send referenced before the test sends it.
func TestAConnectionWithoutMCPSendCannotEditATemplateATransactionalSendReferenced(t *testing.T) {
	env := testhelper.Setup(t)
	sendTransactional(t, env, fixtures.TemplateWithLinkID)
	s := env.MCPClient(t, env.ConnectionBearer(t, fixtures.OwnerJohnEmail, templateScopes...))

	res := renameSubject(t, s, fixtures.TemplateWithLinkID)

	assert.True(t, res.IsError)
	assert.Contains(t, text(t, res), string(apitokens.ScopeMcpSend))
}

// The same Connection edits a Template no Transactional send referenced, and the tool stays listed.
func TestAConnectionWithoutMCPSendEditsATemplateNoTransactionalSendReferenced(t *testing.T) {
	env := testhelper.Setup(t)
	sendTransactional(t, env, fixtures.TemplateWithLinkID)
	s := env.MCPClient(t, env.ConnectionBearer(t, fixtures.OwnerJohnEmail, templateScopes...))

	res := renameSubject(t, s, fixtures.TemplateAuthoredID)

	assert.False(t, res.IsError, text(t, res))
	assert.Contains(t, listedTools(t, s), "templates_update")
}

// A hand-made API token, a Personal token and a Connection with mcp:send edit both a Template a
// Transactional send referenced and one none did: the lock is a Connection's without mcp:send alone.
func TestTheTransactionalTemplateLockSparesTokensAndAConnectionWithMCPSend(t *testing.T) {
	for name, bearer := range map[string]func(*testing.T, *testhelper.TestEnv) string{
		"the Workspace's API token": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.ScopedBearer(t, templateScopes...)
		},
		"a Personal token": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.PersonalBearer(t, fixtures.OwnerJohnEmail, templateScopes...)
		},
		"a Connection with mcp:send": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.ConnectionBearer(t, fixtures.OwnerJohnEmail, append([]apitokens.Scope{apitokens.ScopeMcpSend}, templateScopes...)...)
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			sendTransactional(t, env, fixtures.TemplateWithLinkID)
			s := env.MCPClient(t, bearer(t, env))

			latched := renameSubject(t, s, fixtures.TemplateWithLinkID)
			unlatched := renameSubject(t, s, fixtures.TemplateAuthoredID)

			assert.False(t, latched.IsError, text(t, latched))
			assert.False(t, unlatched.IsError, text(t, unlatched))
		})
	}
}
