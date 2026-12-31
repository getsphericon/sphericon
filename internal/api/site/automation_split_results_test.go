package site_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// A Split compares its paths on every Result of the list (ADR 0404): the Events of the Result,
// counted per path as the goal's are, with a difference and its interval and no verdict.

// twoHoldouts and threeHoldouts are Splits whose paths send nothing.
func twoHoldouts() splitSpec {
	return holdouts(pathSpec{controlPath, 50, ""}, pathSpec{variantPath, 50, ""})
}

func threeHoldouts() splitSpec {
	return holdouts(pathSpec{controlPath, 34, ""}, pathSpec{variantPath, 33, ""}, pathSpec{thirdPath, 33, ""})
}

// result adds a Result of Acme's that counts the customer action.
func (w *acmeSplit) result(t *testing.T, name, action string) siteapi.EntityID {
	t.Helper()
	id, err := addResult(t, w.owner, fixtures.AcmeID, resultEvent(name, action))
	require.NoError(t, err)
	return id
}

// removeResult removes a Result from Acme's list.
func (w *acmeSplit) removeResult(t *testing.T, id siteapi.EntityID) {
	t.Helper()
	// test writes: the callers read the report of the list without the Result
	require.NoError(t, w.owner.SiteWorkspaceResultsDelete(t.Context(), siteapi.SiteWorkspaceResultsDeleteParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ResultID: id,
	}))
}

func splitResult(id siteapi.EntityID, split siteapi.AutomationSplitFigures) siteapi.AutomationSplitWorkspaceResult {
	return lo.FindOrElse(split.WorkspaceResults, siteapi.AutomationSplitWorkspaceResult{}, func(r siteapi.AutomationSplitWorkspaceResult) bool {
		return r.ResultID == id
	})
}

func splitResultNames(split siteapi.AutomationSplitFigures) []string {
	return lo.Map(split.WorkspaceResults, func(r siteapi.AutomationSplitWorkspaceResult, _ int) string { return string(r.Name) })
}

func resultPath(id string, conversions int32) siteapi.AutomationSplitResultPath {
	return siteapi.AutomationSplitResultPath{PathID: siteapi.StepID(automationstep.MustParseID(id)), Conversions: conversions}
}

// The counted Enrollments are those that left the Split a window ago. A Result counts for a path
// when the Contact had it within the window after leaving, once however often; not after the
// window, not from history, and not for an Enrollment still inside its window. While nobody is
// counted the interval has no width, so the bounds are absent.
func TestASplitCountsAResultsEventsAsItsGoalRateDoes(t *testing.T) {
	w := newAcmeSplitOf(t, twoHoldouts())
	trial := testhelper.EID[siteapi.EntityID](fixtures.WorkspaceResultAcmeID)
	byPath := w.shoppersByPath(t, 40)
	control, variant := byPath[0], byPath[1]
	start := w.clock.Now()
	w.reach(t, append(control[:4:4], variant[:3]...))

	fresh := splitResult(trial, w.report(t))
	w.clock.Advance(oneDay)
	w.record(t, "Demo Booked", append(control[:1:1], variant[:2]...))
	w.record(t, "Demo Booked", control[:1])
	w.record(t, "Demo Booked", control[:1])
	w.clock.Advance(7 * oneDay)
	w.record(t, "Demo Booked", control[1:2])
	w.recordFromHistory(t, "Demo Booked", control[3:4], start.Add(oneDay))
	w.reach(t, control[4:5])
	w.record(t, "Demo Booked", control[4:5])

	split := w.report(t)

	require.NotEmpty(t, fresh.Comparisons)
	freshLower, freshUpper := fresh.Comparisons[0].Lower, fresh.Comparisons[0].Upper
	assert.False(t, freshLower.Set)
	assert.False(t, freshUpper.Set)
	controlFigures, variantFigures := pathOf(controlPath, split), pathOf(variantPath, split)
	assert.EqualValues(t, 5, controlFigures.Enrollments)
	assert.EqualValues(t, 4, controlFigures.Counted)
	assert.EqualValues(t, 3, variantFigures.Counted)
	got := splitResult(trial, split)
	assert.Equal(t, []siteapi.AutomationSplitResultPath{resultPath(controlPath, 1), resultPath(variantPath, 2)}, got.Paths)
	require.NotEmpty(t, got.Comparisons)
	comparison := got.Comparisons[0]
	assert.InDelta(t, 1.0/4, comparison.Control.Value, 1e-9)
	assert.InDelta(t, 2.0/3, comparison.Path.Value, 1e-9)
	assert.InDelta(t, 2.0/3-1.0/4, comparison.Difference, 1e-9)
	// The interval at 5% of 1 of 4 against 2 of 3, worked out apart from the app.
	assert.InDelta(t, -6.158381146, comparison.Lower.Value, 1e-9)
	assert.InDelta(t, 6.991714480, comparison.Upper.Value, 1e-9)
}

