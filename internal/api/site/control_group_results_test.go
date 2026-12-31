package site_test

import (
	"crypto/rand"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Results of the Control group's report (ADR 0404) over Controlled, which has no Order and no
// Reporting currency, and the Results "Trial Started", "Call Booked" and "Order Completed": its open
// period, five days old, holds ContactControlledMember back and not ContactControlledOutsider, so
// each share is 0 or 1. The member's "Order Completed" of a day ago is a fixture Event.

func controlledReport(t *testing.T, c *siteapi.Client) []siteapi.ControlGroupPeriodReport {
	t.Helper()
	got, err := c.SiteWorkspacesGetControlGroupReport(t.Context(), siteapi.SiteWorkspacesGetControlGroupReportParams{WorkspaceID: idStr(fixtures.ControlledID)})
	require.NoError(t, err)
	return got.Periods
}

// sides are the two shares of each Result of the period, the Control group's first, by the Result's
// name.
func sides(p siteapi.ControlGroupPeriodReport) map[string][2]float64 {
	return lo.SliceToMap(p.Results, func(r siteapi.ControlGroupResultComparison) (string, [2]float64) {
		return string(r.Name), [2]float64{r.ContactShare.ControlGroup, r.ContactShare.Rest}
	})
}

func resultRows(p siteapi.ControlGroupPeriodReport) []string {
	return lo.Map(p.Results, func(r siteapi.ControlGroupResultComparison, _ int) string { return string(r.Name) })
}

// personEvent is one Event of the person with the email, ago before now.
func personEvent(email, action string, ago time.Duration) externalapi.EventInput {
	return externalapi.EventInput{
		Email:         externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)),
		Action:        action,
		OccurredAt:    externalapi.NewOptNilTimestamp(externalapi.Timestamp(time.Now().Add(-ago))),
		ClientEventID: externalapi.NewOptNilClientEventID(externalapi.ClientEventID(rand.Text())),
	}
}

func record(t *testing.T, env *testhelper.TestEnv, backfill bool, events ...externalapi.EventInput) {
	t.Helper()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ControlledID, apitokens.ScopeEventsWrite))
	// test writes: the callers read the report for these Events, loaded as history or recorded before a change
	require.NoError(t, testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Backfill: externalapi.NewOptBool(backfill), Events: events}))
}

// removeControlledResults removes the Results from Controlled's list.
func removeControlledResults(t *testing.T, c *siteapi.Client, ids ...siteapi.EntityID) {
	t.Helper()
	for _, id := range ids {
		// test writes: the callers read the report of the list without the Result
		require.NoError(t, c.SiteWorkspaceResultsDelete(t.Context(), siteapi.SiteWorkspaceResultsDeleteParams{WorkspaceID: idStr(fixtures.ControlledID), ResultID: id}))
	}
}

// Loaded history counts by its own time, and an Event the tracker saw before an Identify counts
// once the Contact is known.
func TestTheControlGroupsResultsCountHistoryAndStitchedEvents(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ControlledOwnerEmail)
	tracker := env.CollectWithKey(t, fixtures.ControlledCollectKey)

	record(t, env, true, personEvent(fixtures.ContactControlledMemberEmail, "Trial Started", oneDay), personEvent(fixtures.ContactControlledOutsiderEmail, "Trial Started", 10*oneDay))
	// test writes: the tracker's Event of a Visitor nobody knows yet is the one the Identify below stitches
	require.NoError(t, testhelper.CollectEvents(t.Context(), tracker, &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{VisitorID: "controlled-device", Action: "Call Booked"}},
	}))
	anonymous := sides(controlledReport(t, owner)[0])
	// test writes: the Identify is what stitches the Event this test counts
	require.NoError(t, tracker.CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
		VisitorID: "controlled-device", Email: collectapi.NewOptNilEmailAddress(fixtures.ContactControlledOutsiderEmail),
	}))
	linked := sides(controlledReport(t, owner)[0])

	assert.Equal(t, map[string][2]float64{"Trial Started": {1, 0}, "Call Booked": {0, 0}, "Order Completed": {1, 0}}, anonymous,
		"the history inside the period counts and the one before it does not")
	assert.Equal(t, map[string][2]float64{"Trial Started": {1, 0}, "Call Booked": {0, 1}, "Order Completed": {1, 0}}, linked)
}

// An order Event of the tracker is no Result (ADR 0355): the outsider's counts nowhere, while the
// member's, reported by the shop's server, does.
func TestTheControlGroupsResultsLeaveOutTheTrackersOrders(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ControlledOwnerEmail)
	tracker := env.CollectWithKey(t, fixtures.ControlledCollectKey)
	trackedOrder := collectapi.JSONObject{"order_id": jx.Raw(`"tracked-1"`), "total": jx.Raw(`10`), "currency": jx.Raw(`"USD"`)}

	// test writes: the Identify gives the tracker's order a Contact, so only its origin leaves it out
	require.NoError(t, tracker.CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
		VisitorID: "controlled-shop", Email: collectapi.NewOptNilEmailAddress(fixtures.ContactControlledOutsiderEmail),
	}))
	// test writes: the tracker's order is the Event the report must leave out
	require.NoError(t, testhelper.CollectEvents(t.Context(), tracker, &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{VisitorID: "controlled-shop", Action: "Order Completed", Properties: collectapi.NewOptNilJSONObject(trackedOrder)}},
	}))
	got := sides(controlledReport(t, owner)[0])
	assert.Equal(t, map[string][2]float64{"Trial Started": {0, 0}, "Call Booked": {0, 0}, "Order Completed": {1, 0}}, got)
}

