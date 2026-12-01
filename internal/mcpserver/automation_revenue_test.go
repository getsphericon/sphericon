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
// figures it was computed from. The shop reports a cart left by Bea and by Dot, Lacuna's cart
// Automation texts each of them a Short tracked link, Bea follows hers and the shop reports her
// Order.
func TestAnAgentReadsAnAutomationsRevenuePerRecipientWithItsBasis(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	env.ShopEvent(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "cart_abandoned")
	env.ShopEvent(t, fixtures.LacunaID, fixtures.ContactLacunaDotPhone, "cart_abandoned")
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed",
		map[string]string{"order_id": `"B-1"`, "total": "20.00", "currency": `"USD"`})
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeAutomationsRead))

	res := call(t, s, "automations_report", map[string]any{"id": testhelper.ID(fixtures.AutomationLacunaSmsCartID)})

	require.False(t, res.IsError, text(t, res))
	report := decode(t, text(t, res))
	perRecipient := object(t, report, "revenuePerRecipient")
	assert.Equal(t, map[string]any{"reportingCurrency": "USD", "amount": float64(2000), "trackedMessages": float64(2), "value": float64(1000)},
		lo.OmitByKeys(perRecipient, []string{"creditClosesAt"}))
	assert.NotNil(t, perRecipient["creditClosesAt"])
}

// The same on an Automation's whole history: Dot granted tracking, Bea did not, and Lacuna's default
// turned to dont_track after Bea's Order withdraws her text (ADR 0120). Her text and its credit
// leave the figure, while the revenue keeps her Order.
func TestAnAgentReadsAWithdrawnTextOutOfAnAutomationsRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	env.GrantTextTracking(t, fixtures.LacunaID, fixtures.ContactLacunaDotPhone)
	env.ShopEvent(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "cart_abandoned")
	env.ShopEvent(t, fixtures.LacunaID, fixtures.ContactLacunaDotPhone, "cart_abandoned")
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed",
		map[string]string{"order_id": `"B-1"`, "total": "20.00", "currency": `"USD"`})
	env.TurnTrackingDefaultOff(t, fixtures.LacunaOwnerLenaEmail, fixtures.LacunaPublicID)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeAutomationsRead))

	res := call(t, s, "automations_report", map[string]any{"id": testhelper.ID(fixtures.AutomationLacunaSmsCartID)})

	require.False(t, res.IsError, text(t, res))
	report := decode(t, text(t, res))
	assert.Equal(t, map[string]any{"reportingCurrency": "USD", "orders": float64(1), "amount": float64(2000)}, object(t, report, "revenue"))
	perRecipient := object(t, report, "revenuePerRecipient")
	assert.Equal(t, map[string]any{"reportingCurrency": "USD", "amount": float64(0), "trackedMessages": float64(1), "value": float64(0)},
		lo.OmitByKeys(perRecipient, []string{"creditClosesAt"}))
}

// The same per send Step (ADR 0191): the cart Automation's one Step, in its one version and by its
// id, carries Bea's Order over the two texts it sent.
func TestAnAgentReadsAStepsRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	env.ShopEvent(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "cart_abandoned")
	env.ShopEvent(t, fixtures.LacunaID, fixtures.ContactLacunaDotPhone, "cart_abandoned")
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed",
		map[string]string{"order_id": `"B-1"`, "total": "20.00", "currency": `"USD"`})
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeAutomationsRead))

	res := call(t, s, "automations_report", map[string]any{"id": testhelper.ID(fixtures.AutomationLacunaSmsCartID)})

	require.False(t, res.IsError, text(t, res))
	report := decode(t, text(t, res))
	want := map[string]any{"reportingCurrency": "USD", "amount": float64(2000), "trackedMessages": float64(2), "value": float64(1000)}
	step := object(t, item(t, report, "steps", 0), "revenuePerRecipient")
	versionStep := object(t, item(t, report, "versionSteps", 0), "revenuePerRecipient")
	assert.Equal(t, want, lo.OmitByKeys(step, []string{"creditClosesAt"}))
	assert.Equal(t, want, lo.OmitByKeys(versionStep, []string{"creditClosesAt"}))
	assert.NotNil(t, step["creditClosesAt"])
}
