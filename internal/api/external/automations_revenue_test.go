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

// The shop reported two Orders of Cartwheel's texters for this Automation, Ada's 30.00 and Bea's
// 20.00: with every text tracked its report counts both.
func TestTheAutomationReportCreditsBothOrdersWhileTheTextsAreTracked(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.CartwheelID, apitokens.ScopeAutomationsRead))
	params := externalapi.AutomationsReportParams{AutomationID: entityIDString(fixtures.AutomationCartwheelCartTwoOrdersID)}

	report, err := c.AutomationsReport(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, int32(4), report.RevenuePerRecipient.TrackedMessages)
	assert.EqualValues(t, "50.00", report.RevenuePerRecipient.Amount)
}

// The same on an Automation's whole history (ADR 0120). Fixtures: Draftery's cart Automation, where
// Pat's text went out untracked and Omar's lost its tracking after his Order. The Revenue per recipient
// counts neither them nor Omar's credit; the revenue keeps his Order.
func TestAWithdrawnCreditedTextIsOutOfTheAutomationReportsRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.DrafteryID, apitokens.ScopeAutomationsRead))
	params := externalapi.AutomationsReportParams{AutomationID: entityIDString(fixtures.AutomationDrafteryCartID)}

	report, err := c.AutomationsReport(t.Context(), params)

	require.NoError(t, err)
	assert.EqualValues(t, "60.00", report.Revenue.Amount, "the revenue keeps Omar's Order")
	perRecipient := report.RevenuePerRecipient
	assert.EqualValues(t, "40.00", perRecipient.Amount)
	assert.Equal(t, int32(2), perRecipient.TrackedMessages)
	assert.Equal(t, externalapi.NewNilFloat64(20), perRecipient.Value)
}
