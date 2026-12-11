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
// carries its Revenue per recipient beside its revenue. The shop reports a cart left by Bea and by
// Dot, Lacuna's cart Automation texts each of them a Short tracked link, Bea follows hers and the
// shop reports her Order of 20.00.
func TestTheAutomationReportCarriesItsRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	env.ShopEvent(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "cart_abandoned")
	env.ShopEvent(t, fixtures.LacunaID, fixtures.ContactLacunaDotPhone, "cart_abandoned")
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed",
		map[string]string{"order_id": `"B-1"`, "total": "20.00", "currency": `"USD"`})
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeAutomationsRead))

	report, err := c.AutomationsReport(t.Context(), externalapi.AutomationsReportParams{ID: testhelper.EID[externalapi.EntityId](fixtures.AutomationLacunaSmsCartID)})

	require.NoError(t, err)
	assert.EqualValues(t, 2000, report.Response.Revenue.Amount)
	perRecipient := report.Response.RevenuePerRecipient
	assert.Equal(t, externalapi.NewNilCurrencyCode("USD"), perRecipient.ReportingCurrency)
	assert.EqualValues(t, 2000, perRecipient.Amount)
	assert.EqualValues(t, 2, perRecipient.TrackedMessages)
	assert.Equal(t, externalapi.NewNilFloat64(1000), perRecipient.Value)
	assert.False(t, perRecipient.CreditClosesAt.Null)
}

// The same on an Automation's whole history: Dot granted tracking, Bea did not, and Lacuna's default
// turned to dont_track after Bea's Order withdraws her text. The report's Revenue per recipient
// counts neither her text nor its credit; its revenue keeps her Order.
func TestADefaultsWithdrawalTakesACreditedTextOutOfTheAutomationReportsRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	env.GrantTextTracking(t, fixtures.LacunaID, fixtures.ContactLacunaDotPhone)
	env.ShopEvent(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "cart_abandoned")
	env.ShopEvent(t, fixtures.LacunaID, fixtures.ContactLacunaDotPhone, "cart_abandoned")
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed",
		map[string]string{"order_id": `"B-1"`, "total": "20.00", "currency": `"USD"`})
	env.TurnTrackingDefaultOff(t, fixtures.LacunaOwnerLenaEmail, fixtures.LacunaID)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeAutomationsRead))

	report, err := c.AutomationsReport(t.Context(), externalapi.AutomationsReportParams{ID: testhelper.EID[externalapi.EntityId](fixtures.AutomationLacunaSmsCartID)})

	require.NoError(t, err)
	assert.EqualValues(t, 2000, report.Response.Revenue.Amount, "the revenue keeps Bea's Order")
	perRecipient := report.Response.RevenuePerRecipient
	assert.Zero(t, perRecipient.Amount)
	assert.EqualValues(t, 1, perRecipient.TrackedMessages)
	assert.Equal(t, externalapi.NewNilFloat64(0), perRecipient.Value)
}
