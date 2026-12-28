package mcpserver_test

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An agent reads a Split's Results (ADR 0404) as the console and /api give them, with no status and
// no direction: no Result is called significant.
func TestAnAgentReadsASplitsResultsWithNoVerdict(t *testing.T) {
	env := testhelper.Setup(t)
	id := testhelper.ID(fixtures.AutomationJbSplitHoldoutID)
	token := env.ScopedBearerFor(t, fixtures.AcmeID, apitokens.ScopeAutomationsRead)

	site, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAutomationReportsGet(t.Context(), siteapi.SiteAutomationReportsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: siteapi.EntityID(id),
	})
	require.NoError(t, err)
	external, err := env.ExternalWithToken(t, token).AutomationsReport(t.Context(), externalapi.AutomationsReportParams{AutomationID: externalapi.EntityID(id)})
	require.NoError(t, err)
	mcp := call(t, env.MCPClient(t, token), "automations_report", map[string]any{"automationId": id})
	require.False(t, mcp.IsError, mcp.Text)

	require.NotEmpty(t, site.Splits)
	require.NotEmpty(t, external.Splits)
	siteJSON, err := json.Marshal(site.Splits[0].WorkspaceResults)
	require.NoError(t, err)
	externalJSON, err := json.Marshal(external.Splits[0].WorkspaceResults)
	require.NoError(t, err)
	split := item(t, decode(t, mcp.Text), "splits", 0)
	mcpJSON, err := json.Marshal(split["workspaceResults"])
	require.NoError(t, err)
	assert.JSONEq(t, string(siteJSON), string(externalJSON))
	assert.JSONEq(t, string(siteJSON), string(mcpJSON))
	comparison := item(t, item(t, split, "workspaceResults", 0), "comparisons", 0)
	keys := slices.Sorted(maps.Keys(comparison))
	// No bound either: the fixture's Split has nobody counted, so the interval has no width.
	assert.Equal(t, []string{"control", "difference", "path"}, keys)
}
