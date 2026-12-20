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

// An agent reads an Automation's Revenue per recipient over MCP as /api gives it (ADR 0191), with the
// figures it was computed from. The shop reported a cart left by Cartwheel's four texters, its cart
// Automation texted each of them a Short tracked link, Bea followed hers and the shop reported her
// Order.
func TestAnAgentReadsAnAutomationsRevenuePerRecipientWithItsBasis(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.CartwheelID, apitokens.ScopeAutomationsRead))

	res := call(t, s, "automations_report", map[string]any{"automationId": testhelper.ID(fixtures.AutomationCartwheelCartID)})

	require.False(t, res.IsError, res.Text)
	report := decode(t, res.Text)
	perRecipient := object(t, report, "revenuePerRecipient")
	assert.Equal(t, map[string]any{"reportingCurrency": "USD", "amount": float64(2000), "trackedMessages": float64(4), "value": float64(500)},
		lo.OmitByKeys(perRecipient, []string{"creditClosesAt"}))
	assert.NotNil(t, perRecipient["creditClosesAt"])
}

// The same on an Automation's whole history: Ada and Dot granted tracking, Bea did not, and Cartwheel's
// default turned to dont_track after the Orders of Ada and Bea withdraws Bea's text (ADR 0120). Her
// text and its credit leave the figure, while the revenue keeps her Order.
func TestAnAgentReadsAWithdrawnTextOutOfAnAutomationsRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.CartwheelID, apitokens.ScopeAutomationsRead))
	args := map[string]any{"automationId": testhelper.ID(fixtures.AutomationCartwheelCartTwoOrdersID)}
	beforeRes := call(t, s, "automations_report", args)
	require.False(t, beforeRes.IsError, beforeRes.Text)
	before := object(t, decode(t, beforeRes.Text), "revenuePerRecipient")
	require.Equal(t, map[string]any{"reportingCurrency": "USD", "amount": float64(5000), "trackedMessages": float64(4), "value": float64(1250)},
		lo.OmitByKeys(before, []string{"creditClosesAt"}), "all four texts are tracked before the withdrawal")

	// test writes: the default turned off is the withdrawal under test: the credited text leaves the report's figure
	env.TurnTrackingDefaultOff(t, fixtures.CartwheelOwnerCleoEmail, fixtures.CartwheelID)

	res := call(t, s, "automations_report", args)

	require.False(t, res.IsError, res.Text)
	report := decode(t, res.Text)
	revenue := object(t, report, "revenue")
	assert.Equal(t, map[string]any{"reportingCurrency": "USD", "orders": float64(2), "amount": float64(5000)}, revenue)
	perRecipient := object(t, report, "revenuePerRecipient")
	assert.Equal(t, map[string]any{"reportingCurrency": "USD", "amount": float64(3000), "trackedMessages": float64(2), "value": float64(1500)},
		lo.OmitByKeys(perRecipient, []string{"creditClosesAt"}))
}

// The same per send Step (ADR 0191): the cart Automation's one Step, in its one version and by its
// id, carries Bea's Order over the four texts it sent.
func TestAnAgentReadsAStepsRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.CartwheelID, apitokens.ScopeAutomationsRead))

	res := call(t, s, "automations_report", map[string]any{"automationId": testhelper.ID(fixtures.AutomationCartwheelCartID)})

	require.False(t, res.IsError, res.Text)
	report := decode(t, res.Text)
	want := map[string]any{"reportingCurrency": "USD", "amount": float64(2000), "trackedMessages": float64(4), "value": float64(500)}
	step := object(t, item(t, report, "steps", 0), "revenuePerRecipient")
	versionStep := object(t, item(t, report, "versionSteps", 0), "revenuePerRecipient")
	assert.Equal(t, want, lo.OmitByKeys(step, []string{"creditClosesAt"}))
	assert.Equal(t, want, lo.OmitByKeys(versionStep, []string{"creditClosesAt"}))
	assert.NotNil(t, step["creditClosesAt"])
}
