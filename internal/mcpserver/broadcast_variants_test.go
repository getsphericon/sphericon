package mcpserver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The MCP tools are the External API's (ADR 0152): a Broadcast is created with its one Variant and
// reads it back, and a second Variant is refused, naming `variants`.
func TestMCPBroadcastCarriesOneVariant(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite))
	variant := map[string]any{"channel": "sms", "text": "Hi"}

	// test writes: the SMS Broadcast with one Variant is stored, the one with two is refused
	made := call(t, s, "sms_broadcasts_create", map[string]any{"name": "One variant", "variants": []any{variant}})
	refused := call(t, s, "sms_broadcasts_create", map[string]any{"name": "Two variants", "variants": []any{variant, variant}})
	stored := env.DB.Scoped(fixtures.AcmeID).Broadcast().Query().Where(broadcast.Name("Two variants")).ExistX(ctx)

	require.False(t, made.IsError, made.Text)
	answer := decode(t, made.Text)
	text := item(t, answer, "variants", 0)["text"]
	assert.Equal(t, wrapped("Hi"), text)
	assert.True(t, refused.IsError)
	assert.Contains(t, refused.Text, "variants")
	assert.False(t, stored, "a refused create stores nothing")
}
