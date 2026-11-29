package mcpserver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Segment's read over MCP lists the Connection that renamed it, its client's self-declared name
// and host wrapped as data (ADR 0132). Fixture: Acme's Newsletter Segment.
func TestASegmentsReadOverMCPListsItsAuthorsWithTheClientWrapped(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.AgentConnectionBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite))
	id := testhelper.ID(fixtures.SegmentNewsletterID)
	read := call(t, s, "segments_get", map[string]any{"id": id})
	require.False(t, read.IsError, text(t, read))
	renamed := call(t, s, "segments_update", map[string]any{"id": id, "revision": decode(t, text(t, read))["revision"], "name": "Renamed by an agent"})
	require.False(t, renamed.IsError, text(t, renamed))

	res := call(t, s, "segments_get", map[string]any{"id": id})

	require.False(t, res.IsError, text(t, res))
	author := item(t, decode(t, text(t, res)), "authors", 0)
	assert.Equal(t, "connection", author["kind"])
	assert.Equal(t, map[string]any{"name": wrapped("Example Agent"), "host": wrapped("agent.example")}, object(t, author, "client"))
	assert.Equal(t, fixtures.MemberMaryName, object(t, author, "user")["name"])
}

// A Template's read over MCP lists the Connection that edited it the same way. Fixture: Acme's
// Product update Template, which no Transactional send referenced.
func TestATemplatesReadOverMCPListsItsAuthorsWithTheClientWrapped(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.AgentConnectionBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite))
	id := testhelper.ID(fixtures.TemplateAuthoredID)
	read := call(t, s, "templates_get", map[string]any{"id": id})
	require.False(t, read.IsError, text(t, read))
	edited := call(t, s, "templates_update", map[string]any{"id": id, "revision": decode(t, text(t, read))["revision"], "name": "Edited by an agent"})
	require.False(t, edited.IsError, text(t, edited))

	res := call(t, s, "templates_get", map[string]any{"id": id})

	require.False(t, res.IsError, text(t, res))
	author := item(t, decode(t, text(t, res)), "authors", 0)
	assert.Equal(t, "connection", author["kind"])
	assert.Equal(t, map[string]any{"name": wrapped("Example Agent"), "host": wrapped("agent.example")}, object(t, author, "client"))
}
