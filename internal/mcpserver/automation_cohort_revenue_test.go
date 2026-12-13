package mcpserver_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An agent reads an Automation's periods by send cohort over MCP as /api gives them (ADR 0191), and
// the daily series carries no figure. Lacuna's cart Automation texts Bea and Dot; a week later Bea
// follows her text's link and the shop reports her Order: last week's figure counts it.
func TestAnAgentReadsAnAutomationsPeriodsBySendCohort(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	env.LacunaTwilio(t)
	// test writes: the shop's cart_abandoned event is the first step of the attribution chain whose revenue the test reads
	env.ShopEvent(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "cart_abandoned")
	// test writes: the shop's cart_abandoned event is the first step of the attribution chain whose revenue the test reads
	env.ShopEvent(t, fixtures.LacunaID, fixtures.ContactLacunaDotPhone, "cart_abandoned")
	clock.Advance(8 * 24 * time.Hour)
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	clock.Advance(time.Minute)
	// test writes: the shop's order is the conversion whose attributed revenue the test reads
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed",
		map[string]string{"order_id": `"B-1"`, "total": "20.00", "currency": `"USD"`})
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeAutomationsRead))

	res := call(t, s, "automations_report", map[string]any{"id": testhelper.ID(fixtures.AutomationLacunaSmsCartID), "period": "7d"})

	require.False(t, res.IsError, res.Text)
	results := object(t, decode(t, res.Text), "results")
	previous := object(t, object(t, results, "previous"), "revenuePerRecipient")
	assert.Equal(t, map[string]any{"reportingCurrency": "USD", "amount": float64(2000), "trackedMessages": float64(2), "value": float64(1000)},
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
