package site_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

var harborOrganization = testhelper.EID[siteapi.EntityID](fixtures.HarborOrganizationID)

// person is what a row of the people list says: who, their role in the Organization, and each
// Workspace they are in or invited to.
type person struct {
	Email, Name, Role string
	Places            []string
}

// personOf reads a row as the person sees it, a Deactivated Membership, a pending Invitation and a
// deleted Workspace marked.
func personOf(p siteapi.SiteOrganizationPerson, _ int) person {
	place := func(w siteapi.SiteOrganizationPersonPlace, role string, marks ...string) string {
		if !w.DeletedAt.Null {
			marks = append(marks, "deleted")
		}
		return strings.Join(append([]string{w.Name + ": " + role}, marks...), ", ")
	}
	places := lo.Map(p.Memberships, func(m siteapi.SiteOrganizationPersonMembership, _ int) string {
		return place(m.Workspace, string(m.Role), lo.Ternary(m.DeactivatedAt.Null, nil, []string{"deactivated"})...)
	})
	places = append(places, lo.Map(p.Invitations, func(i siteapi.SiteOrganizationPersonInvitation, _ int) string {
		return place(i.Workspace, string(i.Role), "invited")
	})...)
	return person{Email: string(p.Email), Name: p.Name.Or(""), Role: string(p.OrganizationRole.Or("")), Places: places}
}

func listPeople(t *testing.T, c *siteapi.Client, params siteapi.SiteOrganizationPeopleListParams) *siteapi.SiteOrganizationPeopleListOK {
	t.Helper()
	params.OrganizationID = harborOrganization
	page, err := c.SiteOrganizationPeopleList(t.Context(), params)
	require.NoError(t, err)
	return page
}

func emailsOf(page *siteapi.SiteOrganizationPeopleListOK) []string {
	return lo.Map(page.Items, func(p siteapi.SiteOrganizationPerson, _ int) string { return string(p.Email) })
}

// Tess is in three Workspaces of Harbor and in one of another Organization; the list is by name, or
// by the address of who has none. An expired Invitation is not pending.
func TestAnOrganizationOwnerSeesEveryPersonOfItsWorkspacesInOneList(t *testing.T) {
	env := testhelper.Setup(t)

	page := listPeople(t, env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail), siteapi.SiteOrganizationPeopleListParams{})

	assert.Equal(t, []person{
		{"bo@ledger.test", "Bo Ledger", "billing_member", []string{"Harbor Dental: admin, invited"}},
		{"devon@harbor.test", "Devon Park", "", []string{
			"Harbor Bakery: member", "Harbor Cycles: admin, deactivated", "Harbor Dental: member, deactivated",
			"Harbor Florist: member, deactivated, deleted",
		}},
		{"nadia@harbor.test", "Nadia Okafor", "owner", []string{}},
		{"newhire@harbor.test", "", "", []string{"Harbor Bakery: member, invited"}},
		{"tess@romero.test", "Tess Romero", "", []string{"Harbor Bakery: member", "Harbor Cycles: admin", "Harbor Dental: owner"}},
		{"wes@harbor.test", "Wes Lindqvist", "", []string{
			"Harbor Bakery: owner", "Harbor Cycles: owner", "Harbor Dental: owner", "Harbor Florist: owner, deleted",
		}},
	}, lo.Map(page.Items, personOf))
	assert.Equal(t, int32(6), page.TotalItems)
}

func TestThePeopleListIsSearchedByAPartOfANameOrOfAnAddress(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	for search, want := range map[string][]string{
		"EVON pa":   {"devon@harbor.test"},
		"ledger":    {"bo@ledger.test"},
		"newhire@":  {"newhire@harbor.test"},
		"romero":    {"tess@romero.test"},
		"nobody":    {},
		"elsewhere": {},
	} {
		page := listPeople(t, nadia, siteapi.SiteOrganizationPeopleListParams{Search: siteapi.NewOptString(search)})

		assert.Equal(t, want, emailsOf(page), search)
	}
}

func TestThePeopleListIsPaged(t *testing.T) {
	env := testhelper.Setup(t)

	page := listPeople(t, env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail), siteapi.SiteOrganizationPeopleListParams{
		Page: siteapi.NewOptInt32(2), PageSize: siteapi.NewOptInt32(4),
	})

	assert.Equal(t, []string{"tess@romero.test", "wes@harbor.test"}, emailsOf(page))
	assert.Equal(t, int32(6), page.TotalItems)
	assert.Equal(t, int32(2), page.TotalPages)
}

