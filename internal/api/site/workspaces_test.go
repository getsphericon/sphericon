package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/workspace"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/membershipsource"
)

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

// The answer of a write lists the active Staff holds as the list does.
func TestSiteWorkspacesUpdateRenames(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteWorkspacesUpdateParams{WorkspaceID: eid(fixtures.TidewaterMillID)}
	form := fakeWorkspaceUpdateForm(gofakeit.New(1))
	form.Name = "  Tidewater Foundry  "

	updated, err := abe.SiteWorkspacesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.TidewaterMillID), updated.Workspace.ID)
	assert.Equal(t, "Tidewater Foundry", updated.Workspace.Name)
	assert.Equal(t, siteapi.Revision(6), updated.Workspace.Revision)
	keys := holdKeys(updated.Workspace.Holds)
	assert.Equal(t, []string{fixtures.HoldTidewaterMillKey}, keys)
	stored := env.DB.Workspace.GetX(t.Context(), fixtures.TidewaterMillID)
	assert.Equal(t, "Tidewater Foundry", stored.Name)
}

func TestSiteWorkspacesUpdateIsOpenToAnAdmin(t *testing.T) {
	env := testhelper.Setup(t)
	gus := env.SiteActor(t, fixtures.TidewaterAdminGusEmail)
	params := siteapi.SiteWorkspacesUpdateParams{WorkspaceID: eid(fixtures.TidewaterMillID)}
	form := fakeWorkspaceUpdateForm(gofakeit.New(1))
	form.Name = "Tidewater Foundry"

	updated, err := gus.SiteWorkspacesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Tidewater Foundry", updated.Workspace.Name)
	stored := env.DB.Workspace.GetX(t.Context(), fixtures.TidewaterMillID)
	assert.Equal(t, "Tidewater Foundry", stored.Name)
}

func TestSiteWorkspacesUpdateRefusesWhoDoesNotManageTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteWorkspacesUpdateParams{WorkspaceID: eid(fixtures.TidewaterMillID)}

	for name, tc := range map[string]struct {
		email  string
		status int
	}{
		"a Member":                      {fixtures.TidewaterMemberJoyEmail, http.StatusForbidden},
		"an Owner of another":           {fixtures.OwnerJohnEmail, http.StatusNotFound},
		"the Owner of its Organization": {fixtures.TidewaterOwnerIvyEmail, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)
			form := fakeWorkspaceUpdateForm(gofakeit.New(1))
			form.Timezone = siteapi.NewOptTimeZoneName("Asia/Tokyo")

			_, err := actor.SiteWorkspacesUpdate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, tc.status)
			stored := env.DB.Workspace.GetX(t.Context(), fixtures.TidewaterMillID)
			assert.Equal(t, fixtures.TidewaterMillName, stored.Name)
			assert.Nil(t, stored.Timezone)
			entries := env.AuditEntries(t, fixtures.TidewaterMillID)
			assert.Empty(t, entries)
		})
	}
}

// A Workspace that has no Send cap and no Two-factor requirement answers those fields as null or absent,
// never as a zero value (ADR 0197), and an Owner's resource carries the Instance's values (ADR 0239).
func TestSiteWorkspacesListCarriesNullForWhatTheWorkspaceLacks(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	list, err := john.SiteWorkspacesList(t.Context())

	require.NoError(t, err)
	ids := listedWorkspaceIDs(list)
	require.Equal(t, []siteapi.EntityID{eid(fixtures.AcmeID)}, ids)
	acme := list[0]
	assert.True(t, acme.SuspendedAt.Null)
	assert.True(t, acme.SendCap.Null)
	assert.True(t, acme.SecondFactorGraceEndsAt.Null)
	assert.True(t, acme.SecondFactorRequirementGraceEndsAt.Null)
	assert.True(t, acme.SupportEmail.Null, "a Workspace that can send needs no appeal address")
	assert.Equal(t, siteapi.TimeZoneName("UTC"), acme.Timezone)
	assert.Equal(t, siteapi.SiteMembershipRoleOwner, acme.Role)
	assert.NotEmpty(t, acme.McpURL)
}

// The owner sees a suspension (ADR 0007): the Workspace carries when it was suspended and why, so the
// dashboard can say so while login and reads keep working.
func TestSiteWorkspacesGetShowsASuspension(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteWorkspacesGetParams{WorkspaceID: eid(fixtures.TidewaterQuarryID)}

	quarry, err := abe.SiteWorkspacesGet(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, quarry.SuspendedAt.Null)
	assert.Equal(t, siteapi.NewNilString("complaint rate"), quarry.SuspensionReason)
}

// The code samples and the tracker snippet are built on the API's and the tracker's own hosts when the
// Instance has them (SPHERICON_API_URL, SPHERICON_TRACKER_URL) and on the app's origin otherwise.
func TestSiteWorkspacesListExposesInstallationOrigins(t *testing.T) {
	appURL := testhelper.Setup(t).AppURL

	for name, tc := range map[string]struct {
		configure             func(c *config.Config)
		api, tracker, theForm string
	}{
		"one host": {func(*config.Config) {}, applink.At(paths.API).On(origin.Origin(appURL)), appURL, appURL},
		"a host for each": {func(c *config.Config) {
			c.APIURL, c.TrackerURL, c.FormURL = "https://api.sphericon.example", "https://t.sphericon.example", "https://forms.sphericon.example"
		}, "https://api.sphericon.example", "https://t.sphericon.example", "https://forms.sphericon.example"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithConfig(tc.configure))
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)

			list, err := john.SiteWorkspacesList(t.Context())

			require.NoError(t, err)
			origins := lo.Map(list, func(w siteapi.SiteWorkspaceResource, _ int) []string {
				return []string{w.APIURL, w.TrackerURL, w.FormURL}
			})
			assert.Equal(t, [][]string{{tc.api, tc.tracker, tc.theForm}}, origins)
		})
	}
}

