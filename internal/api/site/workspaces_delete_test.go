package site_test

import (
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

func deleteWorkspace(t *testing.T, c *siteapi.Client, id int64, name string) *siteapi.SiteDeletedWorkspaceResource {
	t.Helper()
	// test writes: the Workspace delete is the operation under test: every caller asserts its result, its audit entry or what it leaves of the other Workspaces
	res, err := c.SiteWorkspacesDelete(t.Context(), &siteapi.SiteDeleteWorkspaceInput{Name: name},
		siteapi.SiteWorkspacesDeleteParams{WorkspaceId: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)
	return res
}

// tryDeleteWorkspace is deleteWorkspace for a test that expects the refusal.
func tryDeleteWorkspace(t *testing.T, c *siteapi.Client, id int64, name string) error {
	t.Helper()
	// test writes: the Workspace delete is the operation under test: both callers assert its refusal
	_, err := c.SiteWorkspacesDelete(t.Context(), &siteapi.SiteDeleteWorkspaceInput{Name: name},
		siteapi.SiteWorkspacesDeleteParams{WorkspaceId: testhelper.EID[siteapi.EntityId](id)})
	return err
}

func TestOwnerDeletesWorkspaceByTypingItsName(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	ctx := t.Context()

	deleted := deleteWorkspace(t, c, fixtures.InitechID, "Initech")
	assert.Equal(t, testhelper.EID[siteapi.EntityId](fixtures.InitechID), deleted.ID)
	assert.False(t, deleted.OnlyOwner, "Initech has two Owners")
	assert.WithinDuration(t, time.Now(), time.Time(deleted.DiscardedAt), time.Minute)
	assert.Equal(t, time.Time(deleted.DiscardedAt).Add(testhelper.DeletionWindow), time.Time(deleted.EraseAt),
		"the data is erased 30 days after the deletion")

	list, err := c.SiteWorkspacesList(ctx)
	require.NoError(t, err)
	assert.Empty(t, list, "a deleted Workspace leaves the list")

	// The paths of the deleted Workspace answers 404, for its Owner as well.
	_, err = c.SiteTagsList(ctx, siteapi.SiteTagsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.InitechID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestDeleteWithWrongNameIsABadRequest(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)

	for _, typed := range []string{"initech", "Initech ", "", "Acme"} {
		testhelper.SiteRefusal(t, tryDeleteWorkspace(t, c, fixtures.InitechID, typed), http.StatusBadRequest, "typed %q", typed)
	}
	list, err := c.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	ids := listedWorkspaceIDs(list)
	assert.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.InitechID)}, ids, "nothing was deleted")
}

func TestOnlyAnOwnerDeletesAWorkspace(t *testing.T) {
	env := testhelper.Setup(t)

	for _, email := range []string{fixtures.InitechAdminAdaEmail, fixtures.InitechMemberMaxEmail} {
		testhelper.SiteRefusal(t, tryDeleteWorkspace(t, env.SiteActor(t, email), fixtures.InitechID, "Initech"), http.StatusForbidden, email)
	}
	// Not a member at all: the Workspace is not found.
	testhelper.SiteRefusal(t, tryDeleteWorkspace(t, env.SiteActor(t, fixtures.OwnerJohnEmail), fixtures.InitechID, "Initech"), http.StatusNotFound)
}

func TestDeletedWorkspaceIsHiddenFromEveryMemberAndListedForOwners(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	deleteWorkspace(t, owner, fixtures.InitechID, "Initech")

	for _, email := range []string{fixtures.InitechAdminAdaEmail, fixtures.InitechMemberMaxEmail, fixtures.InitechCoOwnerOwenEmail} {
		c := env.SiteActor(t, email)
		list, err := c.SiteWorkspacesList(ctx)
		require.NoError(t, err)
		assert.Empty(t, list, email)
	}

	// Only an Owner sees it under Deleted workspaces, with the erase date: the co-owner too.
	for _, email := range []string{fixtures.InitechOwnerOlgaEmail, fixtures.InitechCoOwnerOwenEmail} {
		got, err := env.SiteActor(t, email).SiteWorkspacesListDeleted(ctx)
		require.NoError(t, err)
		ids := lo.Map(got, func(w siteapi.SiteDeletedWorkspaceResource, _ int) siteapi.EntityId { return w.ID })
		require.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.InitechID)}, ids, email)
		assert.Equal(t, "Initech", got[0].Name)
		assert.Equal(t, time.Time(got[0].DiscardedAt).Add(testhelper.DeletionWindow), time.Time(got[0].EraseAt))
		assert.False(t, got[0].OnlyOwner, "Initech has two Owners, either can restore it: "+email)
	}
	for _, email := range []string{fixtures.InitechAdminAdaEmail, fixtures.InitechMemberMaxEmail, fixtures.OwnerJohnEmail} {
		got, err := env.SiteActor(t, email).SiteWorkspacesListDeleted(ctx)
		require.NoError(t, err)
		assert.Empty(t, got, email)
	}
}

