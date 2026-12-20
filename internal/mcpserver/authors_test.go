package mcpserver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Segment's read over MCP lists the Agent connection that renamed it, its client's self-declared name
// and host wrapped as data (ADR 0132). Fixture: Acme's Newsletter Segment.
func TestASegmentsReadOverMCPListsItsAuthorsWithTheClientWrapped(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.MetadataClientBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite))
	id := testhelper.ID(fixtures.SegmentNewsletterID)
	read := call(t, s, "segments_get", map[string]any{"segmentId": id})
	require.False(t, read.IsError, read.Text)
	renamed := call(t, s, "segments_update", map[string]any{"segmentId": id, "ifMatch": testhelper.ETag(int64(decode(t, read.Text)["revision"].(float64))), "name": "Renamed by an agent"})
	require.False(t, renamed.IsError, renamed.Text)

	res := call(t, s, "segments_get", map[string]any{"segmentId": id})

	require.False(t, res.IsError, res.Text)
	author := item(t, decode(t, res.Text), "authors", 0)
	assert.Equal(t, "agent_connection", author["kind"])
	clientInfo := object(t, author, "client")
	assert.Equal(t, map[string]any{"name": wrapped("Example Agent"), "host": wrapped("agent.example")}, clientInfo)
	userInfo := object(t, author, "user")
	assert.Equal(t, fixtures.MemberMaryName, userInfo["name"])
}

// A Template's read over MCP lists the Agent connection that edited it the same way. Fixture: Acme's
// Product update Template, which no Transactional send referenced.
func TestATemplatesReadOverMCPListsItsAuthorsWithTheClientWrapped(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.MetadataClientBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite))
	id := testhelper.ID(fixtures.TemplateAuthoredID)
	read := call(t, s, "templates_get", map[string]any{"templateId": id})
	require.False(t, read.IsError, read.Text)
	edited := call(t, s, "templates_update", map[string]any{"templateId": id, "ifMatch": testhelper.ETag(int64(decode(t, read.Text)["revision"].(float64))), "name": "Edited by an agent"})
	require.False(t, edited.IsError, edited.Text)

	res := call(t, s, "templates_get", map[string]any{"templateId": id})

	require.False(t, res.IsError, res.Text)
	author := item(t, decode(t, res.Text), "authors", 0)
	assert.Equal(t, "agent_connection", author["kind"])
	clientInfo := object(t, author, "client")
	assert.Equal(t, map[string]any{"name": wrapped("Example Agent"), "host": wrapped("agent.example")}, clientInfo)
}