// Every member sees the Staff holds on their Workspace (ADR 0009), told apart from a suspension: the
// resource lists the active holds with the setter's message as given, and a lapsed hold is not listed.
func TestSiteWorkspacesGetShowsTheActiveStaffHoldsToEveryMember(t *testing.T) {
	env, _ := testhelper.SetupInStaffHoldWindow(t)
	params := siteapi.SiteWorkspacesGetParams{WorkspaceID: eid(fixtures.AcmeID)}

	for name, email := range map[string]string{"an Owner": fixtures.OwnerJohnEmail, "a Member": fixtures.MemberMaryEmail} {
		t.Run(name, func(t *testing.T) {
			viewer := env.SiteActor(t, email)

			acme, err := viewer.SiteWorkspacesGet(t.Context(), params)

			require.NoError(t, err)
			keys := holdKeys(acme.Holds)
			require.Equal(t, fixtureHoldKeys, keys)
			assert.Equal(t, "review", acme.Holds[0].ReasonCode)
			assert.Equal(t, "Sending is paused for now.", acme.Holds[0].Message)
			assert.NotZero(t, time.Time(acme.Holds[0].Since))
			assert.True(t, acme.SuspendedAt.Null)
		})
	}
}

// Acme, Globex and others have holds active inside the window; Initech has none.
func TestSiteWorkspacesGetShowsNoHoldsOfAnotherWorkspace(t *testing.T) {
	env, _ := testhelper.SetupInStaffHoldWindow(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteWorkspacesGetParams{WorkspaceID: eid(fixtures.InitechID)}

	initech, err := olga.SiteWorkspacesGet(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, initech.Holds)
}

// Holds are honoured only with the `staff` license, on the send path and in what a Workspace is shown alike.
func TestSiteWorkspacesGetShowsNoHoldsWithoutTheStaffLicense(t *testing.T) {
	env, _ := testhelper.SetupInStaffHoldWindow(t, testhelper.WithoutLicense())
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesGetParams{WorkspaceID: eid(fixtures.AcmeID)}

	acme, err := john.SiteWorkspacesGet(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, acme.Holds)
}

func TestSiteWorkspacesCreateMakesTheCallerItsOwner(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := fakeWorkspaceForm(gofakeit.New(1))
	form.Name = "  Second Brand  "

	created, err := john.SiteWorkspacesCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, "Second Brand", created.Name)
	assert.Equal(t, siteapi.SiteMembershipRoleOwner, created.Role)
	id := convert.Key(created.ID)
	roles := activeRolesOf(t, env, fixtures.OwnerJohnID)
	assert.Equal(t, map[int64]memberrole.Role{fixtures.AcmeID: memberrole.Owner, id: memberrole.Owner}, roles)
	sources := joinedBy(t, env, fixtures.OwnerJohnEmail)
	assert.Equal(t, membershipsource.Creator, sources[id])
	entries := env.AuditEntries(t, id, auditaction.WorkspaceCreate)
	targets := auditTargetIDs(entries)
	require.Equal(t, []string{string(created.ID)}, targets)
	assert.Equal(t, "Second Brand", entries[0].TargetName)
}

// A new Workspace sends marketing email only to verified addresses until an Owner decides otherwise (ADR 0428).
func TestSiteWorkspacesCreateStartsWithTheVerifiedAddressRuleOn(t *testing.T) {
	env := testhelper.Setup(t)

	created, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: "Second Brand"})

	require.NoError(t, err)
	stored := env.Unscoped.Workspace.GetX(t.Context(), testhelper.Key(created.ID))
	assert.True(t, stored.RequireVerifiedAddress)
}

func TestSiteWorkspacesCreateAllowsTwoWorkspacesWithOneName(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := fakeWorkspaceForm(gofakeit.New(1))
	form.Name = fixtures.AcmeName

	_, err := john.SiteWorkspacesCreate(t.Context(), form)

	require.NoError(t, err)
	names := workspaceNamesIn(t, env, fixtures.AcmeOrganizationID)
	assert.Equal(t, []string{"Acme", "Acme"}, names)
}

func TestSiteWorkspacesCreateRefusesAnUnverifiedUser(t *testing.T) {
	env := testhelper.Setup(t)
	fresh := env.SiteActor(t, fixtures.FreshUnverifiedUserEmail)
	form := fakeWorkspaceForm(gofakeit.New(1))

	_, err := fresh.SiteWorkspacesCreate(t.Context(), form)

	refused := testhelper.SiteRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, siteapi.SiteErrorCodeEmailVerificationRequired, refused.Code.Value)
	made, err := env.DB.Workspace.Query().Where(workspace.Name(string(form.Name))).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, made)
}
