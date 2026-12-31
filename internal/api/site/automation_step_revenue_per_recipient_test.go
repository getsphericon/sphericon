package site_test

import (
	"testing"
	"uuid"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Revenue per recipient of each send Step of an Automation (ADR 0191), keyed as Step figures are
// (ADR 0122): the Orders whose credit names the Step's messages over the Step's tracked messages, by
// version and Step id and summed by Step id over the versions. Cartwheel's revised cart Automation
// texted the cart in version 1; its version 2 kept that Step and texts the cart again in a second
// one. Ada and Bea left a cart under version 1, Cleo published version 2, and Cyd and Dot left one
// under it; Ada followed her text, Cyd the first of hers, Dot the second of hers, and each ordered.
// All of it is fixture rows (AutomationCartwheelCartRevised).

var (
	// revisedCartStep is the Step both versions of the revised cart Automation text the cart from.
	revisedCartStep = siteapi.StepID(uuid.MustParse("000f3308-a000-4000-8000-000000000001"))
	// revisedAgainStep is the second text of its version 2.
	revisedAgainStep = siteapi.StepID(uuid.MustParse("000f3308-a000-4000-8000-000000000002"))
)

// stepPerRecipient is a Step figure's Revenue per recipient with the version (0 for the sum by
// Step id) and the Step it is of, without the close of its credit, which follows the send times.
type stepPerRecipient struct {
	Version int32
	StepID  siteapi.StepID
	Amount  siteapi.MoneyAmount
	Tracked int32
	Value   siteapi.NilFloat64
}

func stepFigure(version int32, stepID siteapi.StepID, r siteapi.RevenuePerRecipient) stepPerRecipient {
	return stepPerRecipient{Version: version, StepID: stepID, Amount: r.Amount, Tracked: r.TrackedMessages, Value: r.Value}
}

// stepsPerRecipient is the report's Step figures summed by Step id, as stepPerRecipient.
func stepsPerRecipient(report *siteapi.AutomationReport) []stepPerRecipient {
	return lo.Map(report.Steps, func(f siteapi.AutomationStepFigures, _ int) stepPerRecipient {
		return stepFigure(0, f.StepID, f.RevenuePerRecipient)
	})
}

// versionStepsPerRecipient is the report's Step figures by version and Step id, as stepPerRecipient.
func versionStepsPerRecipient(report *siteapi.AutomationReport) []stepPerRecipient {
	return lo.Map(report.VersionSteps, func(f siteapi.AutomationVersionStepFigures, _ int) stepPerRecipient {
		return stepFigure(f.Version, f.StepID, f.RevenuePerRecipient)
	})
}

// Each version of the cart Step shows its own texts' Order: Ada's 30.00 over version 1's two texts,
// Cyd's 20.00 over version 2's two. The Step by its id sums them, 50.00 over four, and version 2's
// second Step has Dot's 10.00 over its two texts.
func TestEachVersionOfASendStepShowsItsRevenuePerRecipientAndTheStepTheirSum(t *testing.T) {
	env := testhelper.Setup(t)
	cleo := env.SiteActor(t, fixtures.CartwheelOwnerCleoEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.CartwheelID), AutomationID: eid(fixtures.AutomationCartwheelCartRevisedID)}

	report, err := cleo.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []stepPerRecipient{
		{Version: 1, StepID: revisedCartStep, Amount: "30.00", Tracked: 2, Value: siteapi.NewNilFloat64(15)},
		{Version: 2, StepID: revisedCartStep, Amount: "20.00", Tracked: 2, Value: siteapi.NewNilFloat64(10)},
		{Version: 2, StepID: revisedAgainStep, Amount: "10.00", Tracked: 2, Value: siteapi.NewNilFloat64(5)},
	}, versionStepsPerRecipient(report))
	assert.Equal(t, []stepPerRecipient{
		{StepID: revisedCartStep, Amount: "50.00", Tracked: 4, Value: siteapi.NewNilFloat64(12.5)},
		{StepID: revisedAgainStep, Amount: "10.00", Tracked: 2, Value: siteapi.NewNilFloat64(5)},
	}, stepsPerRecipient(report))
	cart := report.Steps[0].RevenuePerRecipient
	assert.Equal(t, siteapi.NewNilCurrencyCode("USD"), cart.ReportingCurrency)
	assert.False(t, cart.CreditClosesAt.Null, "the Step's credit is open for the Attribution window after its last text")
}

// Omar's text of Draftery's first cart Step was withdrawn after his Order and Pat's went out
// untracked: neither they nor Omar's credit count in a Step (ADR 0120), so the Steps, by Step id and
// by version, add up to the whole history's 40.00 over two texts, which leaves them out too, while
// the Automation's revenue keeps Omar's Order.
func TestTheStepsRevenuePerRecipientAddsUpToTheWholeHistorys(t *testing.T) {
	env := testhelper.Setup(t)
	dora := env.SiteActor(t, fixtures.DrafteryOwnerDoraEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.DrafteryID), AutomationID: eid(fixtures.AutomationDrafteryCartID)}
	first := siteapi.StepID(uuid.MustParse("35000050-0000-4000-8000-000000000002"))
	second := siteapi.StepID(uuid.MustParse("35000050-0000-4000-8000-000000000003"))

	report, err := dora.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []stepPerRecipient{
		{StepID: first, Amount: "30.00", Tracked: 1, Value: siteapi.NewNilFloat64(30)},
		{StepID: second, Amount: "10.00", Tracked: 1, Value: siteapi.NewNilFloat64(10)},
	}, stepsPerRecipient(report))
	assert.Equal(t, []stepPerRecipient{
		{Version: 1, StepID: first, Amount: "30.00", Tracked: 1, Value: siteapi.NewNilFloat64(30)},
		{Version: 1, StepID: second, Amount: "10.00", Tracked: 1, Value: siteapi.NewNilFloat64(10)},
	}, versionStepsPerRecipient(report))
	assert.Equal(t, siteapi.MoneyAmount("40.00"), report.RevenuePerRecipient.Amount)
	assert.Equal(t, int32(2), report.RevenuePerRecipient.TrackedMessages)
	assert.Equal(t, siteapi.MoneyAmount("60.00"), report.Revenue.Amount)
}
