package site_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Control group (ADR 0163) as the console turns it on, changes and resets it.

func controlGroup(t *testing.T, c *siteapi.Client) *siteapi.SiteControlGroupResource {
	t.Helper()
	got, err := c.SiteWorkspacesGetControlGroup(t.Context(), siteapi.SiteWorkspacesGetControlGroupParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)
	return got
}

// updateControlGroup changes the Control group on the revision it reads first (ADR 0119).
func updateControlGroup(t *testing.T, c *siteapi.Client, in siteapi.SiteUpdateControlGroupInput) (*siteapi.SiteControlGroupResource, error) {
	t.Helper()
	read, err := c.SiteWorkspacesGetControlGroup(t.Context(), siteapi.SiteWorkspacesGetControlGroupParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err, "every member reads the group")
	in.Revision = siteapi.NewOptRevision(read.Revision)
	return c.SiteWorkspacesUpdateControlGroup(t.Context(), &in, siteapi.SiteWorkspacesUpdateControlGroupParams{WorkspaceId: fixtures.AcmeID})
}

func controlGroupReport(t *testing.T, c *siteapi.Client) []siteapi.ControlGroupPeriodReport {
	t.Helper()
	got, err := c.SiteWorkspacesGetControlGroupReport(t.Context(), siteapi.SiteWorkspacesGetControlGroupReportParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)
	return got.Periods
}

// januaryStart is when Acme's fixture period of January started.
const januaryStart = "2026-01-01T00:00:00Z"

// periodStarts are the start times of a report's periods, in their order.
func periodStarts(periods []siteapi.ControlGroupPeriodReport) []string {
	return lo.Map(periods, func(p siteapi.ControlGroupPeriodReport, _ int) string { return startOf(p.StartedAt) })
}

func startOf(at siteapi.Timestamp) string { return time.Time(at).UTC().Format(time.RFC3339) }

// Acme's group ran in January at 5% and is off: its period stays in the report.
func TestAnOffControlGroupKeepsItsLastShareAndItsPeriods(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)

	got := controlGroup(t, member)
	periods := controlGroupReport(t, member)

	assert.False(t, got.Enabled)
	assert.Equal(t, siteapi.ControlGroupShare(5), got.Share)
	assert.True(t, got.StartedAt.Null)
	starts := periodStarts(periods)
	require.Equal(t, []string{januaryStart}, starts)
	assert.False(t, periods[0].EndedAt.Null, "January ended")
}

// Turning the group on starts a period every member sees, and records who did it.
func TestAnAdminTurnsTheControlGroupOn(t *testing.T) {
	env := testhelper.Setup(t)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)

	updated, err := updateControlGroup(t, admin, siteapi.SiteUpdateControlGroupInput{Enabled: siteapi.NewOptBool(true), Share: siteapi.NewOptControlGroupShare(10)})
	require.NoError(t, err)

	assert.True(t, updated.Enabled)
	assert.Equal(t, siteapi.ControlGroupShare(10), updated.Share)
	assert.False(t, updated.StartedAt.Null)
	periods := controlGroupReport(t, env.SiteActor(t, fixtures.MemberMaryEmail))
	starts := periodStarts(periods)
	require.Equal(t, []string{startOf(updated.StartedAt.Value), januaryStart}, starts, "the new period and January's")
	assert.True(t, periods[0].EndedAt.Null, "the period runs")
	assert.Equal(t, siteapi.ControlGroupShare(10), periods[0].Share)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	entry, found := lo.Find(entries, func(e *events.AuditEntry) bool { return e.Action == events.ActionWorkspaceControlGroupChange })
	require.True(t, found)
	diff, err := json.Marshal(lo.OmitByKeys(entry.Diff, []string{"control_group_period"}))
	require.NoError(t, err)
	assert.JSONEq(t, `{"control_group_enabled":{"from":false,"to":true},"control_group_share":{"from":5,"to":10}}`, string(diff))
	assert.Contains(t, entry.Diff, "control_group_period", "a new period is named")
}

