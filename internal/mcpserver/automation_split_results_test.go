package mcpserver_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An agent reads a Split's Results (ADR 0404) with no status and no direction: no Result is called
// significant. Nobody of the fixture's Split is counted, so the interval has no width and no bounds;
// the figures of a counted Split over MCP are compared with the frontend's in the site tests.
func TestAnAgentReadsASplitsResultsWithNoVerdict(t *testing.T) {
	env := testhelper.Setup(t)
	token := env.ScopedBearerFor(t, fixtures.AcmeID, apitokens.ScopeAutomationsRead)

	mcp := call(t, env.MCPClient(t, token), "automations_report", map[string]any{"automationId": testhelper.ID(fixtures.AutomationJbSplitHoldoutID)})

	require.False(t, mcp.IsError, mcp.Text)
	split := item(t, decode(t, mcp.Text), "splits", 0)
	comparison := item(t, item(t, split, "workspaceResults", 0), "comparisons", 0)
	keys := slices.Sorted(maps.Keys(comparison))
	assert.Equal(t, []string{"control", "difference", "path"}, keys)
}
