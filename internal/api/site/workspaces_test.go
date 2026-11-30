package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/workspace"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteWorkspacesUpdateRenames(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	updated, err := c.SiteWorkspacesUpdate(ctx,
		&siteapi.SiteUpdateWorkspaceInput{Revision: siteapi.Revision(env.WorkspaceRevision(ctx, t, string(fixtures.AcmePublicID))), Name: "Acme Inc"},
		siteapi.SiteWorkspacesUpdateParams{WorkspaceId: fixtures.AcmePublicID})
	require.NoError(t, err)
	assert.Equal(t, "Acme Inc", updated.Workspace.Name)
	assert.Equal(t, siteapi.WorkspaceId(fixtures.AcmePublicID), updated.Workspace.ID, "the Workspace id is immutable")

	// The change is reflected in the list.
	list, err := c.SiteWorkspacesList(ctx)
	require.NoError(t, err)
	ids := listedWorkspaceIDs(list)
	require.Equal(t, []siteapi.WorkspaceId{fixtures.AcmePublicID}, ids)
	assert.Equal(t, "Acme Inc", list[0].Name)
}

// holdKeys are the keys of a Workspace's listed Staff holds, in order.
func holdKeys(holds []siteapi.SiteWorkspaceHold) []string {
	return lo.Map(holds, func(h siteapi.SiteWorkspaceHold, _ int) string { return h.Key })
}

// listedWorkspaceIDs are the ids of a Workspace list, in order.
func listedWorkspaceIDs(list []siteapi.SiteWorkspaceResource) []siteapi.WorkspaceId {
	return lo.Map(list, func(w siteapi.SiteWorkspaceResource, _ int) siteapi.WorkspaceId { return w.ID })
}

// A single-Workspace response lists the active Staff holds like the list does.
func TestSiteWorkspacesUpdateResponseListsActiveStaffHolds(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.ExtendHold(ctx, fixtures.AcmeID, fixtures.HoldAcmeLapsedID, time.Now().Add(time.Hour))
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	updated, err := c.SiteWorkspacesUpdate(ctx,
		&siteapi.SiteUpdateWorkspaceInput{Revision: siteapi.Revision(env.WorkspaceRevision(ctx, t, string(fixtures.AcmePublicID))), Name: "Acme Inc"},
		siteapi.SiteWorkspacesUpdateParams{WorkspaceId: fixtures.AcmePublicID})
	require.NoError(t, err)

	keys := holdKeys(updated.Workspace.Holds)
	assert.Equal(t, []string{fixtures.HoldAcmeLapsedKey}, keys)
}

