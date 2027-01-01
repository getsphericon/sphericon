package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/workspace"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

func deleteWorkspace(t *testing.T, c *siteapi.Client, id int64) *siteapi.SiteDeletedWorkspaceResource {
	t.Helper()
	// test writes: the Workspace delete is the operation under test: every caller asserts its result, its audit entry or what it leaves of the other Workspaces
	res, err := c.SiteWorkspacesDelete(t.Context(),
		siteapi.SiteWorkspacesDeleteParams{WorkspaceID: eid(id)})
	require.NoError(t, err)
	return res
}

// deletedWorkspacesIn are the ids of the Organization's Workspaces that are deleted.
func deletedWorkspacesIn(t *testing.T, env *testhelper.TestEnv, organizationID int64) []int64 {
	t.Helper()
	ids, err := env.DB.Workspace.Query().Where(workspace.OrganizationID(organizationID), workspace.DiscardedAtNotNil()).
		Order(ent.Asc(workspace.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// auditedAs are the Audit entries of action in the Workspace, each as its target and who made it.
func auditedAs(t *testing.T, env *testhelper.TestEnv, workspaceID int64, action auditaction.Action) []string {
	t.Helper()
	entries := env.AuditEntries(t, workspaceID, action)
	return lo.Map(entries, func(e *events.AuditEntry, _ int) string { return e.TargetName + " by " + e.Actor.Name })
}

// Kiln has two Owners, Abe and Ruth; in Forge Abe is the only one. The data is erased 30 days after the
// deletion, and no other Workspace is touched: Wharf was deleted before.
func TestSiteWorkspacesDeleteOpensTheDeletionWindow(t *testing.T) {
	for name, tc := range map[string]struct {
		workspaceID int64
		onlyOwner   bool
		recorded    string
	}{
		"of a Workspace with two Owners": {fixtures.TidewaterKilnID, false, "Tidewater Kiln by Abe Linden"},
		"of a Workspace with one":        {fixtures.TidewaterForgeID, true, "Tidewater Forge by Abe Linden"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
			params := siteapi.SiteWorkspacesDeleteParams{WorkspaceID: eid(tc.workspaceID)}

			deleted, err := abe.SiteWorkspacesDelete(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, eid(tc.workspaceID), deleted.ID)
			assert.Equal(t, tc.onlyOwner, deleted.OnlyOwner)
			assert.WithinDuration(t, time.Now(), time.Time(deleted.DiscardedAt), time.Minute)
			assert.Equal(t, time.Time(deleted.DiscardedAt).Add(testhelper.DeletionWindow), time.Time(deleted.EraseAt))
			gone := deletedWorkspacesIn(t, env, fixtures.TidewaterOrganizationID)
			assert.Equal(t, []int64{tc.workspaceID, fixtures.TidewaterWharfID}, gone)
			recorded := auditedAs(t, env, tc.workspaceID, auditaction.WorkspaceDelete)
			assert.Equal(t, []string{tc.recorded}, recorded)
		})
	}
}

func TestSiteWorkspacesDeleteIsForAnOwnerAlone(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteWorkspacesDeleteParams{WorkspaceID: eid(fixtures.TidewaterMillID)}

	for name, tc := range map[string]struct {
		email  string
		status int
	}{
		"an Admin":                      {fixtures.TidewaterAdminGusEmail, http.StatusForbidden},
		"a Member":                      {fixtures.TidewaterMemberJoyEmail, http.StatusForbidden},
		"a person of no such Workspace": {fixtures.OwnerJohnEmail, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)

			_, err := actor.SiteWorkspacesDelete(t.Context(), params)

			testhelper.SiteRefusal(t, err, tc.status)
			gone := deletedWorkspacesIn(t, env, fixtures.TidewaterOrganizationID)
			assert.Equal(t, []int64{fixtures.TidewaterWharfID}, gone)
		})
	}
}

// Abe owns the deleted Wharf and Gus is an Admin of it; Dan has no other Workspace than the deleted Bluth.
func TestSiteWorkspacesListLeavesADeletedWorkspaceOut(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		email string
		want  []siteapi.EntityID
	}{
		"for its Owner": {fixtures.TidewaterManagerAbeEmail, []siteapi.EntityID{
			eid(fixtures.TidewaterMillID), eid(fixtures.TidewaterForgeID), eid(fixtures.TidewaterKilnID), eid(fixtures.TidewaterQuarryID),
		}},
		"for its Admin":               {fixtures.TidewaterAdminGusEmail, []siteapi.EntityID{eid(fixtures.TidewaterMillID)}},
		"for who has no other of any": {fixtures.DeletedWorkspaceOwnerDanEmail, []siteapi.EntityID{}},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)

			list, err := actor.SiteWorkspacesList(t.Context())

			require.NoError(t, err)
			ids := listedWorkspaceIDs(list)
			assert.Equal(t, tc.want, ids)
		})
	}
}

