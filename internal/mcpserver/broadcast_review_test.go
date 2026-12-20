package mcpserver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The review of a Broadcast is an authoring read (ADR 0132): an Agent connection without mcp:send reads it
// over MCP, and it reads as it does through /site and /api, its client's self-declared name and
// host wrapped as data. Fixture: Acme's draft Broadcast, which an Agent connection of the client with a
// host renames.
func TestAnAgentConnectionWithoutMCPSendReadsTheReviewWithItsClientWrapped(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.MetadataClientBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite)
	s := env.MCPClient(t, bearer)
	read := call(t, s, "broadcasts_get", map[string]any{"broadcastId": testhelper.ID(fixtures.BroadcastDraftID)})
	require.False(t, read.IsError, read.Text)
	renamed := call(t, s, "broadcasts_update", map[string]any{
		"broadcastId": testhelper.ID(fixtures.BroadcastDraftID), "ifMatch": testhelper.ETag(int64(decode(t, read.Text)["revision"].(float64))),
		"body": map[string]any{"channel": "email", "name": "Renamed by an agent"},
	})
	require.False(t, renamed.IsError, renamed.Text)

	res := call(t, s, "broadcasts_review", map[string]any{"broadcastId": testhelper.ID(fixtures.BroadcastDraftID)})

	require.False(t, res.IsError, res.Text)
	author := item(t, decode(t, res.Text), "authors", 0)
	assert.Equal(t, "agent_connection", author["kind"])
	clientInfo := object(t, author, "client")
	assert.Equal(t, map[string]any{"name": wrapped("Example Agent"), "host": wrapped("agent.example")}, clientInfo)
	userInfo := object(t, author, "user")
	assert.Equal(t, fixtures.MemberMaryName, userInfo["name"])

	api, err := env.ExternalWithToken(t, bearer).BroadcastsReview(t.Context(), externalapi.BroadcastsReviewParams{BroadcastId: testhelper.EID[externalapi.EntityId](fixtures.BroadcastDraftID)})
	require.NoError(t, err)
	site, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteBroadcastsReview(t.Context(),
		siteapi.SiteBroadcastsReviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: testhelper.EID[siteapi.EntityId](fixtures.BroadcastDraftID)})
	require.NoError(t, err)
	revision := decode(t, res.Text)["revision"]
	assert.InDelta(t, float64(api.Revision), revision, 0)
	assert.Equal(t, int64(api.Revision), int64(site.Revision))
	assert.Equal(t, api.Authors[0].Client.Value.Host.Value, site.Authors[0].Client.Value.Host.Value)
	assert.Equal(t, api.Authors[0].User.Value.ID.Value, externalapi.EntityId(site.Authors[0].User.Value.ID.Value))
}
