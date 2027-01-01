package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// leavingWorkspacesOf is the Workspaces the User is still a member of.
func leavingWorkspacesOf(t *testing.T, env *testhelper.TestEnv, userID int64) []int64 {
	t.Helper()
	left, err := env.Unscoped.Membership.Query().Where(membership.UserID(userID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(left, func(m *ent.Membership, _ int) int64 { return m.WorkspaceID })
}

// leavingMembershipsIn is the ids of the Workspace's Memberships.
func leavingMembershipsIn(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []int64 {
	t.Helper()
	ids, err := env.Unscoped.Membership.Query().Where(membership.WorkspaceID(workspaceID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

func TestSiteWorkspacesDeleteMembershipLeavesTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		email       string
		userID      int64
		workspaceID int64
		left        []int64
	}{
		"as a member":   {fixtures.MemberMaryEmail, fixtures.MemberMaryID, fixtures.AcmeID, []int64{fixtures.GlobexID}},
		"as an admin":   {fixtures.AdminAliceEmail, fixtures.AdminAliceID, fixtures.AcmeID, []int64{}},
		"as a co-owner": {fixtures.InitechCoOwnerOwenEmail, fixtures.InitechCoOwnerOwenID, fixtures.InitechID, []int64{}},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)
			params := siteapi.SiteWorkspacesDeleteMembershipParams{WorkspaceID: eid(tc.workspaceID)}

			err := actor.SiteWorkspacesDeleteMembership(t.Context(), params)

			require.NoError(t, err)
			left := leavingWorkspacesOf(t, env, tc.userID)
			assert.ElementsMatch(t, tc.left, left)
		})
	}
}

func TestLeavingIsAuditedWithTheUserAsActor(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteWorkspacesDeleteMembershipParams{WorkspaceID: eid(fixtures.AcmeID)}

	err := mary.SiteWorkspacesDeleteMembership(t.Context(), params)

	require.NoError(t, err)
	entries := env.AuditEntries(t, fixtures.AcmeID, auditaction.MembershipDelete)
	targets := auditTargetIDs(entries)
	require.Equal(t, []string{testhelper.ID(fixtures.AcmeMemberMembershipID)}, targets)
	assert.Equal(t, events.ActorUser, entries[0].Actor.Kind)
	assert.Equal(t, fixtures.MemberMaryName, entries[0].Actor.Name)
}

func TestSiteWorkspacesDeleteMembershipOfTheOnlyOwnerIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesDeleteMembershipParams{WorkspaceID: eid(fixtures.AcmeID)}

	err := john.SiteWorkspacesDeleteMembership(t.Context(), params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, refused.Fields["workspace"], "another member an owner")
	left := leavingWorkspacesOf(t, env, fixtures.OwnerJohnID)
	assert.Equal(t, []int64{fixtures.AcmeID}, left)
}

func TestSiteWorkspacesDeleteMembershipOfAForeignWorkspaceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesDeleteMembershipParams{WorkspaceID: eid(fixtures.GlobexID)}
	before := leavingMembershipsIn(t, env, fixtures.GlobexID)

	err := john.SiteWorkspacesDeleteMembership(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	johns := leavingWorkspacesOf(t, env, fixtures.OwnerJohnID)
	assert.Equal(t, []int64{fixtures.AcmeID}, johns)
	globex := leavingMembershipsIn(t, env, fixtures.GlobexID)
	assert.ElementsMatch(t, before, globex)
}
