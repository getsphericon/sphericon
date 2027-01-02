package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/controlgroupperiod"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// The Control group (ADR 0163) as the frontend turns it on, changes and resets it. Acme's group ran in
// January at 5% and is off; Controlled's runs at 5% for five days.

// heldPeriod is a stored period of a Control group: its share and whether it runs.
type heldPeriod struct {
	Share   int
	Running bool
}

// heldPeriods are the periods of the Workspace's Control group, the newest first.
func heldPeriods(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []heldPeriod {
	t.Helper()
	rows, err := scoped.New(env.DB, workspaceID).ControlGroupPeriod().Query().Order(ent.Desc(controlgroupperiod.FieldStartedAt)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(p *ent.ControlGroupPeriod, _ int) heldPeriod {
		return heldPeriod{Share: p.Share, Running: p.EndedAt == nil}
	})
}

// An off group keeps its last share, and every member reads it.
func TestAnOffControlGroupKeepsItsLastShare(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteWorkspacesGetControlGroupParams{WorkspaceID: eid(fixtures.AcmeID)}

	group, err := mary.SiteWorkspacesGetControlGroup(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, group.Enabled)
	assert.Equal(t, siteapi.ControlGroupShare(5), group.Share)
	assert.True(t, group.StartedAt.Null)
}

// An ended period stays in the report, which every member reads.
func TestTheReportOfAnOffControlGroupKeepsItsPeriods(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteWorkspacesGetControlGroupReportParams{WorkspaceID: eid(fixtures.AcmeID)}

	report, err := mary.SiteWorkspacesGetControlGroupReport(t.Context(), params)

	require.NoError(t, err)
	started := lo.Map(report.Periods, func(p siteapi.ControlGroupPeriodReport, _ int) time.Time { return time.Time(p.StartedAt).UTC() })
	require.Equal(t, []time.Time{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}, started)
	endedAt := time.Time(report.Periods[0].EndedAt.Value).UTC()
	assert.Equal(t, time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), endedAt)
	assert.Equal(t, siteapi.ControlGroupShare(5), report.Periods[0].Share)
}

// Turning the group on starts a period beside January's, and records who did it.
func TestAnAdminTurnsTheControlGroupOn(t *testing.T) {
	env := testhelper.Setup(t)
	alice := env.SiteActor(t, fixtures.AdminAliceEmail)
	params := siteapi.SiteWorkspacesUpdateControlGroupParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteUpdateControlGroupInput{Enabled: siteapi.NewOptBool(true), Share: siteapi.NewOptControlGroupShare(10)}

	group, err := alice.SiteWorkspacesUpdateControlGroup(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, group.Enabled)
	assert.Equal(t, siteapi.ControlGroupShare(10), group.Share)
	assert.False(t, group.StartedAt.Null)
	periods := heldPeriods(t, env, fixtures.AcmeID)
	assert.Equal(t, []heldPeriod{{Share: 10, Running: true}, {Share: 5}}, periods)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := auditActions(entries)
	require.Equal(t, []auditaction.Action{auditaction.WorkspaceControlGroupChange}, actions)
	assert.Equal(t, testhelper.ID(fixtures.AdminAliceID), entries[0].Actor.ID)
	assert.Contains(t, entries[0].Diff, "control_group_period", "a new period is named")
	settings := lo.OmitByKeys(entries[0].Diff, []string{"control_group_period"})
	assert.Equal(t, map[string]any{eligibility.DiffControlGroupEnabled: events.Change(false, true), eligibility.DiffControlGroupShare: events.Change(5.0, 10.0)}, settings)
}

