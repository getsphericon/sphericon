package mcpserver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// "How did we do?" is one call without arguments (ADR 0370), and an agent reads why a period cannot
// be read in the answer.
func TestMCPReadsTheOverviewOfTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.EmporiumID, apitokens.ScopeAnalyticsRead))

	overview := call(t, s, "analytics_overview_get", nil)
	refused := call(t, s, "analytics_overview_get", map[string]any{"from": "2025-01-01", "to": "2026-06-30"})

	require.False(t, overview.IsError, overview.Text)
	email := item(t, decode(t, overview.Text), "channels", 0)
	assert.Equal(t, "email", email["channel"])
	assert.NotContains(t, email, "series")
	require.True(t, refused.IsError)
	assert.Contains(t, refused.Text, "366")
}
