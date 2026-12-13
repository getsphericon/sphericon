package external_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An Automation's periods carry their send cohort's Revenue per recipient on /api (ADR 0191). Lacuna's
// cart Automation texts Bea and Dot; a week later Bea follows her text's link and the shop reports her
// Order of 20.00: last week's figure counts it over the two texts sent then, and this week's revenue,
// dated by the Order's Movement, counts it.
func TestTheAutomationReportsPeriodsCarryTheirSendCohortsRevenuePerRecipient(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	env.LacunaTwilio(t)
	// test writes: the shop's cart event is the first step of the revenue scenario, which the report is checked after
	env.ShopEvent(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "cart_abandoned")
	// test writes: the shop's cart event is the first step of the revenue scenario, which the report is checked after
	env.ShopEvent(t, fixtures.LacunaID, fixtures.ContactLacunaDotPhone, "cart_abandoned")
	clock.Advance(8 * 24 * time.Hour)
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	clock.Advance(time.Minute)
	// test writes: the shop's Order is the step that earns the revenue the report is checked for
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed",
		map[string]string{"order_id": `"B-1"`, "total": "20.00", "currency": `"USD"`})
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeAutomationsRead))

	report, err := c.AutomationsReport(t.Context(), externalapi.AutomationsReportParams{
		ID:     entityIDString(fixtures.AutomationLacunaSmsCartID),
		Period: externalapi.NewOptAutomationReportPeriod(externalapi.AutomationReportPeriod7d),
	})

	require.NoError(t, err)
	previous := report.Results.Previous.RevenuePerRecipient
	assert.Equal(t, externalapi.NewNilCurrencyCode("USD"), previous.ReportingCurrency)
	assert.EqualValues(t, 2000, previous.Amount)
	assert.EqualValues(t, 2, previous.TrackedMessages)
	assert.Equal(t, externalapi.NewNilFloat64(1000), previous.Value)
	assert.False(t, previous.CreditClosesAt.Null)
	assert.Zero(t, report.Results.Previous.Revenue.Amount)
	current := report.Results.Current.RevenuePerRecipient
	assert.Zero(t, current.Amount)
	assert.Zero(t, current.TrackedMessages)
	assert.True(t, current.Value.Null)
	assert.EqualValues(t, 2000, report.Results.Current.Revenue.Amount)
}
