package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	entorganization "github.com/getsphericon/sphericon/ent/organization"
	entorganizationrole "github.com/getsphericon/sphericon/ent/organizationrole"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// organizationChange is an entry of the Organization audit log: its action, who made it and what changed.
type organizationChange struct {
	action, by string
	diff       map[string]any
}

// organizationRecord is the Organization audit log of the Organization id.
func organizationRecord(t *testing.T, env *testhelper.TestEnv, id int64) []organizationChange {
	t.Helper()
	return lo.Map(env.OrganizationAuditEntries(t, id), func(e *ent.OrganizationAuditEntry, _ int) organizationChange {
		return organizationChange{e.Action, lo.FromPtr(e.ActorName), e.Diff}
	})
}

// auditedPerson is a User as an entry of the Organization audit log keeps them.
func auditedPerson(id int64, name string) map[string]any {
	return map[string]any{"id": float64(id), "name": name}
}

// organizationRoleHolders are the ids of the Users with a role in the Organization id, by role.
func organizationRoleHolders(t *testing.T, env *testhelper.TestEnv, id int64) map[orgrole.Role][]int64 {
	t.Helper()
	roles, err := env.DB.OrganizationRole.Query().
		Where(entorganizationrole.OrganizationID(id)).
		Order(ent.Asc(entorganizationrole.FieldUserID)).
		All(t.Context())
	require.NoError(t, err)
	byRole := lo.GroupBy(roles, func(r *ent.OrganizationRole) orgrole.Role { return r.Role })
	return lo.MapValues(byRole, func(held []*ent.OrganizationRole, _ orgrole.Role) []int64 {
		return lo.Map(held, func(r *ent.OrganizationRole, _ int) int64 { return r.UserID })
	})
}

func TestSiteUserGetMeListsTheOrganizationsTheUserHasARoleIn(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		email string
		want  []string
	}{
		"an Owner with a Membership":      {fixtures.OwnerJohnEmail, []string{"Acme Group owner"}},
		"an Owner with none":              {fixtures.ProviderOnlyPaxEmail, []string{"Acme Group owner"}},
		"a Billing member":                {fixtures.ProviderOnlyPiaEmail, []string{"Acme Group billing_member"}},
		"a member of its Workspace":       {fixtures.MemberMaryEmail, []string{}},
		"the last Owner of a deleted one": {fixtures.ReedFormerOwnerUmaEmail, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)

			me, err := actor.SiteUserGetMe(t.Context())

			require.NoError(t, err)
			listed := lo.Map(me.Organizations, func(o siteapi.SiteUserOrganization, _ int) string { return o.Name + " " + string(o.Role) })
			assert.Equal(t, tc.want, listed)
		})
	}
}

// Pax owns Acme's Organization and has no Membership in it.
func TestSiteOrganizationsGetAnswersItsOwner(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteOrganizationsGetParams{OrganizationID: eid(fixtures.AcmeOrganizationID)}

	for name, email := range map[string]string{
		"with a Membership": fixtures.OwnerJohnEmail,
		"without one":       fixtures.ProviderOnlyPaxEmail,
	} {
		t.Run(name, func(t *testing.T) {
			owner := env.SiteActor(t, email)

			organization, err := owner.SiteOrganizationsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, &siteapi.SiteOrganizationResource{ID: eid(fixtures.AcmeOrganizationID), Name: "Acme Group", Revision: 1}, organization)
		})
	}
}

func TestAnOrganizationOwnerWithNoMembershipListsNoWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	pax := env.SiteActor(t, fixtures.ProviderOnlyPaxEmail)

	workspaces, err := pax.SiteWorkspacesList(t.Context())

	require.NoError(t, err)
	assert.Empty(t, workspaces)
}

// One Organization opens no Workspace of it: Pax owns the one Acme is in, and Joy is a member of Mill,
// which is in the Organization of Forge.
func TestSiteWorkspacesGetNeedsAMembershipInTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		email       string
		workspaceID int64
	}{
		"an Organization Owner":                         {fixtures.ProviderOnlyPaxEmail, fixtures.AcmeID},
		"a member of another Workspace of the same one": {fixtures.TidewaterMemberJoyEmail, fixtures.TidewaterForgeID},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)
			params := siteapi.SiteWorkspacesGetParams{WorkspaceID: eid(tc.workspaceID)}

			_, err := actor.SiteWorkspacesGet(t.Context(), params)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
		})
	}
}

