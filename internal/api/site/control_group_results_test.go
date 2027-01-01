package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Results of the Control group's report (ADR 0404). The periods of Halfheld and of Controlled each
// hold one Contact back and not the other, so each share is 0 or 1.

// heldResult is the two shares of a Result of a period, the Control group's first.
type heldResult struct {
	Name               string
	ControlGroup, Rest float64
}

func heldResults(p siteapi.ControlGroupPeriodReport) []heldResult {
	return lo.Map(p.Results, func(r siteapi.ControlGroupResultComparison, _ int) heldResult {
		return heldResult{string(r.Name), r.ContactShare.ControlGroup, r.ContactShare.Rest}
	})
}

// periodsGoing says of each period of the report, the newest first, whether it is still going.
func periodsGoing(report *siteapi.ControlGroupReport) []bool {
	return lo.Map(report.Periods, func(p siteapi.ControlGroupPeriodReport, _ int) bool { return p.EndedAt.Null })
}

// Halfheld added its Results after every Event, and lists them out of the order of their ids: each period,
// the running one and the one that ended, has a row of every Result, in the list's order. An Event counts in
// the period of its own time: the member asked for a demo in the one that ended. Loaded history counts as
// any Event does, the outsider's from before both periods nowhere. What the tracker saw counts once it is a
// Contact's: the outsider's call does and a stranger's does not. Its order Event is no Result (ADR 0355), so
// the outsider's counts nowhere, while the member's, reported by the shop's server, does.
func TestTheControlGroupsResultsCountTheEventsOfEachPeriod(t *testing.T) {
	env := testhelper.Setup(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteWorkspacesGetControlGroupReportParams{WorkspaceID: eid(fixtures.HalfheldID)}

	report, err := fern.SiteWorkspacesGetControlGroupReport(t.Context(), params)

	require.NoError(t, err)
	going := periodsGoing(report)
	require.Equal(t, []bool{true, false}, going)
	running, ended := report.Periods[0], report.Periods[1]
	inRunning, inEnded := heldResults(running), heldResults(ended)
	assert.Equal(t, []heldResult{{"Demo Asked", 0, 0}, {"Order Completed", 1, 0}, {"Call Booked", 0, 1}, {"Trial Started", 1, 0}}, inRunning)
	assert.Equal(t, []heldResult{{"Demo Asked", 1, 0}, {"Order Completed", 0, 0}, {"Call Booked", 0, 0}, {"Trial Started", 0, 0}}, inEnded)
	demo := ended.Results[0]
	assert.Equal(t, eid(fixtures.WorkspaceResultHalfheldDemoID), demo.ResultID)
	assert.True(t, demo.ContactShare.Lower.Null, "a side of one Contact has no interval")
	assert.True(t, demo.ContactShare.Upper.Null)
}

// Without a Result in the list a period has none.
func TestAControlGroupPeriodOfAWorkspaceWithNoResultListsNone(t *testing.T) {
	env := testhelper.Setup(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteWorkspacesGetControlGroupReportParams{WorkspaceID: eid(fixtures.ForklessID)}

	report, err := fern.SiteWorkspacesGetControlGroupReport(t.Context(), params)

	require.NoError(t, err)
	going := periodsGoing(report)
	require.Equal(t, []bool{true}, going)
	assert.Empty(t, report.Periods[0].Results)
}

// controlledOnTheExternalAPI asserts the one period of Controlled, whose member ordered a day ago.
func controlledOnTheExternalAPI(t *testing.T, report *externalapi.ControlGroupReport) {
	t.Helper()
	going := lo.Map(report.Periods, func(p externalapi.ControlGroupPeriodReport, _ int) bool { return p.EndedAt.Null })
	require.Equal(t, []bool{true}, going)
	got := lo.Map(report.Periods[0].Results, func(r externalapi.ControlGroupResultComparison, _ int) heldResult {
		return heldResult{string(r.Name), r.ContactShare.ControlGroup, r.ContactShare.Rest}
	})
	assert.Equal(t, []heldResult{{"Trial Started", 0, 0}, {"Call Booked", 0, 0}, {"Order Completed", 1, 0}}, got)
	assert.Equal(t, testhelper.EID[externalapi.EntityID](fixtures.WorkspaceResultControlledOrderID), report.Periods[0].Results[2].ResultID)
}

func TestTheFrontendGivesTheControlGroupsResults(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ControlledOwnerEmail)
	params := siteapi.SiteWorkspacesGetControlGroupReportParams{WorkspaceID: eid(fixtures.ControlledID)}

	report, err := owner.SiteWorkspacesGetControlGroupReport(t.Context(), params)

	require.NoError(t, err)
	going := periodsGoing(report)
	require.Equal(t, []bool{true}, going)
	got := heldResults(report.Periods[0])
	assert.Equal(t, []heldResult{{"Trial Started", 0, 0}, {"Call Booked", 0, 0}, {"Order Completed", 1, 0}}, got)
	assert.Equal(t, eid(fixtures.WorkspaceResultControlledOrderID), report.Periods[0].Results[2].ResultID)
}

// /api gives the frontend's figures.
func TestTheExternalAPIGivesTheControlGroupsResults(t *testing.T) {
	env := testhelper.Setup(t)
	shop := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ControlledID, apitokens.ScopeEventsWrite))

	report, err := shop.WorkspaceControlGroupReport(t.Context())

	require.NoError(t, err)
	controlledOnTheExternalAPI(t, report)
}

// MCP gives the frontend's figures.
func TestMCPGivesTheControlGroupsResults(t *testing.T) {
	env := testhelper.Setup(t)
	agent := env.ExternalOverMCP(t, env.ScopedBearerFor(t, fixtures.ControlledID, apitokens.ScopeEventsWrite))

	report, err := agent.WorkspaceControlGroupReport(t.Context())

	require.NoError(t, err)
	controlledOnTheExternalAPI(t, report)
}
