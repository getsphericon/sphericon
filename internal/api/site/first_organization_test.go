package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/workspace"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// A person who verified their address and joined no Workspace names their Organization (ADR 0411). Grace and Gus are
// two: her address names a company, his is a free mailbox.

// namedWorkspace is a Workspace the User is in, and what it says of them.
type namedWorkspace struct {
	ID           int64
	Name         string
	Organization string
	Role         memberrole.Role
}

func namedWorkspacesOf(t *testing.T, env *testhelper.TestEnv, userID int64) []namedWorkspace {
	t.Helper()
	held, err := env.Unscoped.Membership.Query().Where(membership.UserID(userID)).
		WithWorkspace(func(q *ent.WorkspaceQuery) { q.WithOrganization() }).All(t.Context())
	require.NoError(t, err)
	return lo.Map(held, func(m *ent.Membership, _ int) namedWorkspace {
		ws := m.Edges.Workspace
		return namedWorkspace{ws.ID, ws.Name, ws.Edges.Organization.Name, m.Role}
	})
}

// The address offers the company's name, and a free mailbox none. How the person signed up does not matter: Wren has
// only a provider's accounts.
func TestSiteFirstOrganizationGetOffersTheNameOfTheCompany(t *testing.T) {
	for name, tc := range map[string]struct{ email, offered string }{
		"of a company's address":          {fixtures.UnnamedGraceEmail, "Northwind"},
		"of a free mailbox":               {fixtures.UnnamedGusEmail, ""},
		"of a sign-up through a provider": {fixtures.ProviderOnlyWrenEmail, "Larch"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
			person := env.SiteActor(t, tc.email)

			offer, err := person.SiteFirstOrganizationGet(t.Context())

			require.NoError(t, err)
			assert.Equal(t, &siteapi.SiteFirstOrganizationResource{Due: true, Name: tc.offered}, offer)
		})
	}
}

// The Workspace is named by the company's domain, by the Organization with a free mailbox, and never as the
// Organization itself.
func TestSiteFirstOrganizationCreateMakesTheOrganizationAndItsFirstWorkspace(t *testing.T) {
	for name, tc := range map[string]struct {
		email               string
		userID              int64
		organization, first string
	}{
		"with a company's address":      {fixtures.UnnamedGraceEmail, fixtures.UnnamedGraceID, "Northwind Traders", "northwind.com"},
		"named as the company's domain": {fixtures.UnnamedGraceEmail, fixtures.UnnamedGraceID, "northwind.com", "northwind.com workspace"},
		"with a free mailbox":           {fixtures.UnnamedGusEmail, fixtures.UnnamedGusID, "Gus's shop", "Gus's shop workspace"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
			person := env.SiteActor(t, tc.email)
			form := fakeOrganizationNameForm(gofakeit.New(1))
			form.Name = siteapi.Name(tc.organization)

			made, err := person.SiteFirstOrganizationCreate(t.Context(), form)

			require.NoError(t, err)
			workspaceID := testhelper.Key(made.WorkspaceID)
			held := namedWorkspacesOf(t, env, tc.userID)
			assert.Equal(t, []namedWorkspace{{workspaceID, tc.first, tc.organization, memberrole.Owner}}, held)
			first, err := env.Unscoped.Workspace.Query().Where(workspace.ID(workspaceID)).Only(t.Context())
			require.NoError(t, err)
			owners := ownersOf(t, env, *first.OrganizationID)
			assert.Equal(t, []int64{tc.userID}, owners)
			created := env.AuditEntries(t, workspaceID, auditaction.WorkspaceCreate)
			targets := auditTargetIDs(created)
			assert.Equal(t, []string{string(made.WorkspaceID)}, targets)
		})
	}
}

func TestSiteFirstOrganizationCreateIsRefusedWithABlankName(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	grace := env.SiteActor(t, fixtures.UnnamedGraceEmail)
	form := fakeOrganizationNameForm(gofakeit.New(1))
	form.Name = "  "

	_, err := grace.SiteFirstOrganizationCreate(t.Context(), form)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	fields := lo.Keys(refused.Fields)
	assert.Equal(t, []string{"name"}, fields)
	held := namedWorkspacesOf(t, env, fixtures.UnnamedGraceID)
	assert.Empty(t, held)
}

// A repeat makes nothing more and answers the Workspace the User made before, Lea's Larch.
func TestSiteFirstOrganizationCreateRepeatedAnswersTheWorkspaceMadeBefore(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	lea := env.SiteActor(t, fixtures.LarchOwnerLeaEmail)

	again, err := lea.SiteFirstOrganizationCreate(t.Context(), fakeOrganizationNameForm(gofakeit.New(1)))

	require.NoError(t, err)
	assert.Equal(t, &siteapi.SiteFirstWorkspaceResult{WorkspaceID: eid(fixtures.LarchID)}, again)
	held := namedWorkspacesOf(t, env, fixtures.LarchOwnerLeaID)
	assert.Equal(t, []namedWorkspace{{fixtures.LarchID, fixtures.LarchName, fixtures.LarchOrganizationName, memberrole.Owner}}, held)
}