// The paths of a deleted Workspace answer 404, for its Owner as well.
func TestAPathOfADeletedWorkspaceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteTagsListParams{WorkspaceID: eid(fixtures.TidewaterWharfID)}

	_, err := abe.SiteTagsList(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// Doomed has two Owners, and either can restore it. Razed is past its window and not erased yet.
func TestSiteWorkspaceDeletionsListAnswersAnOwnerWhatTheyMayRestore(t *testing.T) {
	type line struct {
		Name      string
		OnlyOwner bool
		Window    time.Duration
	}
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		email string
		want  []line
	}{
		"one of two Owners":                {fixtures.DoomedOwnerEmail, []line{{"Doomed", false, testhelper.DeletionWindow}}},
		"the other Owner":                  {fixtures.DoomedCoOwnerEmail, []line{{"Doomed", false, testhelper.DeletionWindow}}},
		"the only Owner":                   {fixtures.DeletedWorkspaceOwnerDanEmail, []line{{"Bluth", true, testhelper.DeletionWindow}}},
		"an Admin of a deleted Workspace":  {fixtures.TidewaterAdminGusEmail, []line{}},
		"the Owner of one past its window": {fixtures.RazedOwnerEmail, []line{}},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)

			deleted, err := actor.SiteWorkspaceDeletionsList(t.Context())

			require.NoError(t, err)
			lines := lo.Map(deleted, func(w siteapi.SiteDeletedWorkspaceResource, _ int) line {
				return line{w.Name, w.OnlyOwner, time.Time(w.EraseAt).Sub(time.Time(w.DiscardedAt))}
			})
			assert.Equal(t, tc.want, lines)
		})
	}
}

func TestSiteWorkspaceDeletionsRestoreReturnsTheWorkspaceWithItsMembers(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteWorkspaceDeletionsRestoreParams{WorkspaceID: eid(fixtures.TidewaterWharfID)}

	restored, err := abe.SiteWorkspaceDeletionsRestore(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, "Tidewater Wharf", restored.Name)
	assert.Equal(t, siteapi.SiteMembershipRoleOwner, restored.Role)
	gone := deletedWorkspacesIn(t, env, fixtures.TidewaterOrganizationID)
	assert.Empty(t, gone)
	ofGus := activeRolesOf(t, env, fixtures.TidewaterAdminGusID)
	assert.Equal(t, map[int64]memberrole.Role{fixtures.TidewaterMillID: memberrole.Admin, fixtures.TidewaterWharfID: memberrole.Admin}, ofGus)
	recorded := auditedAs(t, env, fixtures.TidewaterWharfID, auditaction.WorkspaceRestore)
	assert.Equal(t, []string{"Tidewater Wharf by Abe Linden"}, recorded)
}

func TestSiteWorkspaceDeletionsRestoreNeverLiftsASuspension(t *testing.T) {
	env := testhelper.Setup(t)
	eda := env.SiteActor(t, fixtures.MarshOwnerEdaEmail)
	params := siteapi.SiteWorkspaceDeletionsRestoreParams{WorkspaceID: eid(fixtures.MarshPressID)}

	restored, err := eda.SiteWorkspaceDeletionsRestore(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, restored.SuspendedAt.Null)
	stored := env.DB.Workspace.GetX(t.Context(), fixtures.MarshPressID)
	assert.Nil(t, stored.DiscardedAt)
	assert.NotNil(t, stored.SuspendedAt)
}

// Who is no Owner cannot tell that the deleted Workspace exists. An Owner whom the Workspace's Two-factor
// requirement withholds restores it no more than they read it: Ezra's grace is over.
func TestSiteWorkspaceDeletionsRestoreIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		email       string
		workspaceID int64
		status      int
	}{
		"to an Admin":           {fixtures.TidewaterAdminGusEmail, fixtures.TidewaterWharfID, http.StatusNotFound},
		"to a stranger":         {fixtures.OwnerJohnEmail, fixtures.TidewaterWharfID, http.StatusNotFound},
		"to a withheld Owner":   {fixtures.EgretOwnerEzraEmail, fixtures.EgretID, http.StatusForbidden},
		"past the window of it": {fixtures.RazedOwnerEmail, fixtures.RazedID, http.StatusConflict},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)
			params := siteapi.SiteWorkspaceDeletionsRestoreParams{WorkspaceID: eid(tc.workspaceID)}

			_, err := actor.SiteWorkspaceDeletionsRestore(t.Context(), params)

			testhelper.SiteRefusal(t, err, tc.status)
			kept := env.DB.Workspace.GetX(t.Context(), tc.workspaceID)
			assert.NotNil(t, kept.DiscardedAt)
		})
	}
}