// A reset, a new share and turning the group off each end the running period, which stays; the first two
// start the next one.
func TestEveryNewControlGroupIsAPeriodOfItsOwn(t *testing.T) {
	for name, tc := range map[string]struct {
		form        siteapi.SiteUpdateControlGroupInput
		wantEnabled bool
		wantShare   siteapi.ControlGroupShare
		wantPeriods []heldPeriod
	}{
		"reset":     {siteapi.SiteUpdateControlGroupInput{Reset: siteapi.NewOptBool(true)}, true, 5, []heldPeriod{{Share: 5, Running: true}, {Share: 5}}},
		"new share": {siteapi.SiteUpdateControlGroupInput{Share: siteapi.NewOptControlGroupShare(20)}, true, 20, []heldPeriod{{Share: 20, Running: true}, {Share: 5}}},
		"off":       {siteapi.SiteUpdateControlGroupInput{Enabled: siteapi.NewOptBool(false)}, false, 5, []heldPeriod{{Share: 5}}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, fixtures.ControlledOwnerEmail)
			params := siteapi.SiteWorkspacesUpdateControlGroupParams{WorkspaceID: eid(fixtures.ControlledID)}

			group, err := owner.SiteWorkspacesUpdateControlGroup(t.Context(), &tc.form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.wantEnabled, group.Enabled)
			assert.Equal(t, tc.wantShare, group.Share)
			assert.Equal(t, !tc.wantEnabled, group.StartedAt.Null)
			periods := heldPeriods(t, env, fixtures.ControlledID)
			assert.Equal(t, tc.wantPeriods, periods)
		})
	}
}

// A change that changes nothing starts no period, moves no revision and records nothing.
func TestTurningOnAControlGroupThatIsOnChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ControlledOwnerEmail)
	params := siteapi.SiteWorkspacesUpdateControlGroupParams{WorkspaceID: eid(fixtures.ControlledID)}
	form := &siteapi.SiteUpdateControlGroupInput{Enabled: siteapi.NewOptBool(true), Share: siteapi.NewOptControlGroupShare(5)}

	group, err := owner.SiteWorkspacesUpdateControlGroup(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Revision(1), group.Revision)
	startedAt := time.Time(group.StartedAt.Value).UTC()
	assert.Equal(t, env.FixturesNow().AddDate(0, 0, -5).UTC().Truncate(time.Second), startedAt.Truncate(time.Second))
	periods := heldPeriods(t, env, fixtures.ControlledID)
	assert.Equal(t, []heldPeriod{{Share: 5, Running: true}}, periods)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	assert.Empty(t, entries)
}

// An off group has no share to change and no group to draw anew, a change that turns the group off and
// resets it contradicts itself, and the group is an Admin's to change.
func TestTheControlGroupRefusesWhatItCannotDo(t *testing.T) {
	off, running := []heldPeriod{{Share: 5}}, []heldPeriod{{Share: 5, Running: true}}
	for name, tc := range map[string]struct {
		email       string
		workspaceID int64
		form        siteapi.SiteUpdateControlGroupInput
		want        int
		wantPeriods []heldPeriod
	}{
		"reset of an off group":     {fixtures.OwnerJohnEmail, fixtures.AcmeID, siteapi.SiteUpdateControlGroupInput{Reset: siteapi.NewOptBool(true)}, http.StatusConflict, off},
		"new share of an off group": {fixtures.OwnerJohnEmail, fixtures.AcmeID, siteapi.SiteUpdateControlGroupInput{Share: siteapi.NewOptControlGroupShare(10)}, http.StatusConflict, off},
		"on by a Member":            {fixtures.MemberMaryEmail, fixtures.AcmeID, siteapi.SiteUpdateControlGroupInput{Enabled: siteapi.NewOptBool(true)}, http.StatusForbidden, off},
		"off and reset": {
			fixtures.ControlledOwnerEmail, fixtures.ControlledID,
			siteapi.SiteUpdateControlGroupInput{Enabled: siteapi.NewOptBool(false), Reset: siteapi.NewOptBool(true)}, http.StatusBadRequest, running,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			actor := env.SiteActor(t, tc.email)
			params := siteapi.SiteWorkspacesUpdateControlGroupParams{WorkspaceID: eid(tc.workspaceID)}

			_, err := actor.SiteWorkspacesUpdateControlGroup(t.Context(), &tc.form, params)

			testhelper.SiteRefusal(t, err, tc.want)
			periods := heldPeriods(t, env, tc.workspaceID)
			assert.Equal(t, tc.wantPeriods, periods)
		})
	}
}
