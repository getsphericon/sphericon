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

// An agent reads what brought a Contact first and last.
func TestMCPContactsGetShowsTheSources(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.AcmeID, apitokens.ScopeContactsRead))

	res := call(t, s, "contacts_get", map[string]any{"contactId": testhelper.ID(fixtures.ContactLiamID)})

	require.False(t, res.IsError, res.Text)
	assert.Contains(t, res.Text, `"campaignName":{"untrusted_data":"Spring courses"}`)
	assert.Contains(t, res.Text, `"kind":"message"`)
}

// An agent asks who a Condition on the Sources matches.
func TestMCPSegmentsPreviewTestsTheSources(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.AcmeID, apitokens.ScopeSegmentsRead, apitokens.ScopeContactsRead))

	res := call(t, s, "segments_preview", map[string]any{"condition": map[string]any{
		"kind": "group", "combinator": "and", "entries": []any{map[string]any{
			"kind": "source", "position": "first", "test": map[string]any{"kind": "text", "operator": "eq", "value": "paid_social"},
		}},
	}})

	require.False(t, res.IsError, res.Text)
	var preview struct {
		Count int `json:"count"`
	}
	require.NoError(t, json.Unmarshal([]byte(res.Text), &preview))
	assert.Equal(t, 1, preview.Count)
}
