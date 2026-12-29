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
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

func deleteWorkspace(t *testing.T, c *siteapi.Client, id int64) *siteapi.SiteDeletedWorkspaceResource {
	t.Helper()
	// test writes: the Workspace delete is the operation under test: every caller asserts its result, its audit entry or what it leaves of the other Workspaces
	res, err := c.SiteWorkspacesDelete(t.Context(),
		siteapi.SiteWorkspacesDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](id)})
	require.NoError(t, err)
	return res
}

// tryDeleteWorkspace is deleteWorkspace for a test that expects the refusal.
func tryDeleteWorkspace(t *testing.T, c *siteapi.Client, id int64) error {
	t.Helper()
	// test writes: the Workspace delete is the operation under test: both callers assert its refusal
	_, err := c.SiteWorkspacesDelete(t.Context(),
		siteapi.SiteWorkspacesDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](id)})
	return err
}

func TestOwnerDeletesWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	ctx := t.Context()

	deleted := deleteWorkspace(t, c, fixtures.InitechID)
	assert.Equal(t, testhelper.EID[siteapi.EntityID](fixtures.InitechID), deleted.ID)
	assert.False(t, deleted.OnlyOwner, "Initech has two Owners")
	assert.WithinDuration(t, time.Now(), time.Time(deleted.DiscardedAt), time.Minute)
	assert.Equal(t, time.Time(deleted.DiscardedAt).Add(testhelper.DeletionWindow), time.Time(deleted.EraseAt),
		"the data is erased 30 days after the deletion")

	list, err := c.SiteWorkspacesList(ctx)
	require.NoError(t, err)
	assert.Empty(t, list, "a deleted Workspace leaves the list")

	// The paths of the deleted Workspace answers 404, for its Owner as well.
	_, err = c.SiteTagsList(ctx, siteapi.SiteTagsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestOnlyAnOwnerDeletesAWorkspace(t *testing.T) {
	env := testhelper.Setup(t)

	for _, email := range []string{fixtures.InitechAdminAdaEmail, fixtures.InitechMemberMaxEmail} {
		testhelper.SiteRefusal(t, tryDeleteWorkspace(t, env.SiteActor(t, email), fixtures.InitechID), http.StatusForbidden, email)
	}
	// Not a member at all: the Workspace is not found.
	testhelper.SiteRefusal(t, tryDeleteWorkspace(t, env.SiteActor(t, fixtures.OwnerJohnEmail), fixtures.InitechID), http.StatusNotFound)
}

func TestDeletedWorkspaceIsHiddenFromEveryMemberAndListedForOwners(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	deleteWorkspace(t, owner, fixtures.InitechID)

	for _, email := range []string{fixtures.InitechAdminAdaEmail, fixtures.InitechMemberMaxEmail, fixtures.InitechCoOwnerOwenEmail} {
		c := env.SiteActor(t, email)
		list, err := c.SiteWorkspacesList(ctx)
		require.NoError(t, err)
		assert.Empty(t, list, email)
	}

	// Only an Owner sees it under Deleted workspaces, with the erase date: the co-owner too.
	for _, email := range []string{fixtures.InitechOwnerOlgaEmail, fixtures.InitechCoOwnerOwenEmail} {
		got, err := env.SiteActor(t, email).SiteWorkspaceDeletionsList(ctx)
		require.NoError(t, err)
		ids := lo.Map(got, func(w siteapi.SiteDeletedWorkspaceResource, _ int) siteapi.EntityID { return w.ID })
		require.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.InitechID)}, ids, email)
		assert.Equal(t, "Initech", got[0].Name)
		assert.Equal(t, time.Time(got[0].DiscardedAt).Add(testhelper.DeletionWindow), time.Time(got[0].EraseAt))
		assert.False(t, got[0].OnlyOwner, "Initech has two Owners, either can restore it: "+email)
	}
	for _, email := range []string{fixtures.InitechAdminAdaEmail, fixtures.InitechMemberMaxEmail, fixtures.OwnerJohnEmail} {
		got, err := env.SiteActor(t, email).SiteWorkspaceDeletionsList(ctx)
		require.NoError(t, err)
		assert.Empty(t, got, email)
	}
}

func TestADeletedWorkspaceOfItsOnlyOwnerSaysSo(t *testing.T) {
	env := testhelper.Setup(t)

	got, err := env.SiteActor(t, fixtures.DeletedWorkspaceOwnerDanEmail).SiteWorkspaceDeletionsList(t.Context())

	require.NoError(t, err)
	ids := lo.Map(got, func(w siteapi.SiteDeletedWorkspaceResource, _ int) siteapi.EntityID { return w.ID })
	require.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.BluthID)}, ids)
	assert.Equal(t, fixtures.BluthName, got[0].Name)
	assert.True(t, got[0].OnlyOwner)
}

func TestDeletingOneWorkspaceLeavesTheOthers(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	dora := env.SiteActor(t, fixtures.SoleOwnerDoraEmail)
	deleted := deleteWorkspace(t, dora, fixtures.AviatoID)
	assert.True(t, deleted.OnlyOwner, "Aviato has one Owner")

	list, err := dora.SiteWorkspacesList(ctx)
	require.NoError(t, err)
	ids := listedWorkspaceIDs(list)
	assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.PiedPiperID)}, ids)
}