// notAskedToName are the people who are to name nothing: one whom an Invitation brought into a Workspace, and on
// selfhosted anyone once the Instance has its Organization.
var notAskedToName = map[string]struct {
	mode   config.Mode
	email  string
	userID int64
}{
	"an invited person":                   {config.ModeSaaS, fixtures.LarchMemberNeilEmail, fixtures.LarchMemberNeilID},
	"the next person of a selfhosted one": {config.ModeSelfHosted, fixtures.UnnamedGraceEmail, fixtures.UnnamedGraceID},
}

func TestSiteFirstOrganizationGetAsksNothing(t *testing.T) {
	for name, tc := range notAskedToName {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithMode(tc.mode))
			person := env.SiteActor(t, tc.email)

			offer, err := person.SiteFirstOrganizationGet(t.Context())

			require.NoError(t, err)
			assert.Equal(t, &siteapi.SiteFirstOrganizationResource{Due: false}, offer)
		})
	}
}

func TestSiteFirstOrganizationCreateIsRefusedToWhoeverIsNotAsked(t *testing.T) {
	for name, tc := range notAskedToName {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithMode(tc.mode))
			person := env.SiteActor(t, tc.email)
			before := namedWorkspacesOf(t, env, tc.userID)

			_, err := person.SiteFirstOrganizationCreate(t.Context(), fakeOrganizationNameForm(gofakeit.New(1)))

			testhelper.SiteRefusal(t, err, http.StatusConflict)
			held := namedWorkspacesOf(t, env, tc.userID)
			assert.Equal(t, before, held)
		})
	}
}

// The first run of a selfhosted Instance has Users and no Organization yet.
func TestSiteFirstOrganizationGetOnSelfHostedAsksTheFirstUser(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithFirstRunKeeping("users.yml"))
	grace := env.SiteActor(t, fixtures.UnnamedGraceEmail)

	offer, err := grace.SiteFirstOrganizationGet(t.Context())

	require.NoError(t, err)
	assert.Equal(t, &siteapi.SiteFirstOrganizationResource{Due: true, Name: "Northwind"}, offer)
}

// The one Organization of a selfhosted Instance is owned by its first User, John in these rows, whoever names it.
func TestSiteFirstOrganizationCreateOnSelfHostedNamesTheInstancesOrganization(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithFirstRunKeeping("users.yml"))
	grace := env.SiteActor(t, fixtures.UnnamedGraceEmail)
	form := fakeOrganizationNameForm(gofakeit.New(1))
	form.Name = "Northwind Traders"

	made, err := grace.SiteFirstOrganizationCreate(t.Context(), form)

	require.NoError(t, err)
	workspaceID := testhelper.Key(made.WorkspaceID)
	held := namedWorkspacesOf(t, env, fixtures.UnnamedGraceID)
	assert.Equal(t, []namedWorkspace{{workspaceID, "northwind.com", "Northwind Traders", memberrole.Owner}}, held)
	first, err := env.Unscoped.Workspace.Query().Where(workspace.ID(workspaceID)).Only(t.Context())
	require.NoError(t, err)
	owners := ownersOf(t, env, *first.OrganizationID)
	assert.Equal(t, []int64{fixtures.OwnerJohnID}, owners)
}

// On selfhosted the next person makes a Workspace in the Instance's one Organization, Acme's here.
func TestSiteWorkspacesCreateOnSelfHostedJoinsTheInstancesOrganization(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
	grace := env.SiteActor(t, fixtures.UnnamedGraceEmail)
	form := fakeWorkspaceForm(gofakeit.New(1))

	created, err := grace.SiteWorkspacesCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteMembershipRoleOwner, created.Role)
	held := namedWorkspacesOf(t, env, fixtures.UnnamedGraceID)
	assert.Equal(t, []namedWorkspace{{testhelper.Key(created.ID), string(form.Name), fixtures.AcmeOrganizationName, memberrole.Owner}}, held)
}

func TestTheSurveyStaysDueThroughTheNaming(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	gus := env.SiteActor(t, fixtures.UnnamedGusEmail)
	due := env.User(t, fixtures.UnnamedGusID).SignupSurveyDueAt
	require.NotNil(t, due)

	_, err := gus.SiteFirstOrganizationCreate(t.Context(), fakeOrganizationNameForm(gofakeit.New(1)))

	require.NoError(t, err)
	stored := env.User(t, fixtures.UnnamedGusID)
	assert.Equal(t, due, stored.SignupSurveyDueAt)
}
