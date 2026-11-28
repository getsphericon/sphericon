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

// The review of a Broadcast is an authoring read (ADR 0132): a Connection without mcp:send reads it
// over MCP, and it reads as it does through /site and /api, its client's self-declared name and
// host wrapped as data. Fixture: Acme's draft Broadcast, which a Connection of the client with a
// host renames.
func TestAConnectionWithoutMCPSendReadsTheReviewWithItsClientWrapped(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.AgentConnectionBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite)
	s := env.MCPClient(t, bearer)
	read := call(t, s, "broadcasts_get", map[string]any{"id": testhelper.ID(fixtures.BroadcastDraftID)})
	require.False(t, read.IsError, text(t, read))
	renamed := call(t, s, "broadcasts_update", map[string]any{
		"id": testhelper.ID(fixtures.BroadcastDraftID), "revision": decode(t, text(t, read))["revision"], "name": "Renamed by an agent",
	})
	require.False(t, renamed.IsError, text(t, renamed))

	res := call(t, s, "broadcasts_review", map[string]any{"id": testhelper.ID(fixtures.BroadcastDraftID)})

	require.False(t, res.IsError, text(t, res))
	author := item(t, decode(t, text(t, res)), "authors", 0)
	assert.Equal(t, "connection", author["kind"])
	assert.Equal(t, map[string]any{"name": wrapped("Example Agent"), "host": wrapped("agent.example")}, object(t, author, "client"))
	assert.Equal(t, fixtures.MemberMaryName, object(t, author, "user")["name"])

	api, err := env.ExternalWithToken(t, bearer).BroadcastsReview(t.Context(), externalapi.BroadcastsReviewParams{ID: externalapi.EntityId(fixtures.BroadcastDraftID)})
	require.NoError(t, err)
	site, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteBroadcastsReview(t.Context(),
		siteapi.SiteBroadcastsReviewParams{WorkspaceId: fixtures.AcmePublicID, ID: siteapi.EntityId(fixtures.BroadcastDraftID)})
	require.NoError(t, err)
	revision := decode(t, text(t, res))["revision"]
	assert.InDelta(t, float64(api.Revision), revision, 0)
	assert.Equal(t, int64(api.Revision), int64(site.Revision))
	assert.Equal(t, api.Authors[0].Client.Value.Host.Value, site.Authors[0].Client.Value.Host.Value)
	assert.Equal(t, api.Authors[0].User.Value.ID.Value, externalapi.EntityId(site.Authors[0].User.Value.ID.Value))
}