// A Result added after the Events is compared at once, in the period that ended and the running one,
// and the list of rows is the Results list: its order, without a removed Result, empty with it.
func TestTheControlGroupsResultsFollowTheList(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ControlledOwnerEmail)
	controlled := idStr(fixtures.ControlledID)
	trial := testhelper.EID[siteapi.EntityID](fixtures.WorkspaceResultControlledTrialID)
	call := testhelper.EID[siteapi.EntityID](fixtures.WorkspaceResultControlledCallID)
	order := testhelper.EID[siteapi.EntityID](fixtures.WorkspaceResultControlledOrderID)
	record(t, env, false, personEvent(fixtures.ContactControlledMemberEmail, "Demo Asked", time.Hour))
	// test writes: the reset ends the period the Event fell in and starts another
	_, err := owner.SiteWorkspacesUpdateControlGroup(t.Context(), &siteapi.SiteUpdateControlGroupInput{Reset: siteapi.NewOptBool(true)},
		siteapi.SiteWorkspacesUpdateControlGroupParams{WorkspaceID: controlled})
	require.NoError(t, err)

	demo, err := addResult(t, owner, fixtures.ControlledID, resultEvent("Demo Asked", "Demo Asked"))
	require.NoError(t, err)
	added := controlledReport(t, owner)
	require.NoError(t, owner.SiteWorkspaceResultsReorder(t.Context(), &siteapi.SiteWorkspaceResultOrderInput{Ids: []siteapi.EntityID{demo, order, call, trial}},
		siteapi.SiteWorkspaceResultsReorderParams{WorkspaceID: controlled}))
	reordered := resultRows(controlledReport(t, owner)[0])
	removeControlledResults(t, owner, call)
	removed := resultRows(controlledReport(t, owner)[0])
	removeControlledResults(t, owner, demo, order, trial)
	emptied := resultRows(controlledReport(t, owner)[0])

	runs := lo.Map(added, func(p siteapi.ControlGroupPeriodReport, _ int) bool { return p.EndedAt.Null })
	require.Equal(t, []bool{true, false}, runs, "the running period and the one the reset ended")
	running, ended := added[0], added[1]
	endedSides := sides(ended)
	assert.Equal(t, map[string][2]float64{"Trial Started": {0, 0}, "Call Booked": {0, 0}, "Order Completed": {1, 0}, "Demo Asked": {1, 0}}, endedSides)
	runningRows := resultRows(running)
	assert.Equal(t, []string{"Trial Started", "Call Booked", "Order Completed", "Demo Asked"}, runningRows)
	runningDemo := sides(running)["Demo Asked"]
	assert.Equal(t, [2]float64{}, runningDemo, "the Event is before the running period")
	endedLower := ended.Results[0].ContactShare.Lower
	assert.True(t, endedLower.Null, "a side of one Contact has no interval")
	assert.Equal(t, []string{"Demo Asked", "Order Completed", "Call Booked", "Trial Started"}, reordered)
	assert.Equal(t, []string{"Demo Asked", "Order Completed", "Trial Started"}, removed)
	assert.Empty(t, emptied)
}

// /api and MCP give the frontend's figures.
func TestTheExternalAPIAndMCPGiveTheFrontendsResults(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ControlledOwnerEmail)
	bearer := env.ScopedBearerFor(t, fixtures.ControlledID, apitokens.ScopeEventsWrite)

	frontend := controlledReport(t, owner)[0]
	external, err := env.ExternalWithToken(t, bearer).WorkspaceControlGroupReport(t.Context())
	require.NoError(t, err)
	overMCP, err := env.ExternalOverMCP(t, bearer).WorkspaceControlGroupReport(t.Context())
	require.NoError(t, err)

	figures := sides(frontend)
	require.Equal(t, map[string][2]float64{"Trial Started": {0, 0}, "Call Booked": {0, 0}, "Order Completed": {1, 0}}, figures)
	for _, got := range []*externalapi.ControlGroupReport{external, overMCP} {
		names := lo.Map(got.Periods, func(p externalapi.ControlGroupPeriodReport, _ int) []string {
			return lo.Map(p.Results, func(r externalapi.ControlGroupResultComparison, _ int) string { return string(r.Name) })
		})
		require.Equal(t, [][]string{{"Trial Started", "Call Booked", "Order Completed"}}, names)
		r := got.Periods[0].Results[2]
		frontendID, id := string(frontend.Results[2].ResultID), string(r.ResultID)
		assert.Equal(t, frontendID, id)
		shares := []float64{r.ContactShare.ControlGroup, r.ContactShare.Rest}
		assert.Equal(t, []float64{1, 0}, shares)
	}
}
