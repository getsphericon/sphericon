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
