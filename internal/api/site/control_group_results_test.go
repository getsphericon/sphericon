package site_test

import (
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

// The Results of the Control group's report (ADR 0404) over Controlled, which has no Order, no
// Reporting currency and no Result: its open period, five days old, holds ContactControlledMember
// back and not ContactControlledOutsider, so each share is 0 or 1.

const (
	controlledMember   = "member@controlled.example.com"
	controlledOutsider = "outsider@controlled.example.com"
)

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
		Email:      externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)),
		Action:     action,
		OccurredAt: externalapi.NewOptNilTimestamp(externalapi.Timestamp(time.Now().Add(-ago))),
	}
}

func record(t *testing.T, env *testhelper.TestEnv, backfill bool, events ...externalapi.EventInput) {
	t.Helper()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ControlledID, apitokens.ScopeEventsWrite))
	require.NoError(t, testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Backfill: externalapi.NewOptBool(backfill), Events: events}))
}

func addResults(t *testing.T, c *siteapi.Client, actions ...string) []siteapi.EntityID {
	t.Helper()
	return lo.Map(actions, func(action string, _ int) siteapi.EntityID {
		id, err := addResult(t, c, fixtures.ControlledID, resultEvent(action, action))
		require.NoError(t, err)
		return id
	})
}

// Loaded history counts by its own time, and an Event the tracker saw before an Identify counts
// once the Contact is known.
func TestTheControlGroupsResultsCountHistoryAndStitchedEvents(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ControlledOwnerEmail)
	addResults(t, owner, "Trial Started", "Call Booked")
	tracker := env.CollectWithKey(t, "omck_test_controlled_collect_key")

	record(t, env, true, personEvent(controlledMember, "Trial Started", oneDay), personEvent(controlledOutsider, "Trial Started", 10*oneDay))
	require.NoError(t, testhelper.CollectEvents(t.Context(), tracker, &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{VisitorID: "controlled-device", Action: "Call Booked"}},
	}))
	anonymous := sides(controlledReport(t, owner)[0])
	// test writes: the Identify is what stitches the Event this test counts
	require.NoError(t, tracker.CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
		VisitorID: "controlled-device", Email: collectapi.NewOptNilEmailAddress(controlledOutsider),
	}))
	linked := sides(controlledReport(t, owner)[0])

	assert.Equal(t, map[string][2]float64{"Trial Started": {1, 0}, "Call Booked": {0, 0}}, anonymous,
		"the history inside the period counts and the one before it does not")
	assert.Equal(t, map[string][2]float64{"Trial Started": {1, 0}, "Call Booked": {0, 1}}, linked)
}

// An order Event of the tracker is no Result (ADR 0355).
func TestTheControlGroupsResultsLeaveOutTheTrackersOrders(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ControlledOwnerEmail)
	addResults(t, owner, "Order Completed")
	tracker := env.CollectWithKey(t, "omck_test_controlled_collect_key")
	order := func(id string) (collectapi.JSONObject, externalapi.JSONObject) {
		tracked := collectapi.JSONObject{"order_id": jx.Raw(`"` + id + `"`), "total": jx.Raw(`10`), "currency": jx.Raw(`"USD"`)}
		return tracked, externalapi.JSONObject(tracked)
	}
	trackedOrder, _ := order("tracked-1")
	_, servedOrder := order("served-1")

	// test writes: the Identify gives the tracker's order a Contact, so only its origin leaves it out
	require.NoError(t, tracker.CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
		VisitorID: "controlled-shop", Email: collectapi.NewOptNilEmailAddress(controlledOutsider),
	}))
	require.NoError(t, testhelper.CollectEvents(t.Context(), tracker, &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{VisitorID: "controlled-shop", Action: "Order Completed", Properties: collectapi.NewOptNilJSONObject(trackedOrder)}},
	}))
	served := personEvent(controlledMember, "Order Completed", 0)
	served.Properties = externalapi.NewOptNilJSONObject(servedOrder)
	record(t, env, false, served)

	got := sides(controlledReport(t, owner)[0])
	assert.Equal(t, map[string][2]float64{"Order Completed": {1, 0}}, got)
}

