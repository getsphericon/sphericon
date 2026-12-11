package external_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// What a Broadcast earned, on /api (ADR 0064, ADR 0191): its report carries the Orders credited to
// it, their revenue and its Revenue per recipient. Lacuna's SMS offer goes to its four texters, Bea
// follows her Short tracked link and the shop reports her Order of 20.00.
func TestTheBroadcastReportCarriesItsOrdersRevenueAndRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastLacunaSmsOfferID)
	require.NoError(t, err)
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed",
		map[string]string{"order_id": `"B-1"`, "total": "20.00", "currency": `"USD"`})
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeBroadcastsRead))

	report, err := c.BroadcastsReport(t.Context(), externalapi.BroadcastsReportParams{ID: testhelper.EID[externalapi.EntityId](fixtures.BroadcastLacunaSmsOfferID)})

	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilCurrencyCode("USD"), report.Response.Revenue.ReportingCurrency)
	assert.EqualValues(t, 1, report.Response.Revenue.Orders)
	assert.EqualValues(t, 2000, report.Response.Revenue.Amount)
	perRecipient := report.Response.RevenuePerRecipient
	assert.EqualValues(t, 2000, perRecipient.Amount)
	assert.EqualValues(t, 4, perRecipient.TrackedMessages)
	assert.Equal(t, externalapi.NewNilFloat64(500), perRecipient.Value)
	assert.False(t, perRecipient.CreditClosesAt.Null)
}

// Bea's text is withdrawn by Lacuna's default turned to dont_track after her Order (ADR 0120): on
// /api the report's Revenue per recipient counts neither her text nor its credit, while its revenue
// keeps her Order. Ada, Cyd and Dot granted tracking, so their texts stay tracked.
func TestADefaultsWithdrawalTakesACreditedTextOutOfTheReportsRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	env.GrantTextTracking(t, fixtures.LacunaID, fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaCydPhone, fixtures.ContactLacunaDotPhone)
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastLacunaSmsOfferID)
	require.NoError(t, err)
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed",
		map[string]string{"order_id": `"B-1"`, "total": "20.00", "currency": `"USD"`})
	env.TurnTrackingDefaultOff(t, fixtures.LacunaOwnerLenaEmail, fixtures.LacunaID)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeBroadcastsRead))

	report, err := c.BroadcastsReport(t.Context(), externalapi.BroadcastsReportParams{ID: testhelper.EID[externalapi.EntityId](fixtures.BroadcastLacunaSmsOfferID)})

	require.NoError(t, err)
	assert.EqualValues(t, 2000, report.Response.Revenue.Amount, "the revenue keeps Bea's Order")
	perRecipient := report.Response.RevenuePerRecipient
	assert.Zero(t, perRecipient.Amount)
	assert.EqualValues(t, 3, perRecipient.TrackedMessages)
	assert.Equal(t, externalapi.NewNilFloat64(0), perRecipient.Value)
}
