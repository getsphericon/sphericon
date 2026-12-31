package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/organization"
	entorganizationrole "github.com/getsphericon/sphericon/ent/organizationrole"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/workspace"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

func createWorkspace(t *testing.T, c *siteapi.Client, name string) *siteapi.SiteWorkspaceResource {
	t.Helper()
	// test writes: the creation is the operation under test: every caller asserts where the Workspace went
	ws, err := c.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: siteapi.Name(name)})
	require.NoError(t, err)
	return ws
}

// ownersOf are the ids of the Organization Owners of the Organization id, read from the table: no
// operation answers them yet.
func ownersOf(t *testing.T, env *testhelper.TestEnv, id int64) []int64 {
	t.Helper()
	roles, err := env.DB.OrganizationRole.Query().
		Where(entorganizationrole.OrganizationID(id), entorganizationrole.RoleEQ(orgrole.Owner)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(roles, func(r *ent.OrganizationRole, _ int) int64 { return r.UserID })
}

// placement is the Organization of each Workspace not yet erased, 0 for none.
func placement(t *testing.T, env *testhelper.TestEnv) map[int64]int64 {
	t.Helper()
	rows, err := env.DB.Workspace.Query().Where(workspace.ErasedAtIsNil()).All(t.Context())
	require.NoError(t, err)
	return lo.SliceToMap(rows, func(w *ent.Workspace) (int64, int64) { return w.ID, lo.FromPtr(w.OrganizationID) })
}

// organizationNames are the names of the Organizations that are not deleted, by id.
func organizationNames(t *testing.T, env *testhelper.TestEnv) map[int64]string {
	t.Helper()
	all, err := env.DB.Organization.Query().Where(organization.DeletedAtIsNil()).All(t.Context())
	require.NoError(t, err)
	return lo.SliceToMap(all, func(o *ent.Organization) (int64, string) { return o.ID, o.Name })
}

// unplaced are the Workspaces the release before this one made, which are in no Organization.
var unplaced = []int64{
	fixtures.FjordRopesID, fixtures.HeronLakeID, fixtures.HeronBayID, fixtures.EgretID,
	fixtures.PloverNorthID, fixtures.PloverSouthID, fixtures.CurlewOfficeID, fixtures.CurlewShopID, fixtures.ReedOrchardID,
}

func TestOnSelfHostedEveryWorkspaceJoinsTheOneOrganizationOfTheFirstUser(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithFirstRun())
	owners := testhelper.Module[*signup.OwnerCreation](env)
	// test writes: a sequence under test: the first User's Workspace makes the Organization the second's joins
	_, err := owners.CreateOwner(t.Context(), signup.CreateOwnerInput{Email: "ada@acme.com", Name: "Ada"})
	require.NoError(t, err)

	// test writes: create-owner is the operation under test
	_, err = owners.CreateOwner(t.Context(), signup.CreateOwnerInput{Email: "bob@initrode.test", Name: "Bob"})

	require.NoError(t, err)
	names := organizationNames(t, env)
	made := lo.Values(names)
	require.Equal(t, []string{"Acme"}, made)
	placed := placement(t, env)
	joined, homes := lo.Values(placed), lo.Keys(names)
	assert.Equal(t, []int64{homes[0], homes[0]}, joined)
	ada := env.DB.User.Query().Where(user.Email("ada@acme.com")).OnlyX(t.Context())
	owned := ownersOf(t, env, homes[0])
	assert.Equal(t, []int64{ada.ID}, owned)
}

// The release before this one makes a Workspace with no Organization while an Upgrade rolls out (ADR 0368):
// the list answers it without one.
func TestSiteWorkspacesListAnswersAWorkspaceWithNoOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	finn := env.SiteActor(t, fixtures.FjordOwnerFinnEmail)

	list, err := finn.SiteWorkspacesList(t.Context())

	require.NoError(t, err)
	homes := lo.SliceToMap(list, func(w siteapi.SiteWorkspaceResource) (string, string) { return w.Name, w.Organization.Value.Name })
	assert.Equal(t, map[string]string{"Fjord Nets": "Fjord Group", "Fjord Ropes": ""}, homes)
}

