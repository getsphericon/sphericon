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
	assert.Equal(t, int32(1), report.Revenue.Orders)
	assert.Equal(t, externalapi.MoneyAmount("20.00"), report.Revenue.Amount)
	perRecipient := report.RevenuePerRecipient
	assert.Equal(t, externalapi.MoneyAmount("20.00"), perRecipient.Amount)
	assert.Equal(t, int32(4), perRecipient.TrackedMessages)
	assert.Equal(t, externalapi.NewNilFloat64(5), perRecipient.Value)
	assert.False(t, perRecipient.CreditClosesAt.Null)
}

// Bea's and Ada's credited texts are tracked while Pennant's default tracks.
func TestTheBroadcastReportCountsEveryTrackedTextInRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.PennantID, apitokens.ScopeBroadcastsRead))
	params := externalapi.SMSBroadcastsReportParams{BroadcastID: entityIDString(fixtures.BroadcastPennantTwoOrdersID)}

	report, err := c.SMSBroadcastsReport(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, int32(4), report.RevenuePerRecipient.TrackedMessages)
	assert.Equal(t, externalapi.MoneyAmount("50.00"), report.RevenuePerRecipient.Amount, "Ada's 30.00 and Bea's 20.00")
}
