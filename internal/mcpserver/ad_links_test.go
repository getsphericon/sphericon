package mcpserver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A campaign parameter is whatever a visitor's address said, so an agent reads it as data.
func TestTheCampaignParametersOfAdLinksReadAsUntrusted(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearerFor(t, fixtures.AdLinksID, apitokens.ScopeAnalyticsRead)

	got := call(t, env.MCPClient(t, bearer), "ad_links_get", map[string]any{})

	require.False(t, got.IsError, got.Text)
	assert.Contains(t, got.Text, `"campaign":{"untrusted_data":"Spring"}`)
}