func TestSiteWorkspacesUpdateNotOwned(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteWorkspacesUpdate(t.Context(),
		&siteapi.SiteUpdateWorkspaceInput{Revision: siteapi.Revision(env.WorkspaceRevision(t.Context(), t, string("NoSuchWs"))), Name: "Hijacked"},
		siteapi.SiteWorkspacesUpdateParams{WorkspaceId: "NoSuchWs"})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteWorkspacesUpdateRejectsBlankName(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteWorkspacesUpdate(t.Context(),
		&siteapi.SiteUpdateWorkspaceInput{Revision: siteapi.Revision(env.WorkspaceRevision(t.Context(), t, string(fixtures.AcmePublicID))), Name: "   "},
		siteapi.SiteWorkspacesUpdateParams{WorkspaceId: fixtures.AcmePublicID})
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
}

// The owner sees a suspension (ADR 0007): the workspace resource carries when it was
// suspended and why, so the dashboard can say so while login and reads keep working.
func TestSiteWorkspacesListExposesSuspension(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	list, err := c.SiteWorkspacesList(ctx)
	require.NoError(t, err)
	ids := listedWorkspaceIDs(list)
	require.Equal(t, []siteapi.WorkspaceId{fixtures.AcmePublicID}, ids)
	_, suspended := list[0].SuspendedAt.Get()
	assert.False(t, suspended, "a workspace that can send carries no suspension")

	_, err = testhelper.Module[*suspension.Suspender](env).Suspend(ctx, 1, suspension.SuspendInput{By: suspension.System, Reason: "complaint rate above 0.3%"})
	require.NoError(t, err)

	list, err = c.SiteWorkspacesList(ctx)
	require.NoError(t, err, "reads keep working while suspended")
	at, suspended := list[0].SuspendedAt.Get()
	require.True(t, suspended)
	assert.False(t, time.Time(at).IsZero())
	reason, _ := list[0].SuspensionReason.Get()
	assert.Equal(t, "complaint rate above 0.3%", reason)
}

// The tracker snippet is built on the tracker's own host when the instance has one
// (SPHERICON_TRACKER_URL) and on the app origin otherwise.
func TestSiteWorkspacesListExposesTrackerURL(t *testing.T) {
	const trackerURL = "https://t.sphericon.example"
	ctx := t.Context()

	env := testhelper.Setup(t)
	list, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspacesList(ctx)
	require.NoError(t, err)
	ids := listedWorkspaceIDs(list)
	require.Equal(t, []siteapi.WorkspaceId{fixtures.AcmePublicID}, ids)
	assert.Equal(t, env.AppURL, list[0].TrackerUrl, "without a tracker host the app origin serves it")

	split := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.TrackerURL = trackerURL }))
	list, err = split.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspacesList(ctx)
	require.NoError(t, err)
	ids = listedWorkspaceIDs(list)
	require.Equal(t, []siteapi.WorkspaceId{fixtures.AcmePublicID}, ids)
	assert.Equal(t, trackerURL, list[0].TrackerUrl)
}

// Every member sees the Staff holds on their Workspace (ADR 0009), told apart from a
// suspension: the resource lists the active holds with the setter's message as given, a
// lapsed hold is not listed, and an unaffected Workspace lists none.
func TestSiteWorkspacesListExposesActiveStaffHolds(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	const message = "Sending is paused for now."
	env.ExtendHold(ctx, fixtures.AcmeID, fixtures.HoldAcmeLapsedID, time.Now().Add(time.Hour))

	for _, email := range []string{fixtures.OwnerJohnEmail, fixtures.MemberMaryEmail} {
		acme := workspaceOf(t, env.SiteActor(t, email), fixtures.AcmePublicID)
		keys := holdKeys(acme.Holds)
		require.Equal(t, []string{fixtures.HoldAcmeLapsedKey}, keys, "only the Acme hold is listed")
		assert.Equal(t, "review", acme.Holds[0].ReasonCode)
		assert.Equal(t, message, acme.Holds[0].Message)
		assert.False(t, time.Time(acme.Holds[0].Since).IsZero())
		_, suspended := acme.SuspendedAt.Get()
		assert.False(t, suspended, "a hold is not a suspension")
	}
}

func TestSiteWorkspacesListShowsNoHoldsForAnUnaffectedWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := workspaceOf(t, c, fixtures.AcmePublicID)
	assert.Empty(t, acme.Holds, "only a lapsed hold exists")

	env.ExtendHold(t.Context(), fixtures.GlobexID, fixtures.HoldGlobexLapsedID, time.Now().Add(time.Hour))
	acme = workspaceOf(t, c, fixtures.AcmePublicID)
	assert.Empty(t, acme.Holds, "another Workspace's hold does not leak")
}

// Holds are honoured only with the `staff` license, on the send path and in what a
// Workspace is shown alike: an unlicensed instance lists none.
func TestSiteWorkspacesListShowsNoHoldsWithoutTheStaffLicense(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())
	env.ExtendHold(t.Context(), fixtures.AcmeID, fixtures.HoldAcmeLapsedID, time.Now().Add(time.Hour))
	acme := workspaceOf(t, env.SiteActor(t, fixtures.OwnerJohnEmail), fixtures.AcmePublicID)
	assert.Empty(t, acme.Holds)
}

