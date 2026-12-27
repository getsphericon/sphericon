package site_test

import (
	"testing"
	"uuid"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/shopspring/decimal"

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

// amountsTogether is the sum of the figures' amounts, written as the contract writes one.
func amountsTogether(figures []stepPerRecipient) siteapi.MoneyAmount {
	sum := lo.Reduce(figures, func(sum decimal.Decimal, f stepPerRecipient, _ int) decimal.Decimal {
		return sum.Add(decimal.RequireFromString(string(f.Amount)))
	}, decimal.Zero)
	return siteapi.MoneyAmount(sum.StringFixed(2))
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

// cartwheelReport reads a Cartwheel Automation's report as Cleo.
func cartwheelReport(t *testing.T, env *testhelper.TestEnv, id int64) *siteapi.AutomationReport {
	t.Helper()
	cleo := env.SiteActor(t, fixtures.CartwheelOwnerCleoEmail)
	report, err := cleo.SiteAutomationReportsGet(t.Context(), siteapi.SiteAutomationReportsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.CartwheelID), AutomationID: idStr(id)})
	require.NoError(t, err)
	return report
}

// Each version of the cart Step shows its own texts' Order: Ada's 30.00 over version 1's two texts,
// Cyd's 20.00 over version 2's two. The Step by its id sums them, 50.00 over four, and version 2's
// second Step has Dot's 10.00 over its two texts.
func TestEachVersionOfASendStepShowsItsRevenuePerRecipientAndTheStepTheirSum(t *testing.T) {
	env := testhelper.Setup(t)

	report := cartwheelReport(t, env, fixtures.AutomationCartwheelCartRevisedID)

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

// Ada and Dot granted the tracking of Cartwheel's texts, and Cartwheel turns its default to dont_track
// after the Orders: Bea's and Cyd's texts are withdrawn, and Cyd's credit with them, which the
// Automation's revenue keeps (ADR 0120). Every Automation credit names its Step, so the Steps'
// amounts and tracked texts add up to the whole history's figure, which leaves Cyd's out as they do.
func TestTheStepsRevenuePerRecipientAddsUpToTheWholeHistorys(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the default turned off is the withdrawal under test: the Steps' figures must add up to the whole history's after it
	env.TurnTrackingDefaultOff(t, fixtures.CartwheelOwnerCleoEmail, fixtures.CartwheelID)

	report := cartwheelReport(t, env, fixtures.AutomationCartwheelCartRevisedID)

	steps := stepsPerRecipient(report)
	versionSteps := versionStepsPerRecipient(report)
	stepAmounts := amountsTogether(steps)
	versionStepAmounts := amountsTogether(versionSteps)
	stepTracked := lo.SumBy(steps, func(f stepPerRecipient) int32 { return f.Tracked })
	versionStepTracked := lo.SumBy(versionSteps, func(f stepPerRecipient) int32 { return f.Tracked })
	assert.Equal(t, []stepPerRecipient{
		{StepID: revisedCartStep, Amount: "30.00", Tracked: 2, Value: siteapi.NewNilFloat64(15)},
		{StepID: revisedAgainStep, Amount: "10.00", Tracked: 1, Value: siteapi.NewNilFloat64(10)},
	}, steps, "Bea's and Cyd's texts and Cyd's credit count in no Step")
	assert.EqualValues(t, "60.00", report.Revenue.Amount, "the revenue keeps Cyd's Order")
	assert.EqualValues(t, "40.00", report.RevenuePerRecipient.Amount)
	assert.EqualValues(t, 3, report.RevenuePerRecipient.TrackedMessages)
	assert.Equal(t, report.RevenuePerRecipient.Amount, stepAmounts, "the Steps' amounts add up to the whole history's")
	assert.Equal(t, report.RevenuePerRecipient.Amount, versionStepAmounts, "so do the versions' Steps'")
	assert.Equal(t, report.RevenuePerRecipient.TrackedMessages, stepTracked, "and their tracked texts")
	assert.Equal(t, report.RevenuePerRecipient.TrackedMessages, versionStepTracked)
}
