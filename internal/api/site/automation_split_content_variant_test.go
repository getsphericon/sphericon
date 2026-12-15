package site_test

import (
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// A content variant Split (ADR 0192) is compared on the click rate and the Revenue per recipient of
// its paths' emails beside the goal rate: Acme's shoppers are enrolled by an Event, a link is
// followed, an Order is reported, the module clock moves on and the report is read on /site.

// Two paths with one email each are compared on the click rate and the Revenue per recipient beside
// the goal rate, three figures over two paths each read at 5% over 3. The control's 110 emails drew 12
// clicks and 10 Orders of 20.00; the variant's 110 drew 60 clicks and 45 Orders, 20 of 30.00, 20 of
// 40.00 and a second Order of 10.00 to five of the first: past the minimums, and far apart. A path's
// credited Orders are Orders, not the emails that earned them.
func TestASplitOfTwoEmailsIsComparedOnClickRateAndRevenuePerRecipientBesideTheGoalRate(t *testing.T) {
	w := newAcmeSplit(t)
	byPath := w.shoppersByPath(t, 300)
	control, variant := byPath[0][:110], byPath[1][:110]
	w.reach(t, slices.Concat(control, variant))
	w.follow(t, slices.Concat(control[:12], variant[:60]))
	w.order(t, "20.00", control[:10])
	w.order(t, "30.00", variant[:20])
	w.order(t, "40.00", variant[20:40])
	w.orderNamed(t, "T", "10.00", variant[:5])
	w.clock.Advance(8 * oneDay)

	got := w.report(t)

	figures := lo.Map(got.Comparisons, func(c siteapi.PathComparison, _ int) siteapi.ComparedFigure { return c.Figure })
	assert.Equal(t, []siteapi.ComparedFigure{siteapi.ComparedFigureGoalRate, siteapi.ComparedFigureClickRate, siteapi.ComparedFigureRevenuePerRecipient}, figures)
	clicks := comparisonOf(siteapi.ComparedFigureClickRate, got)
	assert.Equal(t, siteapi.ComparisonStatusSignificant, clicks.Status)
	assert.Equal(t, siteapi.NewOptComparisonDirection(siteapi.ComparisonDirectionBetter), clicks.Direction)
	assert.EqualValues(t, 110, clicks.Control.Count)
	assert.EqualValues(t, 12, clicks.Control.Successes)
	assert.EqualValues(t, 60, clicks.Path.Successes)
	assert.InDelta(t, 60.0/110, clicks.Path.Value, 1e-9)
	assert.InDelta(t, 0.4364, clicks.Difference, 1e-4)
	assert.InDelta(t, 0.1917, clicks.Lower.Value, 1e-4, "read at 5% over three comparisons")
	assert.InDelta(t, 0.6810, clicks.Upper.Value, 1e-4)
	revenue := comparisonOf(siteapi.ComparedFigureRevenuePerRecipient, got)
	assert.Equal(t, siteapi.ComparisonStatusSignificant, revenue.Status)
	assert.EqualValues(t, 10, revenue.Control.Successes, "credited Orders")
	assert.EqualValues(t, 45, revenue.Path.Successes, "Orders, though 40 emails earned them")
	assert.InDelta(t, 20000.0/110, revenue.Control.Value, 1e-9, "cents per tracked email")
	assert.InDelta(t, 145000.0/110, revenue.Path.Value, 1e-9)
	goal := comparisonOf(siteapi.ComparedFigureGoalRate, got)
	assert.Equal(t, siteapi.ComparisonStatusSignificant, goal.Status)
	assert.Empty(t, got.Absent)
}

// Below 100 tracked emails and 10 clicks (or credited Orders) a side the comparison is collecting,
// with its estimate. Untracked emails count in neither figure: once Acme's default turns to
// dont_track the sent emails lose their tracking (ADR 0120), and no email is left to count.
func TestAContentVariantBelowTheMinimumsIsCollectingAndCountsOnlyTrackedEmails(t *testing.T) {
	w := newAcmeSplit(t)
	byPath := w.shoppersByPath(t, 20)
	control, variant := byPath[0][:3], byPath[1][:3]
	w.reach(t, slices.Concat(control, variant))
	w.follow(t, control[:1])
	w.order(t, "20.00", control[:1])
	w.clock.Advance(8 * oneDay)
	tracked := w.report(t)

	// test writes: the default turned off is the withdrawal under test: the sent emails leave both figures
	w.env.TurnTrackingDefaultOff(t, fixtures.OwnerJohnEmail, fixtures.AcmeID)
	untracked := w.report(t)

	assertTrackedFigure(t, siteapi.ComparedFigureClickRate, tracked, untracked)
	assertTrackedFigure(t, siteapi.ComparedFigureRevenuePerRecipient, tracked, untracked)
}

// assertTrackedFigure asserts that the figure counted the three tracked emails of each path and the
// control's one click or Order while collecting, and nothing once the emails were untracked.
func assertTrackedFigure(t *testing.T, figure siteapi.ComparedFigure, tracked, untracked siteapi.AutomationSplitFigures) {
	t.Helper()
	got, gone := comparisonOf(figure, tracked), comparisonOf(figure, untracked)
	assert.Equal(t, siteapi.ComparisonStatusCollecting, got.Status, figure)
	assert.EqualValues(t, 3, got.Control.Count, figure)
	assert.EqualValues(t, 3, got.Path.Count, figure)
	assert.EqualValues(t, 1, got.Control.Successes, figure)
	assert.EqualValues(t, 0, got.Path.Successes, figure)
	assert.Greater(t, got.Control.Value, got.Path.Value, figure)
	assert.EqualValues(t, 0, gone.Control.Count, "untracked emails count in neither side: "+string(figure))
	assert.EqualValues(t, 0, gone.Path.Count, "untracked emails count in neither side: "+string(figure))
	assert.EqualValues(t, 0, gone.Control.Successes, "nor do their clicks and Orders: "+string(figure))
	assert.EqualValues(t, 0, gone.Path.Successes, "nor do their clicks and Orders: "+string(figure))
}

// A Split whose paths differ in their send Steps (a holdout beside an email) lists both message
// figures absent with the reason `paths_unlike`, and compares the goal rate alone.
func TestASplitWhosePathsDifferInTheirSendStepsHasNoMessageFigures(t *testing.T) {
	w := newAcmeSplitOf(t, splitSpec{
		paths: []pathSpec{{controlPath, 50, ""}, {variantPath, 50, variantMail}},
		goal:  "Order Completed",
	})
	w.reach(t, w.shoppersByPath(t, 30)[1][:3])
	w.clock.Advance(8 * oneDay)

	got := w.report(t)

	assert.Equal(t, []siteapi.AbsentFigure{
		{Figure: siteapi.ComparedFigureClickRate, Reason: siteapi.AbsentFigureReasonPathsUnlike},
		{Figure: siteapi.ComparedFigureRevenuePerRecipient, Reason: siteapi.AbsentFigureReasonPathsUnlike},
	}, got.Absent)
	figures := lo.Map(got.Comparisons, func(c siteapi.PathComparison, _ int) siteapi.ComparedFigure { return c.Figure })
	assert.Equal(t, []siteapi.ComparedFigure{siteapi.ComparedFigureGoalRate}, figures)
}
