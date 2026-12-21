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

// An agent reads what a Broadcast earned over MCP as /api gives it (ADR 0191): its orders, its
// revenue and its Revenue per recipient with the figures it was computed from. Pennant's SMS offer
// went to its four texters, Bea followed her Short tracked link and the shop reported her Order.
func TestAnAgentReadsABroadcastsRevenuePerRecipientWithItsBasis(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.PennantID, apitokens.ScopeBroadcastsRead))

	res := call(t, s, "sms_broadcasts_report", map[string]any{"broadcastId": testhelper.ID(fixtures.BroadcastPennantOfferID)})

	require.False(t, res.IsError, res.Text)
	report := decode(t, res.Text)
	revenue := object(t, report, "revenue")
	assert.Equal(t, map[string]any{"reportingCurrency": "USD", "orders": float64(1), "amount": float64(2000)}, revenue)
	perRecipient := object(t, report, "revenuePerRecipient")
	assert.Equal(t, map[string]any{"reportingCurrency": "USD", "amount": float64(2000), "trackedMessages": float64(4), "value": float64(500)},
		lo.OmitByKeys(perRecipient, []string{"creditClosesAt"}))
	assert.NotNil(t, perRecipient["creditClosesAt"])
}

// Over MCP too, a text whose tracking Pennant's default withdraws after its Order counts on neither
// side of the figure, while the revenue keeps the Order (ADR 0120): Ada and Dot granted tracking, Bea
// did not.
func TestAnAgentReadsAWithdrawnTextOutOfABroadcastsRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.PennantID, apitokens.ScopeBroadcastsRead))
	args := map[string]any{"broadcastId": testhelper.ID(fixtures.BroadcastPennantTwoOrdersID)}
	beforeRes := call(t, s, "sms_broadcasts_report", args)
	require.False(t, beforeRes.IsError, beforeRes.Text)
	before := object(t, decode(t, beforeRes.Text), "revenuePerRecipient")
	require.Equal(t, map[string]any{"reportingCurrency": "USD", "amount": float64(5000), "trackedMessages": float64(4), "value": float64(1250)},
		lo.OmitByKeys(before, []string{"creditClosesAt"}), "all four texts are tracked before the withdrawal")

	// test writes: the default turned off is the withdrawal under test: the credited text leaves the report's figure
	env.TurnTrackingDefaultOff(t, fixtures.PennantOwnerPiaEmail, fixtures.PennantID)

	res := call(t, s, "sms_broadcasts_report", args)

	require.False(t, res.IsError, res.Text)
	report := decode(t, res.Text)
	revenue := object(t, report, "revenue")
	assert.Equal(t, map[string]any{"reportingCurrency": "USD", "orders": float64(2), "amount": float64(5000)}, revenue)
	perRecipient := object(t, report, "revenuePerRecipient")
	assert.Equal(t, map[string]any{"reportingCurrency": "USD", "amount": float64(3000), "trackedMessages": float64(2), "value": float64(1500)},
		lo.OmitByKeys(perRecipient, []string{"creditClosesAt"}))
}
