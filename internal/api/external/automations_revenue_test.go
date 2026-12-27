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

// What an Automation earned over its whole history, on /api (ADR 0064, ADR 0191): its report
// carries its Revenue per recipient beside its revenue. The shop reported a cart left by Cartwheel's
// four texters, its cart Automation texted each of them a Short tracked link, Bea followed hers and
// the shop reported her Order of 20.00.
func TestTheAutomationReportCarriesItsRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.CartwheelID, apitokens.ScopeAutomationsRead))

	report, err := c.AutomationsReport(t.Context(), externalapi.AutomationsReportParams{AutomationID: entityIDString(fixtures.AutomationCartwheelCartID)})

	require.NoError(t, err)
	assert.EqualValues(t, "20.00", report.Revenue.Amount)
	perRecipient := report.RevenuePerRecipient
	assert.Equal(t, externalapi.NewNilCurrencyCode("USD"), perRecipient.ReportingCurrency)
	assert.EqualValues(t, "20.00", perRecipient.Amount)
	assert.EqualValues(t, 4, perRecipient.TrackedMessages)
	assert.Equal(t, externalapi.NewNilFloat64(5), perRecipient.Value)
	assert.False(t, perRecipient.CreditClosesAt.Null)
}

// The same on an Automation's whole history: Ada and Dot granted tracking, Bea did not, and Cartwheel's
// default turned to dont_track after the Orders of Ada and Bea withdraws Bea's text (ADR 0120). The
// report's Revenue per recipient counts neither her text nor its credit; its revenue keeps her Order.
func TestADefaultsWithdrawalTakesACreditedTextOutOfTheAutomationReportsRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.CartwheelID, apitokens.ScopeAutomationsRead))
	params := externalapi.AutomationsReportParams{AutomationID: entityIDString(fixtures.AutomationCartwheelCartTwoOrdersID)}
	before, err := c.AutomationsReport(t.Context(), params)
	require.NoError(t, err)
	require.EqualValues(t, 4, before.RevenuePerRecipient.TrackedMessages, "all four texts are tracked before the withdrawal")
	require.EqualValues(t, "50.00", before.RevenuePerRecipient.Amount, "Ada's 30.00 and Bea's 20.00")

	// test writes: the default turned off is the withdrawal under test: the credited text leaves the report's figure
	env.TurnTrackingDefaultOff(t, fixtures.CartwheelOwnerCleoEmail, fixtures.CartwheelID)

	report, err := c.AutomationsReport(t.Context(), params)
	require.NoError(t, err)
	assert.EqualValues(t, "50.00", report.Revenue.Amount, "the revenue keeps Bea's Order")
	perRecipient := report.RevenuePerRecipient
	assert.EqualValues(t, "30.00", perRecipient.Amount, "Ada's Order alone")
	assert.EqualValues(t, 2, perRecipient.TrackedMessages)
	assert.Equal(t, externalapi.NewNilFloat64(15), perRecipient.Value)
}