func TestADeletedWorkspaceOfItsOnlyOwnerSaysSo(t *testing.T) {
	env := testhelper.Setup(t)

	got, err := env.SiteActor(t, fixtures.DeletedWorkspaceOwnerDanEmail).SiteWorkspacesListDeleted(t.Context())

	require.NoError(t, err)
	ids := lo.Map(got, func(w siteapi.SiteDeletedWorkspaceResource, _ int) siteapi.EntityId { return w.ID })
	require.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.BluthID)}, ids)
	assert.Equal(t, fixtures.BluthName, got[0].Name)
	assert.True(t, got[0].OnlyOwner)
}

func TestDeletingOneWorkspaceLeavesTheOthers(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	dora := env.SiteActor(t, fixtures.SoleOwnerDoraEmail)
	deleted := deleteWorkspace(t, dora, fixtures.AviatoID, fixtures.AviatoName)
	assert.True(t, deleted.OnlyOwner, "Aviato has one Owner")

	list, err := dora.SiteWorkspacesList(ctx)
	require.NoError(t, err)
	ids := listedWorkspaceIDs(list)
	assert.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.PiedPiperID)}, ids)
}

func TestOwnerRestoresADeletedWorkspaceWithItsMembers(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	deleteWorkspace(t, owner, fixtures.InitechID, "Initech")

	restored, err := owner.SiteWorkspacesRestore(ctx, siteapi.SiteWorkspacesRestoreParams{DeletedWorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.InitechID)})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteMembershipRoleOwner, restored.Role)

	deleted, err := owner.SiteWorkspacesListDeleted(ctx)
	require.NoError(t, err)
	assert.Empty(t, deleted)
	for _, email := range []string{fixtures.InitechOwnerOlgaEmail, fixtures.InitechAdminAdaEmail, fixtures.InitechMemberMaxEmail} {
		list, err := env.SiteActor(t, email).SiteWorkspacesList(ctx)
		require.NoError(t, err)
		ids := listedWorkspaceIDs(list)
		assert.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.InitechID)}, ids, email)
	}
}

func TestOnlyAnOwnerRestoresAndOnlyInsideTheWindow(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	deleteWorkspace(t, env.SiteActor(t, fixtures.InitechOwnerOlgaEmail), fixtures.InitechID, "Initech")
	params := siteapi.SiteWorkspacesRestoreParams{DeletedWorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.InitechID)}

	_, err := env.SiteActor(t, fixtures.InitechAdminAdaEmail).SiteWorkspacesRestore(ctx, params)
	testhelper.SiteRefusal(t, err, http.StatusNotFound, "a Member cannot tell the deleted Workspace exists")

	_, err = env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspacesRestore(ctx, params)
	testhelper.SiteRefusal(t, err, http.StatusNotFound, "a stranger cannot tell it exists")
}

// Past the window the Workspace is no longer restorable: Razed is deleted past it and not erased yet.
func TestAWorkspaceIsNotRestorablePastItsWindow(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.RazedOwnerEmail)

	_, err := owner.SiteWorkspacesRestore(ctx, siteapi.SiteWorkspacesRestoreParams{DeletedWorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.RazedID)})

	testhelper.SiteRefusal(t, err, http.StatusConflict, "a Workspace past its window is a conflict")
	deleted, err := owner.SiteWorkspacesListDeleted(ctx)
	require.NoError(t, err)
	assert.Empty(t, deleted)
}

func TestRestoreKeepsASuspensionInPlace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	sally := env.SiteActor(t, fixtures.OwnerSallyEmail) // Owner of Hooli, suspended by a Staff member
	deleteWorkspace(t, sally, fixtures.HooliID, "Hooli")

	restored, err := sally.SiteWorkspacesRestore(ctx, siteapi.SiteWorkspacesRestoreParams{DeletedWorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.HooliID)})
	require.NoError(t, err)
	_, suspended := restored.SuspendedAt.Get()
	assert.True(t, suspended, "restoring never lifts a suspension")
}

func TestDeletingTheLastWorkspaceLeavesAnEmptyList(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	deleteWorkspace(t, c, fixtures.AcmeID, "Acme")

	list, err := c.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	assert.Empty(t, list)
}

func TestDeleteAndRestoreAreAuditEntries(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	deleteWorkspace(t, c, fixtures.AcmeID, "Acme")
	_, err := c.SiteWorkspacesRestore(ctx, siteapi.SiteWorkspacesRestoreParams{DeletedWorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)

	for _, action := range []string{events.ActionWorkspaceDelete, events.ActionWorkspaceRestore} {
		got := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), action)
		targets := auditTargetIDs(got)
		require.Equal(t, []string{testhelper.ID(fixtures.AcmeID)}, targets, action)
		assert.Equal(t, siteapi.AuditActorKindUser, got[0].Actor.Kind)
		assert.Equal(t, "Acme", got[0].Target.Name.Value)
	}
}
