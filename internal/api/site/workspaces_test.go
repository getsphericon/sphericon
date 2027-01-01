package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

func TestSiteWorkspacesUpdateRenames(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	updated, err := c.SiteWorkspacesUpdate(ctx,
		&siteapi.SiteUpdateWorkspaceInput{Name: "Acme Inc"},
		siteapi.SiteWorkspacesUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	assert.Equal(t, "Acme Inc", updated.Workspace.Name)
	assert.Equal(t, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), updated.Workspace.ID, "the Workspace id is immutable")

	// The change is reflected in the list.
	list, err := c.SiteWorkspacesList(ctx)
	require.NoError(t, err)
	ids := listedWorkspaceIDs(list)
	require.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}, ids)
	assert.Equal(t, "Acme Inc", list[0].Name)
}

// fixtureHoldKeys are the keys of Acme's three fixture holds, in the list's order.
var fixtureHoldKeys = []string{fixtures.HoldAcmeLapsedKey, fixtures.HoldAcmeSecondLapsedKey, fixtures.HoldAcmeThirdLapsedKey}

// holdKeys are the keys of a Workspace's listed Staff holds, in order.
func holdKeys(holds []siteapi.SiteWorkspaceHold) []string {
	return lo.Map(holds, func(h siteapi.SiteWorkspaceHold, _ int) string { return h.Key })
}

// listedWorkspaceIDs are the ids of a Workspace list, in order.
func listedWorkspaceIDs(list []siteapi.SiteWorkspaceResource) []siteapi.EntityID {
	return lo.Map(list, func(w siteapi.SiteWorkspaceResource, _ int) siteapi.EntityID { return w.ID })
}

// A single-Workspace response lists the active Staff holds like the list does.
func TestSiteWorkspacesUpdateResponseListsActiveStaffHolds(t *testing.T) {
	env, _ := testhelper.SetupInStaffHoldWindow(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	updated, err := c.SiteWorkspacesUpdate(ctx,
		&siteapi.SiteUpdateWorkspaceInput{Name: "Acme Inc"},
		siteapi.SiteWorkspacesUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	keys := holdKeys(updated.Workspace.Holds)
	assert.Equal(t, fixtureHoldKeys, keys)
}

func TestSiteWorkspacesUpdateNotOwned(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteWorkspacesUpdate(t.Context(),
		&siteapi.SiteUpdateWorkspaceInput{Name: "Hijacked"},
		siteapi.SiteWorkspacesUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](999999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteWorkspacesUpdateRejectsBlankName(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteWorkspacesUpdate(t.Context(),
		&siteapi.SiteUpdateWorkspaceInput{Name: "   "},
		siteapi.SiteWorkspacesUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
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
	require.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}, ids)
	_, suspended := list[0].SuspendedAt.Get()
	assert.False(t, suspended, "a workspace that can send carries no suspension")

	// test writes: the suspension is the transition under test: the list must expose it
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

// A Workspace that has no Send cap and no Two-factor requirement answers those
// fields as null or absent, never as a zero value (ADR 0197), and an Owner's resource carries the
// Instance's values (ADR 0239).
func TestSiteWorkspacesListCarriesNullForWhatTheWorkspaceLacks(t *testing.T) {
	env := testhelper.Setup(t)
	list, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	require.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}, listedWorkspaceIDs(list))
	w := list[0]

	assert.True(t, w.SendCap.Null, "no Send cap applies")
	assert.True(t, w.SecondFactorGraceEndsAt.Null, "no requirement gives no grace")
	assert.True(t, w.SecondFactorRequirementGraceEndsAt.Null)
	assert.True(t, w.SupportEmail.Null, "a Workspace that can send needs no appeal address")
	assert.Equal(t, siteapi.SiteMembershipRoleOwner, w.Role)
	assert.NotEmpty(t, w.McpURL)
}

// The code samples and the tracker snippet are built on the API's and the tracker's own hosts when the
// instance has them (SPHERICON_API_URL, SPHERICON_TRACKER_URL) and on the app origin otherwise.
func TestSiteWorkspacesListExposesInstallationOrigins(t *testing.T) {
	const apiURL = "https://api.sphericon.example"
	const trackerURL = "https://t.sphericon.example"
	const formURL = "https://forms.sphericon.example"
	ctx := t.Context()

	env := testhelper.Setup(t)
	list, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspacesList(ctx)
	require.NoError(t, err)
	ids := listedWorkspaceIDs(list)
	require.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}, ids)
	assert.Equal(t, env.AppURL+"/api", list[0].APIURL)
	assert.Equal(t, env.AppURL, list[0].TrackerURL)
	assert.Equal(t, env.AppURL, list[0].FormURL)

	split := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) {
		c.APIURL = apiURL
		c.TrackerURL = trackerURL
		c.FormURL = formURL
	}))
	list, err = split.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspacesList(ctx)
	require.NoError(t, err)
	ids = listedWorkspaceIDs(list)
	require.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}, ids)
	assert.Equal(t, apiURL, list[0].APIURL)
	assert.Equal(t, trackerURL, list[0].TrackerURL)
	assert.Equal(t, formURL, list[0].FormURL)
}

