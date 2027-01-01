package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// A content variant Split (ADR 0192) is compared on the click rate and the Revenue per recipient of
// its paths' emails beside the goal rate.

// Two paths with one email each are compared on the click rate and the Revenue per recipient beside
// the goal rate, three figures over two paths each read at 5% over 3. The control's 110 emails drew 12
// clicks and 10 Orders of 20.00; the variant's 110 drew 60 clicks and 45 Orders, 20 of 30.00, 20 of
// 40.00 and a second Order of 10.00 to five of the first: past the minimums, and far apart. A path's
// credited Orders are Orders, not the emails that earned them.
func TestASplitOfTwoEmailsIsComparedOnClickRateAndRevenuePerRecipientBesideTheGoalRate(t *testing.T) {
	env := forkEnv(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.ForktonID), AutomationID: eid(fixtures.AutomationForktonEmailsID)}

	report, err := fern.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	split := forkSplit(t, report)
	figures := forkFigures(split)
	require.Equal(t, []siteapi.ComparedFigure{siteapi.ComparedFigureGoalRate, siteapi.ComparedFigureClickRate, siteapi.ComparedFigureRevenuePerRecipient}, figures)
	assert.Empty(t, split.Absent)
	goal, clicks, revenue := split.Comparisons[0], split.Comparisons[1], split.Comparisons[2]
	assert.Equal(t, siteapi.ComparisonStatusSignificant, goal.Status)
	assert.Equal(t, int32(10), goal.Control.Successes)
	assert.Equal(t, int32(40), goal.Path.Successes)
	assert.Equal(t, siteapi.ComparisonStatusSignificant, clicks.Status)
	assert.Equal(t, siteapi.NewOptComparisonDirection(siteapi.ComparisonDirectionBetter), clicks.Direction)
	assert.Equal(t, int32(110), clicks.Control.Count)
	assert.Equal(t, int32(12), clicks.Control.Successes)
	assert.Equal(t, int32(60), clicks.Path.Successes)
	assert.InDelta(t, 60.0/110, clicks.Path.Value, 1e-9)
	assert.InDelta(t, 0.4364, clicks.Difference, 1e-4)
	assert.InDelta(t, 0.1917, clicks.Lower.Value, 1e-4, "read at 5% over three comparisons")
	assert.InDelta(t, 0.6810, clicks.Upper.Value, 1e-4)
	assert.Equal(t, siteapi.ComparisonStatusSignificant, revenue.Status)
	assert.Equal(t, int32(10), revenue.Control.Successes, "credited Orders")
	assert.Equal(t, int32(45), revenue.Path.Successes, "Orders, though 40 emails earned them")
	assert.InDelta(t, 200.0/110, revenue.Control.Value, 1e-9, "dollars per tracked email")
	assert.InDelta(t, 1450.0/110, revenue.Path.Value, 1e-9)
}

// Below 100 tracked emails and 10 clicks (or credited Orders) a side the comparison is collecting,
// with its estimate. Of the control's three emails one was followed and earned an Order.
func TestAContentVariantBelowTheMinimumsIsCollecting(t *testing.T) {
	env := forkEnv(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.ForktonID), AutomationID: eid(fixtures.AutomationForktonFewID)}

	report, err := fern.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	split := forkSplit(t, report)
	figures := forkFigures(split)
	require.Equal(t, []siteapi.ComparedFigure{siteapi.ComparedFigureGoalRate, siteapi.ComparedFigureClickRate, siteapi.ComparedFigureRevenuePerRecipient}, figures)
	clicks, revenue := split.Comparisons[1], split.Comparisons[2]
	assert.Equal(t, siteapi.ComparisonStatusCollecting, clicks.Status)
	assert.Equal(t, siteapi.ComparedPath{PathID: forkControl, Count: 3, Successes: 1, Value: 1.0 / 3}, clicks.Control)
	assert.Equal(t, siteapi.ComparedPath{PathID: forkVariant, Count: 3}, clicks.Path)
	assert.Equal(t, siteapi.ComparisonStatusCollecting, revenue.Status)
	assert.Equal(t, siteapi.ComparedPath{PathID: forkControl, Count: 3, Successes: 1, Value: 20.0 / 3}, revenue.Control)
	assert.Equal(t, siteapi.ComparedPath{PathID: forkVariant, Count: 3}, revenue.Path)
}

// Untracked emails count in neither figure, nor do their clicks and Orders: once a Workspace's default
// turns to dont_track its sent emails lose their tracking and their credits are marked (ADR 0120). Of
// each path three emails were withdrawn since, one of the control's with a click and an Order of 20.00;
// the control holds one email still tracked, which earned nothing, and the variant none.
func TestAContentVariantCountsNoUntrackedEmail(t *testing.T) {
	env := forkEnv(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.ForktonID), AutomationID: eid(fixtures.AutomationForktonUntrackedID)}

	report, err := fern.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	split := forkSplit(t, report)
	figures := forkFigures(split)
	require.Equal(t, []siteapi.ComparedFigure{siteapi.ComparedFigureGoalRate, siteapi.ComparedFigureClickRate, siteapi.ComparedFigureRevenuePerRecipient}, figures)
	clicks, revenue := split.Comparisons[1], split.Comparisons[2]
	assert.Equal(t, siteapi.ComparedPath{PathID: forkControl, Count: 1}, clicks.Control)
	assert.Equal(t, siteapi.ComparedPath{PathID: forkVariant}, clicks.Path)
	assert.Equal(t, siteapi.ComparedPath{PathID: forkControl, Count: 1}, revenue.Control)
	assert.Equal(t, siteapi.ComparedPath{PathID: forkVariant}, revenue.Path)
}

// A Split whose paths differ in their send Steps (a holdout beside an email) lists both message
// figures absent with the reason `paths_unlike`, and compares the goal rate alone.
func TestASplitWhosePathsDifferInTheirSendStepsHasNoMessageFigures(t *testing.T) {
	env := forkEnv(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.ForktonID), AutomationID: eid(fixtures.AutomationForktonUnlikeID)}

	report, err := fern.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	split := forkSplit(t, report)
	assert.Equal(t, []siteapi.AbsentFigure{
		{Figure: siteapi.ComparedFigureClickRate, Reason: siteapi.AbsentFigureReasonPathsUnlike},
		{Figure: siteapi.ComparedFigureRevenuePerRecipient, Reason: siteapi.AbsentFigureReasonPathsUnlike},
	}, split.Absent)
	figures := forkFigures(split)
	assert.Equal(t, []siteapi.ComparedFigure{siteapi.ComparedFigureGoalRate}, figures)
}
