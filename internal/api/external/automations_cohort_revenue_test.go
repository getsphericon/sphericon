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

// An Automation's periods carry their send cohort's Revenue per recipient on /api (ADR 0191).
// Cartwheel's last-week cart Automation texted its four texters 10 days ago; 2 days ago Bea followed
// her text's link and the shop reported her Order of 20.00: last week's figure counts it over the
// four texts sent then, and this week's revenue, dated by the Order's Movement, counts it.
func TestTheAutomationReportsPeriodsCarryTheirSendCohortsRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.CartwheelID, apitokens.ScopeAutomationsRead))

	report, err := c.AutomationsReport(t.Context(), externalapi.AutomationsReportParams{
		AutomationID: entityIDString(fixtures.AutomationCartwheelCartLastWeekID),
		From:         externalapi.NewOptDate(env.FixturesNow().AddDate(0, 0, -6)),
	})

	require.NoError(t, err)
	previous := report.Results.Previous.RevenuePerRecipient
	assert.Equal(t, externalapi.NewNilCurrencyCode("USD"), previous.ReportingCurrency)
	assert.EqualValues(t, "20.00", previous.Amount)
	assert.EqualValues(t, 4, previous.TrackedMessages)
	assert.Equal(t, externalapi.NewNilFloat64(5), previous.Value)
	assert.False(t, previous.CreditClosesAt.Null)
	assert.EqualValues(t, "0.00", report.Results.Previous.Revenue.Amount)
	current := report.Results.Current.RevenuePerRecipient
	assert.EqualValues(t, "0.00", current.Amount)
	assert.Zero(t, current.TrackedMessages)
	assert.True(t, current.Value.Null)
	assert.EqualValues(t, "20.00", report.Results.Current.Revenue.Amount)
}
