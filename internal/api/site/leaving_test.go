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

func workspaceIDs(t *testing.T, c *siteapi.Client) []siteapi.EntityID {
	t.Helper()
	list, err := c.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	return lo.Map(list, func(w siteapi.SiteWorkspaceResource, _ int) siteapi.EntityID { return w.ID })
}

func TestLeavingAsMemberRemovesTheWorkspaceFromTheirList(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	err := mary.SiteWorkspacesDeleteMembership(t.Context(), siteapi.SiteWorkspacesDeleteMembershipParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	workspaces := workspaceIDs(t, mary)
	assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.GlobexID)}, workspaces)
}

func TestLeavingAsAdminRemovesTheMembershipFromTheMembersList(t *testing.T) {
	env := testhelper.Setup(t)
	alice := env.SiteActor(t, fixtures.AdminAliceEmail)

	err := alice.SiteWorkspacesDeleteMembership(t.Context(), siteapi.SiteWorkspacesDeleteMembershipParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	items, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteMembershipsList(t.Context(), siteapi.SiteMembershipsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	emails := lo.Map(items, func(m siteapi.SiteMembershipResource, _ int) siteapi.EmailAddress { return m.Email })
	assert.NotContains(t, emails, siteapi.EmailAddress(fixtures.AdminAliceEmail))
}

func TestLeavingAsACoOwnerKeepsTheOtherOwner(t *testing.T) {
	env := testhelper.Setup(t)
	owen := env.SiteActor(t, fixtures.InitechCoOwnerOwenEmail)

	err := owen.SiteWorkspacesDeleteMembership(t.Context(), siteapi.SiteWorkspacesDeleteMembershipParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID)})
	require.NoError(t, err)

	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	workspaces := workspaceIDs(t, olga)
	assert.Contains(t, workspaces, testhelper.EID[siteapi.EntityID](fixtures.InitechID))
}

func TestLeavingAsTheOnlyOwnerIsRefusedAndNothingIsRemoved(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	err := john.SiteWorkspacesDeleteMembership(t.Context(), siteapi.SiteWorkspacesDeleteMembershipParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, map[string]string(refused.Fields)["workspace"], "another member an owner")

	workspaces := workspaceIDs(t, john)
	assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}, workspaces)
}

func TestLeavingAWorkspaceTheUserDoesNotBelongToIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	err := john.SiteWorkspacesDeleteMembership(t.Context(), siteapi.SiteWorkspacesDeleteMembershipParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestLeavingIsAuditedWithTheUserAsActor(t *testing.T) {
	env := testhelper.Setup(t)
	err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteWorkspacesDeleteMembership(t.Context(), siteapi.SiteWorkspacesDeleteMembershipParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)

	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), events.ActionMembershipDelete)
	targets := auditTargetIDs(got)
	require.Equal(t, []string{testhelper.ID(fixtures.AcmeMemberMembershipID)}, targets)
	assert.Equal(t, siteapi.AuditActorKindUser, got[0].Actor.Kind)
	assert.Equal(t, fixtures.MemberMaryName, got[0].Actor.Name.Value)
}
