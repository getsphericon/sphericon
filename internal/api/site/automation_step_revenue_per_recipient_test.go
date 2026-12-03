package site_test

import (
	"testing"
	"time"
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
// version and Step id and summed by Step id over the versions. Lacuna's revised cart Automation texts
// the cart in version 1; its draft, version 2, keeps that Step and texts the cart again in a second
// one. Ada and Bea leave a cart under version 1, Lena publishes version 2, and Cyd and Dot leave one
// under it; Ada follows her text, Cyd the first of hers, Dot the second of hers, and each orders.

var (
	// revisedCartStep is the Step both versions of the revised cart Automation text the cart from.
	revisedCartStep = siteapi.StepId(uuid.MustParse("7744a000-0000-4000-8000-000000000001"))
	// revisedAgainStep is the second text of its version 2.
	revisedAgainStep = siteapi.StepId(uuid.MustParse("7744a000-0000-4000-8000-000000000002"))
)

// stepPerRecipient is a Step figure's Revenue per recipient with the version (0 for the sum by
// Step id) and the Step it is of, without the close of its credit, which follows the send times.
type stepPerRecipient struct {
	Version int32
	StepID  siteapi.StepId
	Amount  int64
	Tracked int32
	Value   siteapi.NilFloat64
}

func stepFigure(version int32, stepID siteapi.StepId, r siteapi.RevenuePerRecipient) stepPerRecipient {
	return stepPerRecipient{Version: version, StepID: stepID, Amount: r.Amount, Tracked: r.TrackedMessages, Value: r.Value}
}

// stepsPerRecipient is the report's Step figures summed by Step id, as stepPerRecipient.
func stepsPerRecipient(report *siteapi.AutomationReport) []stepPerRecipient {
	return lo.Map(report.Steps, func(f siteapi.AutomationStepFigures, _ int) stepPerRecipient {
		return stepFigure(0, f.StepId, f.RevenuePerRecipient)
	})
}

// versionStepsPerRecipient is the report's Step figures by version and Step id, as stepPerRecipient.
func versionStepsPerRecipient(report *siteapi.AutomationReport) []stepPerRecipient {
	return lo.Map(report.VersionSteps, func(f siteapi.AutomationVersionStepFigures, _ int) stepPerRecipient {
		return stepFigure(f.Version, f.StepId, f.RevenuePerRecipient)
	})
}

// lacunaReport reads a Lacuna Automation's report as Lena.
func lacunaReport(t *testing.T, env *testhelper.TestEnv, id int64) *siteapi.AutomationReport {
	t.Helper()
	lena := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	report, err := lena.SiteAutomationReportsGet(t.Context(), siteapi.SiteAutomationReportsGetParams{WorkspaceId: fixtures.LacunaID, AutomationId: idStr(id)})
	require.NoError(t, err)
	return report
}

// publishRevisedCart has Lena publish the revised cart Automation's draft, its version 2.
func publishRevisedCart(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	lena := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	revision := siteapi.Revision(env.AutomationRevision(t.Context(), t, fixtures.AutomationLacunaSmsCartRevisedID))
	_, err := lena.SiteAutomationsPublish(t.Context(), &siteapi.RevisionInput{Revision: revision},
		siteapi.SiteAutomationsPublishParams{WorkspaceId: fixtures.LacunaID, ID: idStr(fixtures.AutomationLacunaSmsCartRevisedID)})
	require.NoError(t, err)
}

// revisedCartOrders runs the story above: Ada's Order of 30.00 on version 1's text, Cyd's of 20.00
// on version 2's first, Dot's of 10.00 on version 2's second. It returns the moment between the two
// rounds of carts.
func revisedCartOrders(t *testing.T, env *testhelper.TestEnv) time.Time {
	t.Helper()
	textCarts(t, env, "cart_abandoned_revised", fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaBeaPhone)
	between := time.Now()
	publishRevisedCart(t, env)
	textCarts(t, env, "cart_abandoned_revised", fixtures.ContactLacunaCydPhone, fixtures.ContactLacunaDotPhone)
	env.FollowTextLink(t, fixtures.ContactLacunaAdaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaAdaPhone, "Order Completed", shopOrder("A-1", "30.00", "USD"))
	env.FollowTextLink(t, fixtures.ContactLacunaCydPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaCydPhone, "Order Completed", shopOrder("C-1", "20.00", "USD"))
	env.FollowLatestTextLink(t, fixtures.ContactLacunaDotPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaDotPhone, "Order Completed", shopOrder("D-1", "10.00", "USD"))
	return between
}

// Each version of the cart Step shows its own texts' Order: Ada's 30.00 over version 1's two texts,
// Cyd's 20.00 over version 2's two. The Step by its id sums them, 50.00 over four, and version 2's
// second Step has Dot's 10.00 over its two texts.
func TestEachVersionOfASendStepShowsItsRevenuePerRecipientAndTheStepTheirSum(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	revisedCartOrders(t, env)

	report := lacunaReport(t, env, fixtures.AutomationLacunaSmsCartRevisedID)

	assert.Equal(t, []stepPerRecipient{
		{Version: 1, StepID: revisedCartStep, Amount: 3000, Tracked: 2, Value: siteapi.NewNilFloat64(1500)},
		{Version: 2, StepID: revisedCartStep, Amount: 2000, Tracked: 2, Value: siteapi.NewNilFloat64(1000)},
		{Version: 2, StepID: revisedAgainStep, Amount: 1000, Tracked: 2, Value: siteapi.NewNilFloat64(500)},
	}, versionStepsPerRecipient(report))
	assert.Equal(t, []stepPerRecipient{
		{StepID: revisedCartStep, Amount: 5000, Tracked: 4, Value: siteapi.NewNilFloat64(1250)},
		{StepID: revisedAgainStep, Amount: 1000, Tracked: 2, Value: siteapi.NewNilFloat64(500)},
	}, stepsPerRecipient(report))
	cart := report.Steps[0].RevenuePerRecipient
	assert.Equal(t, siteapi.NewNilCurrencyCode("USD"), cart.ReportingCurrency)
	assert.False(t, cart.CreditClosesAt.Null, "the Step's credit is open for the Attribution window after its last text")
}

// Ada and Dot granted the tracking of Lacuna's texts, and Lacuna turns its default to dont_track
// after the Orders: Bea's and Cyd's texts are withdrawn, and Cyd's credit with them, which the
// Automation's revenue keeps (ADR 0120). Every Automation credit names its Step, so the Steps'
// amounts and tracked texts add up to the whole history's figure, which leaves Cyd's out as they do.
func TestTheStepsRevenuePerRecipientAddsUpToTheWholeHistorys(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	env.GrantTextTracking(t, fixtures.LacunaID, fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaDotPhone)
	revisedCartOrders(t, env)
	env.TurnTrackingDefaultOff(t, fixtures.LacunaOwnerLenaEmail, fixtures.LacunaID)

	report := lacunaReport(t, env, fixtures.AutomationLacunaSmsCartRevisedID)

	steps := stepsPerRecipient(report)
	versionSteps := versionStepsPerRecipient(report)
	stepAmounts := lo.SumBy(steps, func(f stepPerRecipient) int64 { return f.Amount })
	versionStepAmounts := lo.SumBy(versionSteps, func(f stepPerRecipient) int64 { return f.Amount })
	stepTracked := lo.SumBy(steps, func(f stepPerRecipient) int32 { return f.Tracked })
	versionStepTracked := lo.SumBy(versionSteps, func(f stepPerRecipient) int32 { return f.Tracked })
	assert.Equal(t, []stepPerRecipient{
		{StepID: revisedCartStep, Amount: 3000, Tracked: 2, Value: siteapi.NewNilFloat64(1500)},
		{StepID: revisedAgainStep, Amount: 1000, Tracked: 1, Value: siteapi.NewNilFloat64(1000)},
	}, steps, "Bea's and Cyd's texts and Cyd's credit count in no Step")
	assert.EqualValues(t, 6000, report.Revenue.Amount, "the revenue keeps Cyd's Order")
	assert.EqualValues(t, 4000, report.RevenuePerRecipient.Amount)
	assert.EqualValues(t, 3, report.RevenuePerRecipient.TrackedMessages)
	assert.Equal(t, report.RevenuePerRecipient.Amount, stepAmounts, "the Steps' amounts add up to the whole history's")
	assert.Equal(t, report.RevenuePerRecipient.Amount, versionStepAmounts, "so do the versions' Steps'")
	assert.Equal(t, report.RevenuePerRecipient.TrackedMessages, stepTracked, "and their tracked texts")
	assert.Equal(t, report.RevenuePerRecipient.TrackedMessages, versionStepTracked)
}

// Message retention folds the Automation's texts into its figures as it deletes them (ADR 0143):
// first version 1's, while version 2's stay, then the rest. The Step figures read the same after
// each prune, their tracked texts and the close of their credit kept.
func TestAStepsRevenuePerRecipientReadsTheSameAfterRetentionPrunesItsTexts(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	between := revisedCartOrders(t, env)
	fresh := lacunaReport(t, env, fixtures.AutomationLacunaSmsCartRevisedID)
	later := time.Now().Add(500 * 24 * time.Hour)

	first := pruneLacuna(t, env, later, later.Sub(between))
	partly := lacunaReport(t, env, fixtures.AutomationLacunaSmsCartRevisedID)
	rest := pruneLacuna(t, env, later, 400*24*time.Hour)
	wholly := lacunaReport(t, env, fixtures.AutomationLacunaSmsCartRevisedID)

	assert.Equal(t, 2, first, "version 1's texts went first")
	assert.Equal(t, fresh.Steps, partly.Steps)
	assert.Equal(t, fresh.VersionSteps, partly.VersionSteps)
	assert.Equal(t, 4, rest, "then version 2's")
	assert.Equal(t, fresh.Steps, wholly.Steps)
	assert.Equal(t, fresh.VersionSteps, wholly.VersionSteps)
}
