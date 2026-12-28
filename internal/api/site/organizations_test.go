package site_test

import (
	"net/http"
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
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/membershipsource"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingdecision"
)

func createWorkspace(t *testing.T, c *siteapi.Client, name string) *siteapi.SiteWorkspaceResource {
	t.Helper()
	// test writes: the creation is the operation under test: every caller asserts where the Workspace went
	ws, err := c.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: siteapi.Name(name)})
	require.NoError(t, err)
	return ws
}

// organizationsOfList are the Organization names of the caller's Workspaces, by Workspace name.
func organizationsOfList(t *testing.T, c *siteapi.Client) map[string]string {
	t.Helper()
	list, err := c.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	return lo.SliceToMap(list, func(w siteapi.SiteWorkspaceResource) (string, string) {
		return w.Name, w.Organization.Value.Name
	})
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

func TestOnSelfHostedEveryWorkspaceJoinsTheOneOrganizationOfTheFirstUser(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithFirstRun())
	owners := testhelper.Module[*signup.OwnerCreation](env)

	// test writes: create-owner makes the Instance's first two Users and their Workspaces
	_, err := owners.CreateOwner(t.Context(), signup.CreateOwnerInput{Email: "ada@acme.com", Name: "Ada"})
	require.NoError(t, err)
	// test writes: create-owner is the operation under test
	_, err = owners.CreateOwner(t.Context(), signup.CreateOwnerInput{Email: "bob@initrode.test", Name: "Bob"})
	require.NoError(t, err)

	ada, err := env.DB.User.Query().Where(user.Email("ada@acme.com")).Only(t.Context())
	require.NoError(t, err)
	all := allOrganizations(t, env)
	names := lo.Map(all, func(o *ent.Organization, _ int) string { return o.Name })
	require.Equal(t, []string{"Acme"}, names)
	placed := placement(t, env)
	joined := lo.Uniq(lo.Map(placed, func(p placedWorkspace, _ int) int64 { return p.Organization }))
	assert.Equal(t, []int64{all[0].ID}, joined)
	owned := ownersOf(t, env, all[0].ID)
	assert.Equal(t, []int64{ada.ID}, owned)
}

func TestOnSaaSAnOwnersNextWorkspaceJoinsTheirOrganizationAndAnyOtherUserGetsTheirOwn(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	createWorkspace(t, john, "Second")
	// Mary is a member of Acme and of Globex and owns neither Organization.
	// test writes: the creation is the operation under test
	own, err := mary.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: "Mary's own", OrganizationName: siteapi.NewOptName("Acme")})
	require.NoError(t, err)

	ofJohn := organizationsOfList(t, john)
	assert.Equal(t, map[string]string{"Acme": "Acme Group", "Second": "Acme Group"}, ofJohn)
	ofMary := organizationsOfList(t, mary)
	assert.Equal(t, map[string]string{"Acme": "Acme Group", "Globex": "Globex Group", "Mary's own": "Acme"}, ofMary)
	id := convert.Key(own.Organization.Value.ID)
	owners := ownersOf(t, env, id)
	assert.Equal(t, []int64{fixtures.MemberMaryID}, owners)
}

func TestTwoFirstWorkspacesMadeAtOnceOnSelfHostedLeaveOneOrganization(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.Committed())
	unplace(t, env)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	oscar := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	create := func(c *siteapi.Client, name string) func() error {
		return func() error {
			_, err := c.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: siteapi.Name(name)})
			return err
		}
	}

	errs := env.QueueBehindKey(t, postgres.OrganizationHomeKey(0),
		testhelper.Writer{Name: "john", Run: create(john, "John's")},
		testhelper.Writer{Name: "oscar", Run: create(oscar, "Oscar's")},
	)

	require.NoError(t, errs["john"])
	require.NoError(t, errs["oscar"])
	all := allOrganizations(t, env)
	homes := lo.Uniq(lo.Map(placement(t, env), func(p placedWorkspace, _ int) int64 { return p.Organization }))
	// The fixture Workspaces stay unplaced: only the two made here are in the one Organization.
	assert.Equal(t, []int64{0, all[0].ID}, homes)
	assert.Equal(t, []int64{all[0].ID}, lo.Map(all, func(o *ent.Organization, _ int) int64 { return o.ID }))
}

// inTx writes in a transaction of the bus, which the hooks of Users and Workspaces need.
func inTx(t *testing.T, env *testhelper.TestEnv, write func(tx *ent.Client) error) {
	t.Helper()
	require.NoError(t, env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error { return write(tx) }))
}

