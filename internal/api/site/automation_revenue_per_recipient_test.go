package site_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Revenue per recipient of an Automation's whole history (ADR 0191): its attributed revenue over its
// tracked messages. The shop reported a cart left by Cartwheel's texters, Ada, Bea, Cyd and Dot, and
// Cartwheel's cart Automations texted each of them a Short tracked link to it; a texter followed hers
// and the shop reported her Order. The Automation's report reads the figure; no list carries it. The
// texts, clicks and Orders are fixture rows.

// cartTextsWentOut is when the texts of the Cartwheel Automations were sent: the fixtures say 6 hours
// before they load, unless an Automation says otherwise.
func cartTextsWentOut(env *testhelper.TestEnv) time.Time {
	return env.FixturesNow().Add(-6 * time.Hour)
}

// Bea's Order of 20.00 over the four tracked texts of the cart Automation is 5.00 per recipient, and
// the credit closes 5 days after the last text went out.
func TestAnAutomationsRevenuePerRecipientIsItsRevenueOverItsTrackedMessages(t *testing.T) {
	env := testhelper.Setup(t)
	cleo := env.SiteActor(t, fixtures.CartwheelOwnerCleoEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.CartwheelID), AutomationID: eid(fixtures.AutomationCartwheelCartID)}

	report, err := cleo.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	figure := report.RevenuePerRecipient
	// The contract's timestamp is to the second.
	closes := cartTextsWentOut(env).Add(attributionWindow).Truncate(time.Second).UTC()
	assert.Equal(t, siteapi.NewNilCurrencyCode("USD"), figure.ReportingCurrency)
	assert.Equal(t, siteapi.MoneyAmount("20.00"), figure.Amount)
	assert.Equal(t, siteapi.MoneyAmount("20.00"), report.Revenue.Amount)
	assert.Equal(t, int32(4), figure.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(5), figure.Value)
	assert.Equal(t, closes, time.Time(figure.CreditClosesAt.Value).UTC())
}

// Of the four texts of Draftery's cart Automation, Pat's went out untracked and Omar's lost its
// tracking after his Order (ADR 0120): neither counts on either side, so the figure is Nia's 30.00
// and Quinn's 10.00 over their two texts, while the revenue keeps Omar's Order.
func TestAnUntrackedOrWithdrawnAutomationTextCountsOnNeitherSide(t *testing.T) {
	env := testhelper.Setup(t)
	dora := env.SiteActor(t, fixtures.DrafteryOwnerDoraEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.DrafteryID), AutomationID: eid(fixtures.AutomationDrafteryCartID)}

	report, err := dora.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.MoneyAmount("40.00"), report.RevenuePerRecipient.Amount)
	assert.Equal(t, int32(2), report.RevenuePerRecipient.TrackedMessages)
	assert.Equal(t, siteapi.NewNilFloat64(20), report.RevenuePerRecipient.Value)
	assert.Equal(t, int32(3), report.Revenue.Orders)
	assert.Equal(t, siteapi.MoneyAmount("60.00"), report.Revenue.Amount)
}

// The untracked cart Automation's SMS Step sent with link tracking off: its texts went out, but none
// is tracked, so it has no value and no credit to close, though the Workspace has a Reporting
// currency.
func TestAnAutomationsTextsSentWithLinkTrackingOffHaveNoRevenuePerRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	cleo := env.SiteActor(t, fixtures.CartwheelOwnerCleoEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.CartwheelID), AutomationID: eid(fixtures.AutomationCartwheelCartUntrackedID)}

	report, err := cleo.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.RevenuePerRecipient{
		ReportingCurrency: siteapi.NewNilCurrencyCode("USD"), Amount: "0.00",
		Value: siteapi.NilFloat64{Null: true}, CreditClosesAt: siteapi.NilTimestamp{Null: true},
	}, report.RevenuePerRecipient)
}

// CartwheelBare has no Order, so no Reporting currency: no value, however many texts are tracked.
func TestWithoutAReportingCurrencyAnAutomationsRevenuePerRecipientHasNoValue(t *testing.T) {
	env := testhelper.Setup(t)
	cleo := env.SiteActor(t, fixtures.CartwheelOwnerCleoEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.CartwheelBareID), AutomationID: eid(fixtures.AutomationCartwheelBareCartID)}

	report, err := cleo.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	figure := report.RevenuePerRecipient
	assert.True(t, figure.ReportingCurrency.Null)
	assert.Equal(t, siteapi.MoneyAmount("0"), figure.Amount)
	assert.Equal(t, int32(2), figure.TrackedMessages)
	assert.True(t, figure.Value.Null)
}