// devonIn is Devon's Membership in the Workspace named, as the people list shows it.
func devonIn(t *testing.T, c *siteapi.Client, workspace string) siteapi.SiteOrganizationPersonMembership {
	t.Helper()
	page := listPeople(t, c, siteapi.SiteOrganizationPeopleListParams{Search: siteapi.NewOptString(fixtures.HarborDevonEmail)})
	devon, ok := lo.Find(page.Items, func(p siteapi.SiteOrganizationPerson) bool { return string(p.Email) == fixtures.HarborDevonEmail })
	require.True(t, ok, "Devon is in the list")
	m, ok := lo.Find(devon.Memberships, func(m siteapi.SiteOrganizationPersonMembership) bool { return m.Workspace.Name == workspace })
	require.True(t, ok, "Devon is in "+workspace)
	return m
}

func reactivateInHarbor(t *testing.T, c *siteapi.Client, workspaceID, membershipID int64) error {
	t.Helper()
	// test writes: the Reactivation is the operation under test: every caller asserts its outcome
	return c.SiteOrganizationPeopleReactivate(t.Context(), siteapi.SiteOrganizationPeopleReactivateParams{
		OrganizationID: harborOrganization,
		WorkspaceID:    testhelper.EID[siteapi.EntityID](workspaceID),
		MembershipID:   testhelper.EID[siteapi.EntityID](membershipID),
	})
}

func TestAnOrganizationOwnerReactivatesAPersonInOneWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	err := reactivateInHarbor(t, nadia, fixtures.HarborCyclesID, fixtures.HarborDevonCyclesMembershipID)

	require.NoError(t, err)
	cycles, dental := devonIn(t, nadia, "Harbor Cycles"), devonIn(t, nadia, "Harbor Dental")
	assert.True(t, cycles.DeactivatedAt.Null)
	assert.False(t, dental.DeactivatedAt.Null)
	entries := env.AuditEntries(t, fixtures.HarborCyclesID)
	recorded := lo.Map(entries, func(e *events.AuditEntry, _ int) string {
		return string(e.Action) + " " + e.TargetName + " by " + e.Actor.Name
	})
	assert.Equal(t, []string{"membership.reactivate Devon Park by Nadia Okafor"}, recorded)
	inDental := env.AuditEntries(t, fixtures.HarborDentalID)
	assert.Empty(t, inDental)
}

func TestAReactivationOfTheOrganizationIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	for name, want := range map[string]struct {
		workspaceID, membershipID int64
		status                    int
	}{
		"a member with access":                {fixtures.HarborBakeryID, fixtures.HarborDevonBakeryMembershipID, http.StatusConflict},
		"a Membership of another Workspace":   {fixtures.HarborBakeryID, fixtures.HarborDevonCyclesMembershipID, http.StatusNotFound},
		"a deleted Workspace":                 {fixtures.HarborFloristID, fixtures.HarborDevonFloristMembershipID, http.StatusNotFound},
		"a Workspace of another Organization": {fixtures.AcmeID, fixtures.AcmeDomainJoinerDeactivatedMembershipID, http.StatusNotFound},
	} {
		err := reactivateInHarbor(t, nadia, want.workspaceID, want.membershipID)

		testhelper.SiteRefusal(t, err, want.status, name)
	}
}

// A Workspace's Owner and a member are told what they would be told of an Organization that does
// not exist; a Billing member knows it exists and is refused. So is another Organization's Owner.
func TestOnlyAnOrganizationOwnerReadsThePeople(t *testing.T) {
	env := testhelper.Setup(t)

	for name, want := range map[string]struct {
		email  string
		status int
	}{
		"an Owner of its Workspaces": {fixtures.HarborWorkspaceOwnerWesEmail, http.StatusNotFound},
		"a member":                   {fixtures.HarborDevonEmail, http.StatusNotFound},
		"an Owner of their own":      {fixtures.HarborTessEmail, http.StatusNotFound},
		"an Owner of another":        {fixtures.OwnerJohnEmail, http.StatusNotFound},
		"a Billing member of it":     {fixtures.HarborBillingBoEmail, http.StatusForbidden},
	} {
		c := env.SiteActor(t, want.email)

		_, listErr := c.SiteOrganizationPeopleList(t.Context(), siteapi.SiteOrganizationPeopleListParams{OrganizationID: harborOrganization})
		reactivateErr := reactivateInHarbor(t, c, fixtures.HarborCyclesID, fixtures.HarborDevonCyclesMembershipID)

		testhelper.SiteRefusal(t, listErr, want.status, name)
		testhelper.SiteRefusal(t, reactivateErr, want.status, name)
	}
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	cycles := devonIn(t, nadia, "Harbor Cycles")
	assert.False(t, cycles.DeactivatedAt.Null)
}