func TestSiteWorkspacesListCarriesTheWorkspaceId(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	list, err := c.SiteWorkspacesList(t.Context())
	require.NoError(t, err)

	ids := listedWorkspaceIDs(list)
	assert.Equal(t, []siteapi.WorkspaceId{fixtures.AcmePublicID}, ids)
}

func TestSiteWorkspacesCreateMakesTheCallerOwner(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	created, err := c.SiteWorkspacesCreate(ctx, &siteapi.SiteCreateWorkspaceInput{Name: "  Second Brand  "})
	require.NoError(t, err)
	assert.Equal(t, "Second Brand", created.Name)
	assert.Equal(t, siteapi.SiteMembershipRoleOwner, created.Role)
	assert.NotEmpty(t, created.ID)
	assert.NotEqual(t, siteapi.WorkspaceId(fixtures.AcmePublicID), created.ID)

	list, err := c.SiteWorkspacesList(ctx)
	require.NoError(t, err)
	ids := listedWorkspaceIDs(list)
	assert.ElementsMatch(t, []siteapi.WorkspaceId{fixtures.AcmePublicID, created.ID}, ids)

	entries := entriesNamed(t, env, fixtures.OwnerJohnEmail, created.ID, events.ActionWorkspaceCreate)
	targets := auditTargetIDs(entries)
	createdRow := env.DB.Workspace.Query().Where(workspace.PublicID(string(created.ID))).OnlyX(ctx)
	require.Equal(t, []string{testhelper.ID(createdRow.ID)}, targets, "creation is an Audit entry of the new Workspace")
	name, _ := entries[0].Target.Name.Get()
	assert.Equal(t, "Second Brand", name)
}

func TestSiteWorkspacesCreateAllowsTwoWorkspacesWithOneName(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	ids := make([]siteapi.WorkspaceId, 0, 2)
	for range 2 {
		created, err := c.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: "Acme"})
		require.NoError(t, err)
		ids = append(ids, created.ID)
	}
	assert.NotEqual(t, ids[0], ids[1])
}

func TestSiteWorkspacesCreateRefusesAnUnverifiedUser(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.FreshUnverifiedUserEmail)

	_, err := c.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: "Sneaky"})
	refused := testhelper.SiteRefusal(t, err, http.StatusForbidden)
	code, _ := refused.Code.Get()
	assert.Equal(t, siteapi.ProblemCodeEmailVerificationRequired, code)
}

func TestSiteWorkspacesCreateRejectsBlankName(t *testing.T) {
	env := testhelper.Setup(t)
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: " "})
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
}

func TestSiteWorkspacesUpdateIsForOwnerAndAdminOnly(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	params := siteapi.SiteWorkspacesUpdateParams{WorkspaceId: fixtures.InitechPublicID}

	for _, email := range []string{fixtures.InitechOwnerOlgaEmail, fixtures.InitechAdminAdaEmail} {
		renamed, err := env.SiteActor(t, email).SiteWorkspacesUpdate(ctx, &siteapi.SiteUpdateWorkspaceInput{Revision: siteapi.Revision(env.WorkspaceRevision(ctx, t, string(params.WorkspaceId))), Name: siteapi.Name("Initech " + email)}, params)
		require.NoError(t, err)
		assert.Equal(t, siteapi.WorkspaceId(fixtures.InitechPublicID), renamed.Workspace.ID)
	}

	_, err := env.SiteActor(t, fixtures.InitechMemberMaxEmail).SiteWorkspacesUpdate(ctx, &siteapi.SiteUpdateWorkspaceInput{Revision: siteapi.Revision(env.WorkspaceRevision(ctx, t, string(params.WorkspaceId))), Name: "Mine now"}, params)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	initech := workspaceOf(t, env.SiteActor(t, fixtures.InitechMemberMaxEmail), fixtures.InitechPublicID)
	assert.Equal(t, "Initech "+fixtures.InitechAdminAdaEmail, initech.Name)
}