func TestOwnerRestoresADeletedWorkspaceWithItsMembers(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	deleteWorkspace(t, owner, fixtures.InitechID)

	// The Workspace's own paths answer 404 while its restore answers.
	_, err := owner.SiteTagsList(ctx, siteapi.SiteTagsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	restored, err := owner.SiteWorkspaceDeletionsRestore(ctx, siteapi.SiteWorkspaceDeletionsRestoreParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID)})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteMembershipRoleOwner, restored.Role)

	deleted, err := owner.SiteWorkspaceDeletionsList(ctx)
	require.NoError(t, err)
	assert.Empty(t, deleted)
	for _, email := range []string{fixtures.InitechOwnerOlgaEmail, fixtures.InitechAdminAdaEmail, fixtures.InitechMemberMaxEmail} {
		list, err := env.SiteActor(t, email).SiteWorkspacesList(ctx)
		require.NoError(t, err)
		ids := listedWorkspaceIDs(list)
		assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.InitechID)}, ids, email)
	}
}

func TestOnlyAnOwnerRestoresAndOnlyInsideTheWindow(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	deleteWorkspace(t, env.SiteActor(t, fixtures.InitechOwnerOlgaEmail), fixtures.InitechID)
	params := siteapi.SiteWorkspaceDeletionsRestoreParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID)}

	_, err := env.SiteActor(t, fixtures.InitechAdminAdaEmail).SiteWorkspaceDeletionsRestore(ctx, params)
	testhelper.SiteRefusal(t, err, http.StatusNotFound, "a Member cannot tell the deleted Workspace exists")

	_, err = env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspaceDeletionsRestore(ctx, params)
	testhelper.SiteRefusal(t, err, http.StatusNotFound, "a stranger cannot tell it exists")
}

// An Owner whom the Workspace's Two-factor requirement withholds restores it no more than they read it.
func TestAWithheldOwnerDoesNotRestoreTheWorkspace(t *testing.T) {
	c := testhelper.NewClock(ritaGraceEnds.Add(-time.Hour))
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	deleteWorkspace(t, env.SiteActor(t, fixtures.UmbrellaOwnerRitaEmail), fixtures.UmbrellaID)
	c.Advance(2 * time.Hour)
	rita := env.SiteActor(t, fixtures.UmbrellaOwnerRitaEmail)

	_, err := rita.SiteWorkspaceDeletionsRestore(t.Context(), siteapi.SiteWorkspaceDeletionsRestoreParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.UmbrellaID)})

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	deleted, err := rita.SiteWorkspaceDeletionsList(t.Context())
	require.NoError(t, err)
	ids := lo.Map(deleted, func(w siteapi.SiteDeletedWorkspaceResource, _ int) siteapi.EntityID { return w.ID })
	assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.UmbrellaID)}, ids, "it stays deleted")
}

// Past the window the Workspace is no longer restorable: Razed is deleted past it and not erased yet.
func TestAWorkspaceIsNotRestorablePastItsWindow(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.RazedOwnerEmail)

	_, err := owner.SiteWorkspaceDeletionsRestore(ctx, siteapi.SiteWorkspaceDeletionsRestoreParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.RazedID)})

	testhelper.SiteRefusal(t, err, http.StatusConflict, "a Workspace past its window is a conflict")
	deleted, err := owner.SiteWorkspaceDeletionsList(ctx)
	require.NoError(t, err)
	assert.Empty(t, deleted)
}

func TestRestoreKeepsASuspensionInPlace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	sally := env.SiteActor(t, fixtures.OwnerSallyEmail) // Owner of Hooli, suspended by a Staff member
	deleteWorkspace(t, sally, fixtures.HooliID)

	restored, err := sally.SiteWorkspaceDeletionsRestore(ctx, siteapi.SiteWorkspaceDeletionsRestoreParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.HooliID)})
	require.NoError(t, err)
	_, suspended := restored.SuspendedAt.Get()
	assert.True(t, suspended, "restoring never lifts a suspension")
}

func TestDeletingTheLastWorkspaceLeavesAnEmptyList(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	deleteWorkspace(t, c, fixtures.AcmeID)

	list, err := c.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	assert.Empty(t, list)
}

func TestDeleteAndRestoreAreAuditEntries(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	deleteWorkspace(t, c, fixtures.AcmeID)
	_, err := c.SiteWorkspaceDeletionsRestore(ctx, siteapi.SiteWorkspaceDeletionsRestoreParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	for _, action := range []auditaction.Action{auditaction.WorkspaceDelete, auditaction.WorkspaceRestore} {
		got := env.AuditEntries(t, fixtures.AcmeID, action)
		targets := auditTargetIDs(got)
		require.Equal(t, []string{testhelper.ID(fixtures.AcmeID)}, targets, action)
		assert.Equal(t, events.ActorUser, got[0].Actor.Kind)
		assert.Equal(t, "Acme", got[0].TargetName)
	}
}
