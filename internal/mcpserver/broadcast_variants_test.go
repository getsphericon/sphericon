package mcpserver_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The MCP tools are the External API's (ADR 0152): a Broadcast is created with its one Variant and
// reads it back, and a ninth Variant is refused, naming `variants`.
func TestMCPBroadcastCarriesItsVariants(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite))
	variant := map[string]any{"channel": "sms", "text": "Hi"}

	// test writes: the SMS Broadcast with one Variant is stored, the one with nine is refused
	made := call(t, s, "sms_broadcasts_create", map[string]any{"name": "One variant", "variants": []any{variant}})
	refused := call(t, s, "sms_broadcasts_create", map[string]any{"name": "Nine variants", "variants": slices.Repeat([]any{variant}, 9)})
	stored := scoped.New(env.DB, fixtures.AcmeID).Broadcast().Query().Where(broadcast.Name("Nine variants")).ExistX(ctx)

	require.False(t, made.IsError, made.Text)
	answer := decode(t, made.Text)
	text := item(t, answer, "variants", 0)["text"]
	assert.Equal(t, wrapped("Hi"), text)
	assert.True(t, refused.IsError)
	assert.Contains(t, refused.Text, "variants")
	assert.False(t, stored, "a refused create stores nothing")
}

// Picking the Winner is authoring (ADR 0152): a Connection without mcp:send lists the tool and picks,
// and the answer names the Winner.
func TestMCPPicksTheWinnerWithoutTheSendScope(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.DuetID, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite))
	// test writes: the pick under test
	picked := call(t, s, "email_broadcasts_pick_winner", map[string]any{
		"broadcastId": string(testhelper.EID[externalapi.EntityID](fixtures.BroadcastDuetTestingID)),
		"variantId":   string(testhelper.EID[externalapi.EntityID](fixtures.BroadcastVariantDuetTestingBID)),
	})

	require.False(t, picked.IsError, picked.Text)
	got := decode(t, picked.Text)
	winner, verdict := got["winnerVariantId"], got["winnerVerdict"]
	assert.Equal(t, string(testhelper.EID[externalapi.EntityID](fixtures.BroadcastVariantDuetTestingBID)), winner)
	assert.Equal(t, "picked_by_hand", verdict)
}
