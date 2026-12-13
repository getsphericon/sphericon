package mcpserver_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An agent reads what a Broadcast earned over MCP as /api gives it (ADR 0191): its orders, its
// revenue and its Revenue per recipient with the figures it was computed from. Lacuna's SMS offer
// goes to its four texters, Bea follows her Short tracked link and the shop reports her Order.
func TestAnAgentReadsABroadcastsRevenuePerRecipientWithItsBasis(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	// test writes: the Broadcast send is the message whose attributed revenue the test reads
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastLacunaSmsOfferID)
	require.NoError(t, err)
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	// test writes: the shop's order is the conversion whose attributed revenue the test reads
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed",
		map[string]string{"order_id": `"B-1"`, "total": "20.00", "currency": `"USD"`})
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeBroadcastsRead))

	res := call(t, s, "broadcasts_report", map[string]any{"id": testhelper.ID(fixtures.BroadcastLacunaSmsOfferID)})

	require.False(t, res.IsError, res.Text)
	report := decode(t, res.Text)
	revenue := object(t, report, "revenue")
	assert.Equal(t, map[string]any{"reportingCurrency": "USD", "orders": float64(1), "amount": float64(2000)}, revenue)
	perRecipient := object(t, report, "revenuePerRecipient")
	assert.Equal(t, map[string]any{"reportingCurrency": "USD", "amount": float64(2000), "trackedMessages": float64(4), "value": float64(500)},
		lo.OmitByKeys(perRecipient, []string{"creditClosesAt"}))
	assert.NotNil(t, perRecipient["creditClosesAt"])
}

// Over MCP too, a text whose tracking Lacuna's default withdrew after its Order counts on neither
// side of the figure, while the revenue keeps the Order (ADR 0120): Ada, Cyd and Dot granted
// tracking, Bea did not.
func TestAnAgentReadsAWithdrawnTextOutOfABroadcastsRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	// test writes: the consent import is the Destination's decision whose effect on the attributed revenue the test reads
	env.GrantTextTracking(t, fixtures.LacunaID, fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaCydPhone, fixtures.ContactLacunaDotPhone)
	// test writes: the Broadcast send is the message whose attributed revenue the test reads
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastLacunaSmsOfferID)
	require.NoError(t, err)
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	// test writes: the shop's order is the conversion whose attributed revenue the test reads
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed",
		map[string]string{"order_id": `"B-1"`, "total": "20.00", "currency": `"USD"`})
	// test writes: the default switch withdraws the tracking of the sent messages, the transition whose revenue the test reads
	env.TurnTrackingDefaultOff(t, fixtures.LacunaOwnerLenaEmail, fixtures.LacunaID)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeBroadcastsRead))

	res := call(t, s, "broadcasts_report", map[string]any{"id": testhelper.ID(fixtures.BroadcastLacunaSmsOfferID)})

	require.False(t, res.IsError, res.Text)
	report := decode(t, res.Text)
	revenue := object(t, report, "revenue")
	assert.Equal(t, map[string]any{"reportingCurrency": "USD", "orders": float64(1), "amount": float64(2000)}, revenue)
	perRecipient := object(t, report, "revenuePerRecipient")
	assert.Equal(t, map[string]any{"reportingCurrency": "USD", "amount": float64(0), "trackedMessages": float64(3), "value": float64(0)},
		lo.OmitByKeys(perRecipient, []string{"creditClosesAt"}))
}