// A Result added after the Events is compared at once, in the period that ended and the running one,
// and the list of rows is the Results list: its order, without a removed Result.
func TestTheControlGroupsResultsFollowTheList(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ControlledOwnerEmail)
	controlled := idStr(fixtures.ControlledID)
	empty := controlledReport(t, owner)[0]
	record(t, env, false, personEvent(controlledMember, "Trial Started", time.Hour))
	// test writes: the reset ends the period the Event fell in and starts another
	_, err := owner.SiteWorkspacesUpdateControlGroup(t.Context(), &siteapi.SiteUpdateControlGroupInput{Reset: siteapi.NewOptBool(true)},
		siteapi.SiteWorkspacesUpdateControlGroupParams{WorkspaceID: controlled})
	require.NoError(t, err)

	ids := addResults(t, owner, "Trial Started", "Call Booked")
	added := controlledReport(t, owner)
	require.NoError(t, owner.SiteWorkspaceResultsReorder(t.Context(), &siteapi.SiteWorkspaceResultOrderInput{Ids: []siteapi.EntityID{ids[1], ids[0]}},
		siteapi.SiteWorkspaceResultsReorderParams{WorkspaceID: controlled}))
	reordered := resultRows(controlledReport(t, owner)[0])
	require.NoError(t, owner.SiteWorkspaceResultsDelete(t.Context(), siteapi.SiteWorkspaceResultsDeleteParams{WorkspaceID: controlled, ResultID: ids[0]}))
	removed := resultRows(controlledReport(t, owner)[0])

	assert.Empty(t, resultRows(empty))
	runs := lo.Map(added, func(p siteapi.ControlGroupPeriodReport, _ int) bool { return p.EndedAt.Null })
	require.Equal(t, []bool{true, false}, runs, "the running period and the one the reset ended")
	running, ended := added[0], added[1]
	assert.Equal(t, map[string][2]float64{"Trial Started": {1, 0}, "Call Booked": {0, 0}}, sides(ended))
	assert.Equal(t, []string{"Trial Started", "Call Booked"}, resultRows(running))
	assert.Equal(t, [2]float64{}, sides(running)["Trial Started"], "the Event is before the running period")
	assert.True(t, ended.Results[0].ContactShare.Lower.Null, "a side of one Contact has no interval")
	assert.Equal(t, []string{"Call Booked", "Trial Started"}, reordered)
	assert.Equal(t, []string{"Call Booked"}, removed)
}

// /api and MCP give the console's figures.
func TestTheExternalAPIAndMCPGiveTheConsolesResults(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ControlledOwnerEmail)
	addResults(t, owner, "Trial Started")
	record(t, env, false, personEvent(controlledMember, "Trial Started", 0))
	bearer := env.ScopedBearerFor(t, fixtures.ControlledID, apitokens.ScopeEventsWrite)

	console := controlledReport(t, owner)[0]
	external, err := env.ExternalWithToken(t, bearer).WorkspaceControlGroupReport(t.Context())
	require.NoError(t, err)
	overMCP, err := env.ExternalOverMCP(t, bearer).WorkspaceControlGroupReport(t.Context())
	require.NoError(t, err)

	figures := sides(console)
	require.Equal(t, map[string][2]float64{"Trial Started": {1, 0}}, figures)
	for _, got := range []*externalapi.ControlGroupReport{external, overMCP} {
		names := lo.Map(got.Periods, func(p externalapi.ControlGroupPeriodReport, _ int) []string {
			return lo.Map(p.Results, func(r externalapi.ControlGroupResultComparison, _ int) string { return string(r.Name) })
		})
		require.Equal(t, [][]string{{"Trial Started"}}, names)
		r := got.Periods[0].Results[0]
		assert.Equal(t, string(console.Results[0].ResultID), string(r.ResultID))
		assert.Equal(t, []float64{1, 0}, []float64{r.ContactShare.ControlGroup, r.ContactShare.Rest})
	}
}
