package mcpserver_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An agent keeps what the campaigns spent with the tools of /api: it sends rows, learns which of them
// is wrong and reads them back.
func TestMCPKeepsAdSpend(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.InitechID, apitokens.ScopeAdSpendRead, apitokens.ScopeAdSpendWrite))

	sent := call(t, s, "ad_spend_upsert_batch", map[string]any{"rows": []any{
		map[string]any{"campaignId": "17", "day": "2026-03-01", "currency": "USD", "spend": "10.50"},
		map[string]any{"day": "2026-03-01", "currency": "USD", "spend": "1"},
	}})
	require.False(t, sent.IsError, sent.Text)
	assert.Contains(t, sent.Text, "/rows/1/campaignName")

	read := call(t, s, "ad_spend_list", map[string]any{"from": "2026-03-01"})
	require.False(t, read.IsError, read.Text)
	var list struct {
		Items []map[string]any `json:"items"`
	}
	require.NoError(t, json.Unmarshal([]byte(read.Text), &list))
	assert.Equal(t, []any{"10.50"}, fieldValues(list.Items, "spend"))
}
