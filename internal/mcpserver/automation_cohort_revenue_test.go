package mcpserver_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An agent reads an Automation's periods by send cohort over MCP as /api gives them (ADR 0191), and
// the daily series carries no figure. Cartwheel's last-week cart Automation texted its four texters
// 10 days ago; 2 days ago Bea followed her text's link and the shop reported her Order: last week's
// figure counts it.
func TestAnAgentReadsAnAutomationsPeriodsBySendCohort(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.CartwheelID, apitokens.ScopeAutomationsRead))

	res := call(t, s, "automations_report", map[string]any{"automationId": testhelper.ID(fixtures.AutomationCartwheelCartLastWeekID), "period": "7d"})

	require.False(t, res.IsError, res.Text)
	results := object(t, decode(t, res.Text), "results")
	previous := object(t, object(t, results, "previous"), "revenuePerRecipient")
	assert.Equal(t, map[string]any{"reportingCurrency": "USD", "amount": float64(2000), "trackedMessages": float64(4), "value": float64(500)},
		lo.OmitByKeys(previous, []string{"creditClosesAt"}))
	assert.NotNil(t, previous["creditClosesAt"])
	current := object(t, object(t, results, "current"), "revenuePerRecipient")
	assert.Equal(t, map[string]any{"reportingCurrency": "USD", "amount": float64(0), "trackedMessages": float64(0), "value": nil, "creditClosesAt": nil}, current)
	series, ok := results["series"].([]any)
	require.True(t, ok)
	require.NotEmpty(t, series)
	point, ok := series[0].(map[string]any)
	require.True(t, ok)
	assert.NotContains(t, point, "revenuePerRecipient")
}