// Finn has an Organization already. Hana owns both Herons and Ezra the deleted Egret, so theirs are named by
// the company of their address; Gil's mailbox is a free one, so his is named by his oldest Workspace. Juno's
// is free too, and she is the second Owner of Curlew Office, whose oldest is Ilse: the Organization made for
// Juno is named by her own Workspace, not by Ilse's client.
func TestPlaceWorkspacesOnSaaSPutsThoseOfEachOldestOwnerInOneOrganization(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	module := testhelper.Module[*organizations.Module](env)

	// test writes: placing is the operation under test
	err := module.PlaceWorkspaces(t.Context())

	require.NoError(t, err)
	homes, names := placement(t, env), organizationNames(t, env)
	placed := lo.SliceToMap(unplaced, func(id int64) (int64, string) { return id, names[homes[id]] })
	assert.Equal(t, map[int64]string{
		fixtures.FjordRopesID:   "Fjord Group",
		fixtures.HeronLakeID:    "Heronlake",
		fixtures.HeronBayID:     "Heronlake",
		fixtures.EgretID:        "Egret",
		fixtures.PloverNorthID:  "Plover North",
		fixtures.PloverSouthID:  "Plover North",
		fixtures.CurlewOfficeID: "Curlew",
		fixtures.CurlewShopID:   "Juno Shop",
		fixtures.ReedOrchardID:  "Reedorchard",
	}, placed)
	assert.Equal(t, int64(fixtures.FjordOrganizationID), homes[fixtures.FjordRopesID])
	assert.Equal(t, homes[fixtures.HeronLakeID], homes[fixtures.HeronBayID])
	assert.Equal(t, homes[fixtures.PloverNorthID], homes[fixtures.PloverSouthID])
	owners := ownersOf(t, env, homes[fixtures.CurlewShopID])
	assert.Equal(t, []int64{fixtures.CurlewCoOwnerJunoID}, owners)
}

// Pip owned Reed, which is deleted, before the release that knows no Organizations made his Reed Orchard.
func TestPlaceWorkspacesPutsNoneInADeletedOrganization(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	module := testhelper.Module[*organizations.Module](env)

	// test writes: placing is the operation under test
	err := module.PlaceWorkspaces(t.Context())

	require.NoError(t, err)
	inReed := workspaceNamesIn(t, env, fixtures.ReedOrganizationID)
	assert.Equal(t, []string{"Reed Press"}, inReed)
	home := placement(t, env)[fixtures.ReedOrchardID]
	owners := ownersOf(t, env, home)
	assert.Equal(t, []int64{fixtures.ReedFormerOwnerPipID}, owners)
}

func TestPlaceWorkspacesOnSelfHostedPutsEveryOneInTheOneOrganization(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
	module := testhelper.Module[*organizations.Module](env)

	// test writes: placing is the operation under test
	err := module.PlaceWorkspaces(t.Context())

	require.NoError(t, err)
	homes := placement(t, env)
	placed := lo.Uniq(lo.Map(unplaced, func(id int64, _ int) int64 { return homes[id] }))
	assert.Equal(t, []int64{fixtures.AcmeOrganizationID}, placed)
}

// An Instance that had no Organization gets one of its first User, and a deleted Workspace is placed too.
func TestPlaceWorkspacesOnSelfHostedMakesTheOrganizationOfTheFirstUser(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
	module := testhelper.Module[*organizations.Module](env)
	// test writes: a state no row can hold: placing takes any live Organization of the Instance, so this one
	// needs an Instance with none, and the fixtures of every other test are Organizations in the same database
	err := env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		// test writes: as above, each Workspace leaves its Organization first
		return tx.Workspace.Update().ClearOrganizationID().Exec(t.Context())
	})
	require.NoError(t, err)
	// test writes: as above
	_, err = env.DB.Organization.Delete().Exec(t.Context())
	require.NoError(t, err)

	// test writes: placing is the operation under test
	err = module.PlaceWorkspaces(t.Context())

	require.NoError(t, err)
	names := organizationNames(t, env)
	made, ids := lo.Values(names), lo.Keys(names)
	require.Equal(t, []string{"Getsphericon"}, made)
	owned := ownersOf(t, env, ids[0])
	assert.Equal(t, []int64{fixtures.OwnerJohnID}, owned)
	homes := placement(t, env)
	joined := lo.Uniq(lo.Values(homes))
	assert.Equal(t, ids, joined)
	assert.Contains(t, homes, int64(fixtures.BluthID))
}

func TestPlaceWorkspacesAgainChangesNothing(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	module := testhelper.Module[*organizations.Module](env)
	// test writes: a sequence under test: the second run meets what the first one made
	err := module.PlaceWorkspaces(t.Context())
	require.NoError(t, err)
	homes, names := placement(t, env), organizationNames(t, env)

	// test writes: the second run is the operation under test
	err = module.PlaceWorkspaces(t.Context())

	require.NoError(t, err)
	homesAfter, namesAfter := placement(t, env), organizationNames(t, env)
	assert.Equal(t, homes, homesAfter)
	assert.Equal(t, names, namesAfter)
}
