package external_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// What a Broadcast earned, on /api (ADR 0064, ADR 0191): its report carries the Orders credited to
// it, their revenue and its Revenue per recipient. Pennant's SMS offer went to its four texters, Bea
// followed her Short tracked link and the shop reported her Order of 20.00.
func TestTheBroadcastReportCarriesItsOrdersRevenueAndRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.PennantID, apitokens.ScopeBroadcastsRead))

	report, err := c.SMSBroadcastsReport(t.Context(), externalapi.SMSBroadcastsReportParams{BroadcastID: entityIDString(fixtures.BroadcastPennantOfferID)})

	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilCurrencyCode("USD"), report.Revenue.ReportingCurrency)
	assert.EqualValues(t, 1, report.Revenue.Orders)
	assert.EqualValues(t, "20.00", report.Revenue.Amount)
	perRecipient := report.RevenuePerRecipient
	assert.EqualValues(t, "20.00", perRecipient.Amount)
	assert.EqualValues(t, 4, perRecipient.TrackedMessages)
	assert.Equal(t, externalapi.NewNilFloat64(5), perRecipient.Value)
	assert.False(t, perRecipient.CreditClosesAt.Null)
}

// Pennant's default turned to dont_track after Bea's Order withdraws her text (ADR 0120): on /api the
// report's Revenue per recipient counts neither her text nor its credit, while its revenue keeps her
// Order. Ada and Dot granted tracking, so their texts stay tracked.
func TestADefaultsWithdrawalTakesACreditedTextOutOfTheReportsRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.PennantID, apitokens.ScopeBroadcastsRead))
	params := externalapi.SMSBroadcastsReportParams{BroadcastID: entityIDString(fixtures.BroadcastPennantTwoOrdersID)}
	before, err := c.SMSBroadcastsReport(t.Context(), params)
	require.NoError(t, err)
	require.EqualValues(t, 4, before.RevenuePerRecipient.TrackedMessages, "all four texts are tracked before the withdrawal")
	require.EqualValues(t, "50.00", before.RevenuePerRecipient.Amount, "Ada's 30.00 and Bea's 20.00")

	// test writes: the default turned off is the withdrawal under test: the credited text leaves the report's figure
	env.TurnTrackingDefaultOff(t, fixtures.PennantOwnerPiaEmail, fixtures.PennantID)

	report, err := c.SMSBroadcastsReport(t.Context(), params)
	require.NoError(t, err)
	assert.EqualValues(t, "50.00", report.Revenue.Amount, "the revenue keeps Bea's Order")
	perRecipient := report.RevenuePerRecipient
	assert.EqualValues(t, "30.00", perRecipient.Amount, "Ada's Order alone")
	assert.EqualValues(t, 2, perRecipient.TrackedMessages)
	assert.Equal(t, externalapi.NewNilFloat64(15), perRecipient.Value)
}