// Every member sees the Staff holds on their Workspace (ADR 0009), told apart from a
// suspension: the resource lists the active holds with the setter's message as given, a
// lapsed hold is not listed, and an unaffected Workspace lists none.
func TestSiteWorkspacesListExposesActiveStaffHolds(t *testing.T) {
	env, _ := testhelper.SetupInStaffHoldWindow(t)
	const message = "Sending is paused for now."

	for _, email := range []string{fixtures.OwnerJohnEmail, fixtures.MemberMaryEmail} {
		acme := workspaceOf(t, env.SiteActor(t, email), testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
		keys := holdKeys(acme.Holds)
		require.Equal(t, fixtureHoldKeys, keys, "only the Acme holds are listed")
		assert.Equal(t, "review", acme.Holds[0].ReasonCode)
		assert.Equal(t, message, acme.Holds[0].Message)
		assert.False(t, time.Time(acme.Holds[0].Since).IsZero())
		_, suspended := acme.SuspendedAt.Get()
		assert.False(t, suspended, "a hold is not a suspension")
	}
}

func TestSiteWorkspacesListShowsNoHoldsForAnUnaffectedWorkspace(t *testing.T) {
	// Acme, Globex and others have holds active inside the window; Umbrella has none.
	env, _ := testhelper.SetupInStaffHoldWindow(t)
	rita := workspaceOf(t, env.SiteActor(t, fixtures.UmbrellaOwnerRitaEmail), testhelper.EID[siteapi.EntityID](fixtures.UmbrellaID))
	assert.Empty(t, rita.Holds, "another Workspace's holds do not leak")
}

// Holds are honoured only with the `staff` license, on the send path and in what a
// Workspace is shown alike: an unlicensed instance lists none.
func TestSiteWorkspacesListShowsNoHoldsWithoutTheStaffLicense(t *testing.T) {
	env, _ := testhelper.SetupInStaffHoldWindow(t, testhelper.WithoutLicense())
	acme := workspaceOf(t, env.SiteActor(t, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	assert.Empty(t, acme.Holds)
}

func TestSiteWorkspacesListCarriesTheWorkspaceId(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	list, err := c.SiteWorkspacesList(t.Context())
	require.NoError(t, err)

	ids := listedWorkspaceIDs(list)
	assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}, ids)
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
	assert.NotEqual(t, fixtures.AcmeID, created.ID)

	list, err := c.SiteWorkspacesList(ctx)
	require.NoError(t, err)
	ids := listedWorkspaceIDs(list)
	assert.ElementsMatch(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.AcmeID), created.ID}, ids)

	entries := env.AuditEntries(t, testhelper.Key(created.ID), auditaction.WorkspaceCreate)
	targets := auditTargetIDs(entries)
	require.Equal(t, []string{string(created.ID)}, targets, "creation is an Audit entry of the new Workspace")
	assert.Equal(t, "Second Brand", entries[0].TargetName)
}

// A new Workspace sends marketing email only to verified addresses until an Owner decides otherwise (ADR 0428).
func TestSiteWorkspacesCreateStartsWithTheVerifiedAddressRuleOn(t *testing.T) {
	env := testhelper.Setup(t)

	created, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: "Second Brand"})

	require.NoError(t, err)
	workspace := env.Unscoped.Workspace.GetX(t.Context(), testhelper.Key(created.ID))
	assert.True(t, workspace.RequireVerifiedAddress)
}

func TestSiteWorkspacesCreateAllowsTwoWorkspacesWithOneName(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	ids := make([]siteapi.EntityID, 0, 2)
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
	assert.Equal(t, siteapi.SiteErrorCodeEmailVerificationRequired, refused.Code.Value)
}

func TestSiteWorkspacesCreateRejectsBlankName(t *testing.T) {
	env := testhelper.Setup(t)
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: " "})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestSiteWorkspacesUpdateIsForOwnerAndAdminOnly(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	params := siteapi.SiteWorkspacesUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID)}

	for _, email := range []string{fixtures.InitechOwnerOlgaEmail, fixtures.InitechAdminAdaEmail} {
		renamed, err := env.SiteActor(t, email).SiteWorkspacesUpdate(ctx, &siteapi.SiteUpdateWorkspaceInput{Name: siteapi.Name("Initech " + email)}, params)
		require.NoError(t, err)
		assert.Equal(t, testhelper.EID[siteapi.EntityID](fixtures.InitechID), renamed.Workspace.ID)
	}

	_, err := env.SiteActor(t, fixtures.InitechMemberMaxEmail).SiteWorkspacesUpdate(ctx, &siteapi.SiteUpdateWorkspaceInput{Name: "Mine now"}, params)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	initech := workspaceOf(t, env.SiteActor(t, fixtures.InitechMemberMaxEmail), testhelper.EID[siteapi.EntityID](fixtures.InitechID))
	assert.Equal(t, "Initech "+fixtures.InitechAdminAdaEmail, initech.Name)
}