// unplace leaves the Workspaces ids, every one when none is named, as the release before this one
// wrote them: with no Organization. An Organization none is left in goes too.
func unplace(t *testing.T, env *testhelper.TestEnv, ids ...int64) {
	t.Helper()
	// test writes: the state the release before this one leaves has no operation that makes it
	update := env.DB.Workspace.Update().ClearOrganizationID()
	if len(ids) > 0 {
		update.Where(workspace.IDIn(ids...))
	}
	// test writes: the state the release before this one leaves has no operation that makes it
	require.NoError(t, update.Exec(t.Context()))
	// test writes: as above, an Organization no Workspace is left in goes too
	_, err := env.DB.Organization.Delete().Where(organization.Not(organization.HasWorkspaces())).Exec(t.Context())
	require.NoError(t, err)
}

// placedWorkspace is a Workspace with the Organization it is in, 0 for none.
type placedWorkspace struct{ Workspace, Organization int64 }

// placement is where each Workspace not yet erased is.
func placement(t *testing.T, env *testhelper.TestEnv) []placedWorkspace {
	t.Helper()
	rows, err := env.DB.Workspace.Query().Where(workspace.ErasedAtIsNil()).Order(ent.Asc(workspace.FieldID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(w *ent.Workspace, _ int) placedWorkspace {
		return placedWorkspace{w.ID, lo.FromPtr(w.OrganizationID)}
	})
}

func allOrganizations(t *testing.T, env *testhelper.TestEnv) []*ent.Organization {
	t.Helper()
	all, err := env.DB.Organization.Query().Order(ent.Asc(organization.FieldID)).All(t.Context())
	require.NoError(t, err)
	return all
}

func placeWorkspaces(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	// test writes: placing is the operation under test: every caller asserts where the Workspaces are
	require.NoError(t, testhelper.Module[*organizations.Module](env).PlaceWorkspaces(t.Context()))
}

func organizationOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64) *ent.Organization {
	t.Helper()
	org, err := env.DB.Workspace.Query().Where(workspace.ID(workspaceID)).QueryOrganization().Only(t.Context())
	require.NoError(t, err)
	return org
}

func TestPlacingOnSelfHostedPutsEveryWorkspaceInOneOrganizationOfTheFirstUser(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
	unplace(t, env)

	placeWorkspaces(t, env)

	all := allOrganizations(t, env)
	names := lo.Map(all, func(o *ent.Organization, _ int) string { return o.Name })
	require.Equal(t, []string{"Getsphericon"}, names)
	owned := ownersOf(t, env, all[0].ID)
	assert.Equal(t, []int64{fixtures.OwnerJohnID}, owned)
	deleted := organizationOf(t, env, fixtures.BluthID)
	assert.Equal(t, all[0].ID, deleted.ID, "a deleted Workspace is placed too")
	first := placement(t, env)
	homes := lo.Uniq(lo.Map(first, func(p placedWorkspace, _ int) int64 { return p.Organization }))
	assert.Equal(t, []int64{all[0].ID}, homes)

	placeWorkspaces(t, env)

	again := placement(t, env)
	assert.Equal(t, first, again)
}

func TestPlacingOnSaaSPutsTheWorkspacesOfEachOldestOwnerInOneOrganization(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	// Dora owns Pied Piper and Aviato, Dan the deleted Bluth.
	unplace(t, env, fixtures.PiedPiperID, fixtures.AviatoID, fixtures.BluthID)

	placeWorkspaces(t, env)

	piedPiper := organizationOf(t, env, fixtures.PiedPiperID)
	aviato := organizationOf(t, env, fixtures.AviatoID)
	assert.Equal(t, piedPiper.ID, aviato.ID)
	assert.Equal(t, "Piedpiper", piedPiper.Name)
	bluth := organizationOf(t, env, fixtures.BluthID)
	assert.NotEqual(t, piedPiper.ID, bluth.ID)
	assert.Equal(t, "Bluth", bluth.Name)
	first, organizationsMade := placement(t, env), allOrganizations(t, env)

	placeWorkspaces(t, env)

	again, organizationsKept := placement(t, env), allOrganizations(t, env)
	assert.Equal(t, first, again)
	assert.Equal(t, organizationNames(organizationsMade), organizationNames(organizationsKept))
}

// organizationNames are the names of the Organizations all, by id.
func organizationNames(all []*ent.Organization) map[int64]string {
	return lo.SliceToMap(all, func(o *ent.Organization) (int64, string) { return o.ID, o.Name })
}

