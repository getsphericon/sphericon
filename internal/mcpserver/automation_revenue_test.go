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
	// test writes: the shop's cart_abandoned event is the first step of the attribution chain whose revenue the test reads
	env.ShopEvent(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "cart_abandoned")
	// test writes: the shop's cart_abandoned event is the first step of the attribution chain whose revenue the test reads
	env.ShopEvent(t, fixtures.LacunaID, fixtures.ContactLacunaDotPhone, "cart_abandoned")
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	// test writes: the shop's order is the conversion whose attributed revenue the test reads
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed",
		map[string]string{"order_id": `"B-1"`, "total": "20.00", "currency": `"USD"`})
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeAutomationsRead))

	res := call(t, s, "automations_report", map[string]any{"id": testhelper.ID(fixtures.AutomationLacunaSmsCartID)})

	require.False(t, res.IsError, res.Text)
	report := decode(t, res.Text)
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
	// test writes: the consent import is the Destination's decision whose effect on the attributed revenue the test reads
	env.GrantTextTracking(t, fixtures.LacunaID, fixtures.ContactLacunaDotPhone)
	// test writes: the shop's cart_abandoned event is the first step of the attribution chain whose revenue the test reads
	env.ShopEvent(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "cart_abandoned")
	// test writes: the shop's cart_abandoned event is the first step of the attribution chain whose revenue the test reads
	env.ShopEvent(t, fixtures.LacunaID, fixtures.ContactLacunaDotPhone, "cart_abandoned")
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	// test writes: the shop's order is the conversion whose attributed revenue the test reads
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed",
		map[string]string{"order_id": `"B-1"`, "total": "20.00", "currency": `"USD"`})
	// test writes: the default switch withdraws the tracking of the sent messages, the transition whose revenue the test reads
	env.TurnTrackingDefaultOff(t, fixtures.LacunaOwnerLenaEmail, fixtures.LacunaID)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeAutomationsRead))

	res := call(t, s, "automations_report", map[string]any{"id": testhelper.ID(fixtures.AutomationLacunaSmsCartID)})

	require.False(t, res.IsError, res.Text)
	report := decode(t, res.Text)
	revenue := object(t, report, "revenue")
	assert.Equal(t, map[string]any{"reportingCurrency": "USD", "orders": float64(1), "amount": float64(2000)}, revenue)
	perRecipient := object(t, report, "revenuePerRecipient")
	assert.Equal(t, map[string]any{"reportingCurrency": "USD", "amount": float64(0), "trackedMessages": float64(1), "value": float64(0)},
		lo.OmitByKeys(perRecipient, []string{"creditClosesAt"}))
}

// The same per send Step (ADR 0191): the cart Automation's one Step, in its one version and by its
// id, carries Bea's Order over the two texts it sent.
func TestAnAgentReadsAStepsRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	// test writes: the shop's cart_abandoned event is the first step of the attribution chain whose revenue the test reads
	env.ShopEvent(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "cart_abandoned")
	// test writes: the shop's cart_abandoned event is the first step of the attribution chain whose revenue the test reads
	env.ShopEvent(t, fixtures.LacunaID, fixtures.ContactLacunaDotPhone, "cart_abandoned")
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	// test writes: the shop's order is the conversion whose attributed revenue the test reads
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed",
		map[string]string{"order_id": `"B-1"`, "total": "20.00", "currency": `"USD"`})
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeAutomationsRead))

	res := call(t, s, "automations_report", map[string]any{"id": testhelper.ID(fixtures.AutomationLacunaSmsCartID)})

	require.False(t, res.IsError, res.Text)
	report := decode(t, res.Text)
	want := map[string]any{"reportingCurrency": "USD", "amount": float64(2000), "trackedMessages": float64(2), "value": float64(1000)}
	step := object(t, item(t, report, "steps", 0), "revenuePerRecipient")
	versionStep := object(t, item(t, report, "versionSteps", 0), "revenuePerRecipient")
	assert.Equal(t, want, lo.OmitByKeys(step, []string{"creditClosesAt"}))
	assert.Equal(t, want, lo.OmitByKeys(versionStep, []string{"creditClosesAt"}))
	assert.NotNil(t, step["creditClosesAt"])
}
