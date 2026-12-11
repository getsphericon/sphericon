package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func workspaceIDs(t *testing.T, c *siteapi.Client) []siteapi.EntityId {
	t.Helper()
	list, err := c.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	return lo.Map(list, func(w siteapi.SiteWorkspaceResource, _ int) siteapi.EntityId { return w.ID })
}

func TestLeavingAsMemberRemovesTheWorkspaceFromTheirList(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	err := mary.SiteWorkspacesLeave(t.Context(), siteapi.SiteWorkspacesLeaveParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)

	workspaces := workspaceIDs(t, mary)
	assert.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.GlobexID)}, workspaces)
}

func TestLeavingAsAdminRemovesTheMembershipFromTheMembersList(t *testing.T) {
	env := testhelper.Setup(t)
	alice := env.SiteActor(t, fixtures.AdminAliceEmail)

	err := alice.SiteWorkspacesLeave(t.Context(), siteapi.SiteWorkspacesLeaveParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)

	items, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteMembershipsList(t.Context(), siteapi.SiteMembershipsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	emails := lo.Map(items, func(m siteapi.SiteMembershipResource, _ int) siteapi.EmailAddress { return m.Email })
	assert.NotContains(t, emails, siteapi.EmailAddress(fixtures.AdminAliceEmail))
}

func TestLeavingAsACoOwnerKeepsTheOtherOwner(t *testing.T) {
	env := testhelper.Setup(t)
	owen := env.SiteActor(t, fixtures.InitechCoOwnerOwenEmail)

	err := owen.SiteWorkspacesLeave(t.Context(), siteapi.SiteWorkspacesLeaveParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.InitechID)})
	require.NoError(t, err)

	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	workspaces := workspaceIDs(t, olga)
	assert.Contains(t, workspaces, testhelper.EID[siteapi.EntityId](fixtures.InitechID))
}

func TestLeavingAsTheOnlyOwnerIsRefusedAndNothingIsRemoved(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	err := john.SiteWorkspacesLeave(t.Context(), siteapi.SiteWorkspacesLeaveParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors)["/workspace"][0], "another member an owner")

	workspaces := workspaceIDs(t, john)
	assert.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}, workspaces)
}

func TestLeavingAWorkspaceTheUserDoesNotBelongToIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	err := john.SiteWorkspacesLeave(t.Context(), siteapi.SiteWorkspacesLeaveParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestLeavingIsAuditedWithTheUserAsActor(t *testing.T) {
	env := testhelper.Setup(t)
	err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteWorkspacesLeave(t.Context(), siteapi.SiteWorkspacesLeaveParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)

	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), events.ActionMembershipDelete)
	targets := auditTargetIDs(got)
	require.Equal(t, []string{testhelper.ID(fixtures.AcmeMemberMembershipID)}, targets)
	assert.Equal(t, siteapi.AuditActorKindUser, got[0].Actor.Kind)
	assert.Equal(t, fixtures.MemberMaryName, got[0].Actor.Name.Value)
}
