package site_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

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

func emailsOf(page *siteapi.SiteOrganizationPeopleListOK) []string {
	return lo.Map(page.Items, func(p siteapi.SiteOrganizationPerson, _ int) string { return string(p.Email) })
}

// Tess is in three Workspaces of Harbor and in one of another Organization; the list is by name, or
// by the address of who has none. An expired Invitation is not pending.
func TestSiteOrganizationPeopleListAnswersEveryPersonOfItsWorkspaces(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	params := siteapi.SiteOrganizationPeopleListParams{OrganizationID: eid(fixtures.HarborOrganizationID)}

	page, err := nadia.SiteOrganizationPeopleList(t.Context(), params)

	require.NoError(t, err)
	people := lo.Map(page.Items, personOf)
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
	}, people)
	assert.Equal(t, int32(6), page.TotalItems)
}

func TestSiteOrganizationPeopleListIsSearchedByAPartOfANameOrOfAnAddress(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	for name, tc := range map[string]struct {
		search string
		want   []string
	}{
		"a part of a name in any case":          {"EVON pa", []string{"devon@harbor.test"}},
		"a surname":                             {"ledger", []string{"bo@ledger.test"}},
		"the address of a pending Invitation":   {"newhire@", []string{"newhire@harbor.test"}},
		"the domain of an address":              {"romero", []string{"tess@romero.test"}},
		"a person invited by another":           {"elsewhere", []string{}},
		"a name nobody of the Organization has": {"nobody", []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteOrganizationPeopleListParams{OrganizationID: eid(fixtures.HarborOrganizationID), Search: siteapi.NewOptString(tc.search)}

			page, err := nadia.SiteOrganizationPeopleList(t.Context(), params)

			require.NoError(t, err)
			emails := emailsOf(page)
			assert.Equal(t, tc.want, emails)
		})
	}
}

func TestSiteOrganizationPeopleListIsPaged(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	params := siteapi.SiteOrganizationPeopleListParams{
		OrganizationID: eid(fixtures.HarborOrganizationID), Page: siteapi.NewOptInt32(2), PageSize: siteapi.NewOptInt32(4),
	}

	page, err := nadia.SiteOrganizationPeopleList(t.Context(), params)

	require.NoError(t, err)
	emails := emailsOf(page)
	assert.Equal(t, []string{"tess@romero.test", "wes@harbor.test"}, emails)
	assert.Equal(t, int32(6), page.TotalItems)
	assert.Equal(t, int32(2), page.TotalPages)
}

// The person is Deactivated in Dental too, which the Reactivation in Cycles leaves as it is.
func TestSiteOrganizationPeopleReactivateReturnsThePersonToOneWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	params := siteapi.SiteOrganizationPeopleReactivateParams{
		OrganizationID: eid(fixtures.HarborOrganizationID),
		WorkspaceID:    eid(fixtures.HarborCyclesID),
		MembershipID:   eid(fixtures.HarborDevonCyclesMembershipID),
	}

	err := nadia.SiteOrganizationPeopleReactivate(t.Context(), params)

	require.NoError(t, err)
	inCycles := env.Unscoped.Membership.GetX(t.Context(), fixtures.HarborDevonCyclesMembershipID)
	assert.Nil(t, inCycles.DeactivatedAt)
	devons, err := env.Unscoped.Membership.Query().
		Where(membership.UserID(fixtures.HarborDevonID), membership.DeactivatedAtNotNil()).
		Order(ent.Asc(membership.FieldWorkspaceID)).All(t.Context())
	require.NoError(t, err)
	deactivatedIn := lo.Map(devons, func(m *ent.Membership, _ int) int64 { return m.WorkspaceID })
	assert.Equal(t, []int64{fixtures.HarborDentalID, fixtures.HarborFloristID}, deactivatedIn)
	entries := env.AuditEntries(t, fixtures.HarborCyclesID)
	recorded := lo.Map(entries, func(e *events.AuditEntry, _ int) string {
		return string(e.Action) + " " + e.TargetName + " by " + e.Actor.Name
	})
	assert.Equal(t, []string{"membership.reactivate Devon Park by Nadia Okafor"}, recorded)
	inDental := env.AuditEntries(t, fixtures.HarborDentalID)
	assert.Empty(t, inDental)
}

func TestSiteOrganizationPeopleReactivateIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	for name, tc := range map[string]struct {
		workspaceID, membershipID int64
		status                    int
	}{
		"a member with access":                {fixtures.HarborBakeryID, fixtures.HarborDevonBakeryMembershipID, http.StatusConflict},
		"a Membership of another Workspace":   {fixtures.HarborBakeryID, fixtures.HarborDevonCyclesMembershipID, http.StatusNotFound},
		"a deleted Workspace":                 {fixtures.HarborFloristID, fixtures.HarborDevonFloristMembershipID, http.StatusNotFound},
		"a Workspace of another Organization": {fixtures.AcmeID, fixtures.AcmeDomainJoinerDeactivatedMembershipID, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteOrganizationPeopleReactivateParams{
				OrganizationID: eid(fixtures.HarborOrganizationID), WorkspaceID: eid(tc.workspaceID), MembershipID: eid(tc.membershipID),
			}
			before := env.Unscoped.Membership.GetX(t.Context(), tc.membershipID)

			err := nadia.SiteOrganizationPeopleReactivate(t.Context(), params)

			testhelper.SiteRefusal(t, err, tc.status)
			after := env.Unscoped.Membership.GetX(t.Context(), tc.membershipID)
			assert.Equal(t, before.DeactivatedAt, after.DeactivatedAt)
		})
	}
}

// withNoRightToHarborsPeople are the people Harbor's list refuses. A Workspace's Owner and a member are
// told what they would be told of an Organization that does not exist, and so is another Organization's
// Owner; a Billing member knows it exists and is refused.
var withNoRightToHarborsPeople = map[string]struct {
	email  string
	status int
}{
	"an Owner of its Workspaces": {fixtures.HarborWorkspaceOwnerWesEmail, http.StatusNotFound},
	"a member":                   {fixtures.HarborDevonEmail, http.StatusNotFound},
	"an Owner of their own":      {fixtures.HarborTessEmail, http.StatusNotFound},
	"an Owner of another":        {fixtures.OwnerJohnEmail, http.StatusNotFound},
	"a Billing member of it":     {fixtures.HarborBillingBoEmail, http.StatusForbidden},
}

func TestSiteOrganizationPeopleListRefusesWhoIsNoOwner(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteOrganizationPeopleListParams{OrganizationID: eid(fixtures.HarborOrganizationID)}

	for name, tc := range withNoRightToHarborsPeople {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)

			_, err := actor.SiteOrganizationPeopleList(t.Context(), params)

			testhelper.SiteRefusal(t, err, tc.status)
		})
	}
}

func TestSiteOrganizationPeopleReactivateRefusesWhoIsNoOwner(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteOrganizationPeopleReactivateParams{
		OrganizationID: eid(fixtures.HarborOrganizationID),
		WorkspaceID:    eid(fixtures.HarborCyclesID),
		MembershipID:   eid(fixtures.HarborDevonCyclesMembershipID),
	}

	for name, tc := range withNoRightToHarborsPeople {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)

			err := actor.SiteOrganizationPeopleReactivate(t.Context(), params)

			testhelper.SiteRefusal(t, err, tc.status)
			devon := env.Unscoped.Membership.GetX(t.Context(), fixtures.HarborDevonCyclesMembershipID)
			assert.NotNil(t, devon.DeactivatedAt)
		})
	}
}