// A Result with the goal's matcher gives the goal's figures, at the goal's level: a Result is not
// one of the comparisons the level is divided over, so no list of them changes the goal's verdict.
// The lists follow the Results list: its order, a removed Result, an empty list. Each path has over
// 100 counted Enrollments and 10 conversions, so the goal has a verdict to keep. The frontend, /api
// and MCP give the same figures.
func TestAResultLeavesTheGoalsComparisonAsItIsAndFollowsTheList(t *testing.T) {
	w := newAcmeSplitOf(t, twoHoldouts())
	w.removeResult(t, testhelper.EID[siteapi.EntityID](fixtures.WorkspaceResultAcmeID))
	byPath := w.shoppersByPath(t, 280)
	control, variant := byPath[0][:105], byPath[1][:105]
	w.reach(t, slices.Concat(control, variant))
	w.clock.Advance(oneDay)
	w.record(t, "bought", slices.Concat(control[:15], variant[:50]))
	w.clock.Advance(8 * oneDay)

	empty := w.report(t)
	other := w.result(t, "Trial", "Trial Started")
	paid := w.result(t, "Bought", "bought")
	listed := w.report(t)

	assert.Empty(t, empty.WorkspaceResults)
	verdict := comparisonFor(variantPath, empty)
	assert.Equal(t, siteapi.ComparisonStatusSignificant, verdict.Status)
	assert.Equal(t, siteapi.NewOptComparisonDirection(siteapi.ComparisonDirectionBetter), verdict.Direction)
	assert.Equal(t, empty.Comparisons, listed.Comparisons)
	names := splitResultNames(listed)
	assert.Equal(t, []string{"Trial", "Bought"}, names)
	got := splitResult(paid, listed)
	assert.Equal(t, []siteapi.AutomationSplitResultPath{resultPath(controlPath, 15), resultPath(variantPath, 50)}, got.Paths)
	goal := comparisonFor(variantPath, listed)
	same := lo.FindOrElse(got.Comparisons, siteapi.WorkspaceResultComparison{}, func(c siteapi.WorkspaceResultComparison) bool {
		return c.Path.PathID == goal.Path.PathID
	})
	assert.Equal(t, siteapi.WorkspaceResultComparison{
		Control: goal.Control, Path: goal.Path, Difference: goal.Difference, Lower: goal.Lower, Upper: goal.Upper,
	}, same)

	lower, upper := same.Lower, same.Upper
	assert.InDelta(t, 0.105903202, lower.Value, 1e-9, "15 of 105 against 50 of 105 at 5%, worked out apart from the app")
	assert.InDelta(t, 0.560763465, upper.Value, 1e-9)

	bearer := w.env.ScopedBearerFor(t, fixtures.AcmeID, apitokens.ScopeAutomationsRead)
	params := externalapi.AutomationsReportParams{AutomationID: externalapi.EntityID(w.id)}
	api, err := w.env.ExternalWithToken(t, bearer).AutomationsReport(t.Context(), params)
	require.NoError(t, err)
	overMCP, err := w.env.ExternalOverMCP(t, bearer).AutomationsReport(t.Context(), params)
	require.NoError(t, err)
	require.NotEmpty(t, api.Splits)
	require.NotEmpty(t, overMCP.Splits)
	frontend, err := json.Marshal(listed.WorkspaceResults)
	require.NoError(t, err)
	external, err := json.Marshal(api.Splits[0].WorkspaceResults)
	require.NoError(t, err)
	agent, err := json.Marshal(overMCP.Splits[0].WorkspaceResults)
	require.NoError(t, err)
	assert.JSONEq(t, string(frontend), string(external), "/api gives the frontend's figures")
	assert.JSONEq(t, string(frontend), string(agent), "MCP gives the frontend's figures")

	require.NoError(t, w.owner.SiteWorkspaceResultsReorder(t.Context(), &siteapi.SiteWorkspaceResultOrderInput{Ids: []siteapi.EntityID{paid, other}},
		siteapi.SiteWorkspaceResultsReorderParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}))
	reordered := splitResultNames(w.report(t))
	assert.Equal(t, []string{"Bought", "Trial"}, reordered)
	w.removeResult(t, paid)
	left := splitResultNames(w.report(t))
	assert.Equal(t, []string{"Trial"}, left)
}