func TestPlacingJoinsTheOrganizationAnOwnerHasAlready(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	want := organizationOf(t, env, fixtures.PiedPiperID)
	unplace(t, env, fixtures.AviatoID)

	placeWorkspaces(t, env)

	joined := organizationOf(t, env, fixtures.AviatoID)
	assert.Equal(t, want.ID, joined.ID)
}

// An Owner with an address at a free mailbox names no company: the Organization is named by the
// oldest Workspace they own.
func TestPlacingNamesAnOrganizationWithNoCompanyByTheOwnersOldestWorkspace(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	unplace(t, env, fixtures.PiedPiperID, fixtures.AviatoID)
	// test writes: no fixture Owner of two Workspaces has a free mailbox
	inTx(t, env, func(tx *ent.Client) error {
		// test writes: no fixture Owner of two Workspaces has a free mailbox
		return tx.User.UpdateOneID(fixtures.SoleOwnerDoraID).SetEmail("dora@gmail.com").Exec(t.Context())
	})

	placeWorkspaces(t, env)

	named := organizationOf(t, env, fixtures.AviatoID)
	assert.Equal(t, "Pied Piper", named.Name)
}

// Bob is the second Owner of Initech, whose oldest Owner is Olga, and the only one of his own,
// newer Workspace: the Organization made for him is named by that one, not by Olga's client.
func TestPlacingNamesAnOrganizationByTheWorkspacePlacedInIt(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	// test writes: Bob's own Workspace, newer than Initech
	shop, err := createIn(t, env.SiteActor(t, fixtures.InitechCoOwnerOwenEmail),
		siteapi.SiteCreateWorkspaceInput{Name: "Bob's shop", OrganizationName: siteapi.NewOptName("Before the step")})
	require.NoError(t, err)
	shopID := testhelper.Key(shop.ID)
	unplace(t, env, fixtures.InitechID, shopID)
	inTx(t, env, func(tx *ent.Client) error {
		// test writes: no fixture co-Owner has a free mailbox
		return tx.User.UpdateOneID(fixtures.InitechCoOwnerOwenID).SetEmail("bob@gmail.com").Exec(t.Context())
	})

	placeWorkspaces(t, env)

	named := organizationOf(t, env, shopID)
	assert.Equal(t, "Bob's shop", named.Name)
}

// The release before this one makes a Workspace with no Organization while an Upgrade rolls out:
// the list answers it without one, and the next run of the step places it.
func TestAWorkspaceTheReleaseBeforeMakesIsPlacedByTheNextRun(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	// test writes: what the release before this one writes, which names no Organization
	inTx(t, env, func(tx *ent.Client) error {
		// test writes: what the release before this one writes, which names no Organization
		old, err := tx.Workspace.Create().SetName("Rolling").SetCollectKey("omck_test_rolling").
			SetEngagementTrackingDefault(trackingdecision.Track).SetAttributionWindowDays(5).Save(t.Context())
		if err != nil {
			return err
		}
		unscoped, err := env.Bus.UnscopedIn(tx)
		if err != nil {
			return err
		}
		// test writes: the Owner of that Workspace, as that release writes it
		return unscoped.Scoped(old.ID).Membership().Create().
			SetUserID(fixtures.OwnerJohnID).SetRole(memberrole.Owner).SetSource(membershipsource.Creator).Exec(t.Context())
	})
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	before := organizationsOfList(t, john)
	assert.Equal(t, map[string]string{"Acme": "Acme Group", "Rolling": ""}, before)

	placeWorkspaces(t, env)

	after := organizationsOfList(t, john)
	assert.Equal(t, map[string]string{"Acme": "Acme Group", "Rolling": "Acme Group"}, after)
}

func TestOneOrganizationOpensNoWorkspaceOfItToAMemberOfAnother(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
	// Oscar's Workspace joins the one Organization, where Acme is.
	other := createWorkspace(t, env.SiteActor(t, fixtures.OutsiderOscarEmail), "Oscar's")
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	for name, c := range map[string]*siteapi.Client{"a member of Acme": mary, "the Organization Owner": john} {
		_, err := c.SiteWorkspacesGet(t.Context(), siteapi.SiteWorkspacesGetParams{WorkspaceID: other.ID})
		testhelper.SiteRefusal(t, err, http.StatusNotFound, name)
		_, err = c.SiteContactsList(t.Context(), siteapi.SiteContactsListParams{WorkspaceID: other.ID})
		testhelper.SiteRefusal(t, err, http.StatusNotFound, name)
		listed := organizationsOfList(t, c)
		assert.NotContains(t, listed, "Oscar's", name)
	}
}