// withNoOrganizationOwnerRole are the people General refuses. A person with no role is told what they
// would be told of an Organization that does not exist; a Billing member knows it exists and is refused.
var withNoOrganizationOwnerRole = map[string]struct {
	email  string
	status int
}{
	"a member of a Workspace": {fixtures.MemberMaryEmail, http.StatusNotFound},
	"an Owner of a Workspace": {fixtures.InitechCoOwnerOwenEmail, http.StatusNotFound},
	"an Owner of another":     {fixtures.OwnerJaneEmail, http.StatusNotFound},
	"a Billing member of it":  {fixtures.ProviderOnlyPiaEmail, http.StatusForbidden},
}

func TestSiteOrganizationsGetRefusesWhoIsNoOwner(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteOrganizationsGetParams{OrganizationID: eid(fixtures.AcmeOrganizationID)}

	for name, tc := range withNoOrganizationOwnerRole {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)

			_, err := actor.SiteOrganizationsGet(t.Context(), params)

			testhelper.SiteRefusal(t, err, tc.status)
		})
	}
}

// The name is kept without the spaces around it, no Workspace is renamed with the Organization, and
// the change is one entry of the Organization audit log and none of a Workspace's.
func TestSiteOrganizationsUpdateRenamesTheOrganizationAlone(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationsUpdateParams{OrganizationID: eid(fixtures.TidewaterOrganizationID)}
	form := fakeOrganizationForm(gofakeit.New(1))
	form.Name = "  Tidewater Holding  "
	form.Revision = 4

	organization, err := ivy.SiteOrganizationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Tidewater Holding", organization.Name)
	assert.Equal(t, siteapi.Revision(5), organization.Revision)
	stored := env.DB.Organization.GetX(t.Context(), fixtures.TidewaterOrganizationID)
	assert.Equal(t, "Tidewater Holding", stored.Name)
	assert.Equal(t, int64(5), stored.Revision)
	names := workspaceNamesIn(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, []string{"Tidewater Mill", "Tidewater Forge", "Tidewater Kiln", "Tidewater Quarry", "Tidewater Wharf"}, names)
	record := organizationRecord(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, []organizationChange{{"organization.rename", "Ivy Calloway", map[string]any{
		entorganization.FieldName: events.Change("Tidewater Group", "Tidewater Holding"),
	}}}, record)
	workspaceEntries := env.QueuedEnvelopes(t, events.NameAuditEntry)
	assert.Empty(t, workspaceEntries)
}

func TestSiteOrganizationsUpdateWithTheSameNameRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationsUpdateParams{OrganizationID: eid(fixtures.TidewaterOrganizationID)}
	form := fakeOrganizationForm(gofakeit.New(1))
	form.Name = fixtures.TidewaterOrganizationName
	form.Revision = 4

	organization, err := ivy.SiteOrganizationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Revision(4), organization.Revision)
	record := organizationRecord(t, env, fixtures.TidewaterOrganizationID)
	assert.Empty(t, record)
}

func TestSiteOrganizationsUpdateOnAnOldRevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationsUpdateParams{OrganizationID: eid(fixtures.TidewaterOrganizationID)}
	form := fakeOrganizationForm(gofakeit.New(1))
	form.Revision = 3

	_, err := ivy.SiteOrganizationsUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	stored := env.DB.Organization.GetX(t.Context(), fixtures.TidewaterOrganizationID)
	assert.Equal(t, fixtures.TidewaterOrganizationName, stored.Name)
}

func TestSiteOrganizationsUpdateRefusesWhoIsNoOwner(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteOrganizationsUpdateParams{OrganizationID: eid(fixtures.AcmeOrganizationID)}

	for name, tc := range withNoOrganizationOwnerRole {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)
			form := fakeOrganizationForm(gofakeit.New(1))

			_, err := actor.SiteOrganizationsUpdate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, tc.status)
			stored := env.DB.Organization.GetX(t.Context(), fixtures.AcmeOrganizationID)
			assert.Equal(t, "Acme Group", stored.Name)
		})
	}
}