// An order Event of the tracker is no Result, though a goal takes it: a shop that sends both would
// count twice. Any other Event of the tracker is one.
func TestAnOrderEventOfTheTrackerCountsForNoPathAsAResult(t *testing.T) {
	spec := twoHoldouts()
	spec.goal = "Order Completed"
	w := newAcmeSplitOf(t, spec)
	ordered := w.result(t, "Ordered", "Order Completed")
	trial := testhelper.EID[siteapi.EntityID](fixtures.WorkspaceResultAcmeID)
	shopper := w.shoppersByPath(t, 10)[0][0]
	w.reach(t, []string{shopper})
	// test writes: the identified Visitor is the shopper whose tracker Events the Results are read from
	w.env.IdentifyVisitor(t, "split-visitor", shopper)
	tracked := &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{
		{VisitorID: "split-visitor", Action: "Order Completed"},
		{VisitorID: "split-visitor", Action: "Demo Booked"},
	}}
	// test writes: the tracker's Events after the Split are what the two Results are read from
	err := testhelper.CollectEvents(t.Context(), w.env.CollectAcme(t), tracked)
	require.NoError(t, err)
	w.clock.Advance(8 * oneDay)

	split := w.report(t)

	goalConversions := pathOf(controlPath, split).Conversions
	assert.Equal(t, siteapi.NewOptInt32(1), goalConversions)
	orderedPaths, trialPaths := splitResult(ordered, split).Paths, splitResult(trial, split).Paths
	assert.Equal(t, []siteapi.AutomationSplitResultPath{resultPath(controlPath, 0), resultPath(variantPath, 0)}, orderedPaths)
	assert.Equal(t, []siteapi.AutomationSplitResultPath{resultPath(controlPath, 1), resultPath(variantPath, 0)}, trialPaths)
}

// With no goal the Results are all a Split compares, an empty path included, and their level is
// divided over the paths compared with the first.
func TestASplitOfAnAutomationWithNoGoalComparesItsResults(t *testing.T) {
	spec := threeHoldouts()
	spec.goal = ""
	w := newAcmeSplitOf(t, spec)
	trial := testhelper.EID[siteapi.EntityID](fixtures.WorkspaceResultAcmeID)
	byPath := w.shoppersByPath(t, 60)
	control, variant, third := byPath[0][:4], byPath[1][:4], byPath[2][:4]
	w.reach(t, slices.Concat(control, variant, third))
	w.clock.Advance(oneDay)
	w.record(t, "Demo Booked", append(variant[:3:3], third[:1]...))
	w.clock.Advance(8 * oneDay)

	split := w.report(t)

	assert.Empty(t, split.Comparisons)
	got := splitResult(trial, split)
	assert.Equal(t, []siteapi.AutomationSplitResultPath{resultPath(controlPath, 0), resultPath(variantPath, 3), resultPath(thirdPath, 1)}, got.Paths)
	require.NotEmpty(t, got.Comparisons)
	// The interval of 0 of 4 against 3 of 4 at 5% over the two comparisons, worked out apart from the app.
	lower, upper := got.Comparisons[0].Lower, got.Comparisons[0].Upper
	assert.InDelta(t, -4.545851056, lower.Value, 1e-9)
	assert.InDelta(t, 6.045851056, upper.Value, 1e-9)
}

// A Result added after its Events counts them at once, with no job run, in the live version and in
// an earlier one.
func TestAResultAddedAfterItsEventsIsComparedAtOnceInEveryVersion(t *testing.T) {
	w := newAcmeSplitOf(t, twoHoldouts())
	before := w.result(t, "Before", "Trial Started")
	byPath := w.shoppersByPath(t, 20)
	w.reach(t, append(byPath[0][:3:3], byPath[1][:3]...))
	w.record(t, "Trial Started", byPath[1][:2])
	w.clock.Advance(8 * oneDay)
	// test writes: the Owner publishing the Automation again, its Split unchanged but for the Event that enrolls, makes the first version an earlier one
	_, err := w.owner.SiteAutomationsUpdate(t.Context(), &siteapi.SiteUpdateAutomationInput{Trigger: siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger("cart_abandoned"))},
		siteapi.SiteAutomationsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: w.id})
	require.NoError(t, err)
	w.publish(t)

	after := w.result(t, "After", "Trial Started")
	earlier := w.reportOf(t, new(int32(1)))
	live := w.report(t)

	require.NotEmpty(t, earlier.Splits)
	want := []siteapi.AutomationSplitResultPath{resultPath(controlPath, 0), resultPath(variantPath, 2)}
	beforeEarlier, afterEarlier := splitResult(before, earlier.Splits[0]), splitResult(after, earlier.Splits[0])
	assert.Equal(t, want, beforeEarlier.Paths)
	assert.Equal(t, beforeEarlier.Comparisons, afterEarlier.Comparisons)
	assert.Equal(t, want, afterEarlier.Paths)
	afterLive := splitResult(after, live).Paths
	assert.Equal(t, []siteapi.AutomationSplitResultPath{resultPath(controlPath, 0), resultPath(variantPath, 0)}, afterLive)
}
