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

// templateScopes are what an Agent connection that drafts Templates is granted: no send.
var templateScopes = []apitokens.Scope{apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite}

// sendTransactional sends a Transactional email of the Acme Template id through a hand-made token,
// so that a Transactional send references it from then on.
func sendTransactional(t *testing.T, env *testhelper.TestEnv, id int64) {
	t.Helper()
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeMcpSend, apitokens.ScopeEmailsSend, apitokens.ScopeTemplatesRead))
	res := call(t, s, "emails_send", map[string]any{"templateId": testhelper.ID(id), "destination": fixtures.ContactAliceEmail})
	require.False(t, res.IsError, res.Text)
}

// renameSubject reads the Template id through s and writes a new subject on the revision it read.
func renameSubject(t *testing.T, s *mcp.ClientSession, id int64) toolReply {
	t.Helper()
	read := call(t, s, "templates_get", map[string]any{"templateId": testhelper.ID(id)})
	require.False(t, read.IsError, read.Text)
	revision := decode(t, read.Text)["revision"].(float64)
	return call(t, s, "templates_update", map[string]any{"templateId": testhelper.ID(id), "ifMatch": testhelper.ETag(int64(revision)), "subject": "Changed by an agent"})
}

// A Template a Transactional send referenced is send-class over MCP (ADR 0132): an Agent connection without
// mcp:send is refused when it edits it, with a refusal that names mcp:send. Fixture: Acme's
// TemplateWithLink, which no send referenced before the test sends it.
func TestAnAgentConnectionWithoutMCPSendCannotEditATemplateATransactionalSendReferenced(t *testing.T) {
	env := testhelper.Setup(t)
	sendTransactional(t, env, fixtures.TemplateWithLinkID)
	s := env.MCPClient(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, templateScopes...))

	res := renameSubject(t, s, fixtures.TemplateWithLinkID)

	assert.True(t, res.IsError)
	assert.Contains(t, res.Text, string(apitokens.ScopeMcpSend))
}

// The same Agent connection edits a Template no Transactional send referenced, and the tool stays listed.
func TestAnAgentConnectionWithoutMCPSendEditsATemplateNoTransactionalSendReferenced(t *testing.T) {
	env := testhelper.Setup(t)
	sendTransactional(t, env, fixtures.TemplateWithLinkID)
	s := env.MCPClient(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, templateScopes...))

	res := renameSubject(t, s, fixtures.TemplateAuthoredID)

	assert.False(t, res.IsError, res.Text)
	available := listedTools(t, s)
	assert.Contains(t, available, "templates_update")
}

// A hand-made API token, a Personal token and an Agent connection with mcp:send edit both a Template a
// Transactional send referenced and one none did: the lock is an Agent connection's without mcp:send alone.
func TestTheTransactionalTemplateLockSparesTokensAndAnAgentConnectionWithMCPSend(t *testing.T) {
	for name, bearer := range map[string]func(*testing.T, *testhelper.TestEnv) string{
		"the Workspace's API token": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.ScopedBearer(t, templateScopes...)
		},
		"a Personal token": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.PersonalBearer(t, fixtures.OwnerJohnEmail, templateScopes...)
		},
		"an Agent connection with mcp:send": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, append([]apitokens.Scope{apitokens.ScopeMcpSend}, templateScopes...)...)
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			sendTransactional(t, env, fixtures.TemplateWithLinkID)
			s := env.MCPClient(t, bearer(t, env))

			latched := renameSubject(t, s, fixtures.TemplateWithLinkID)
			unlatched := renameSubject(t, s, fixtures.TemplateAuthoredID)

			assert.False(t, latched.IsError, latched.Text)
			assert.False(t, unlatched.IsError, unlatched.Text)
		})
	}
}