// A reset, a new share and turning the group off each end the running period, which stays in the
// report; the first two start the next one.
func TestEveryNewGroupIsAPeriodOfItsOwn(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	steps := []siteapi.SiteUpdateControlGroupInput{
		{Enabled: siteapi.NewOptBool(true)},
		{Reset: siteapi.NewOptBool(true)},
		{Share: siteapi.NewOptControlGroupShare(20)},
		{Enabled: siteapi.NewOptBool(false)},
	}
	for _, in := range steps {
		_, err := updateControlGroup(t, owner, in)
		require.NoError(t, err)
	}

	got := controlGroup(t, owner)
	periods := controlGroupReport(t, owner)

	assert.False(t, got.Enabled)
	assert.Equal(t, siteapi.ControlGroupShare(20), got.Share, "an off group keeps its last share")
	assert.Equal(t, []siteapi.ControlGroupShare{20, 5, 5, 5}, lo.Map(periods, func(p siteapi.ControlGroupPeriodReport, _ int) siteapi.ControlGroupShare { return p.Share }), "newest first, January's last")
	assert.Equal(t, []bool{false, false, false, false}, lo.Map(periods, func(p siteapi.ControlGroupPeriodReport, _ int) bool { return p.EndedAt.Null }), "every period ended")
}

// A change that changes nothing starts no period and records nothing.
func TestTurningOnAGroupThatIsOnChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	first, err := updateControlGroup(t, owner, siteapi.SiteUpdateControlGroupInput{Enabled: siteapi.NewOptBool(true)})
	require.NoError(t, err)

	again, err := updateControlGroup(t, owner, siteapi.SiteUpdateControlGroupInput{Enabled: siteapi.NewOptBool(true), Share: siteapi.NewOptControlGroupShare(5)})
	require.NoError(t, err)

	periods := controlGroupReport(t, owner)
	assert.Equal(t, first.StartedAt, again.StartedAt)
	assert.Equal(t, first.Revision, again.Revision)
	starts := periodStarts(periods)
	assert.Equal(t, []string{startOf(first.StartedAt.Value), januaryStart}, starts, "one new period beside January's")
}

func TestTheControlGroupRefusesWhatItCannotDo(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	read := controlGroup(t, owner)

	_, resetOff := updateControlGroup(t, owner, siteapi.SiteUpdateControlGroupInput{Reset: siteapi.NewOptBool(true)})
	_, shareOff := updateControlGroup(t, owner, siteapi.SiteUpdateControlGroupInput{Share: siteapi.NewOptControlGroupShare(10)})
	_, member := updateControlGroup(t, env.SiteActor(t, fixtures.MemberMaryEmail), siteapi.SiteUpdateControlGroupInput{Enabled: siteapi.NewOptBool(true)})
	_, err := updateControlGroup(t, owner, siteapi.SiteUpdateControlGroupInput{Enabled: siteapi.NewOptBool(true)})
	require.NoError(t, err)
	_, offAndReset := updateControlGroup(t, owner, siteapi.SiteUpdateControlGroupInput{Enabled: siteapi.NewOptBool(false), Reset: siteapi.NewOptBool(true)})
	_, stale := owner.SiteWorkspacesUpdateControlGroup(t.Context(), &siteapi.SiteUpdateControlGroupInput{Revision: siteapi.NewOptRevision(read.Revision), Enabled: siteapi.NewOptBool(false)},
		siteapi.SiteWorkspacesUpdateControlGroupParams{WorkspaceId: fixtures.AcmeID})

	testhelper.SiteRefusal(t, resetOff, http.StatusConflict)
	testhelper.SiteRefusal(t, shareOff, http.StatusConflict)
	testhelper.SiteRefusal(t, member, http.StatusForbidden)
	testhelper.SiteRefusal(t, offAndReset, http.StatusUnprocessableEntity)
	testhelper.SiteRefusal(t, stale, http.StatusConflict)
	after := controlGroup(t, owner)
	assert.True(t, after.Enabled, "neither the contradicting nor the stale change turned it off")
	assert.Equal(t, siteapi.ControlGroupShare(5), after.Share, "the refused share was not taken")
}
