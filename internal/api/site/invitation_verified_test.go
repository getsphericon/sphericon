package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/user"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/membershipsource"
)

func isMemberOfAcme(t *testing.T, env *testhelper.TestEnv, email string) bool {
	t.Helper()
	u, err := env.DB.User.Query().Where(user.Email(emailaddress.Address(email))).Only(t.Context())
	require.NoError(t, err)
	ok, err := env.Unscoped.Membership.Query().
		Where(membership.UserID(u.ID), membership.WorkspaceID(fixtures.AcmeID)).Exist(t.Context())
	require.NoError(t, err)
	return ok
}

// acmeRoleOf is the role the User of the address has in Acme.
func acmeRoleOf(t *testing.T, env *testhelper.TestEnv, email string) string {
	t.Helper()
	u, err := env.DB.User.Query().Where(user.Email(emailaddress.Address(email))).Only(t.Context())
	require.NoError(t, err)
	m, err := env.Unscoped.Membership.Query().Where(membership.UserID(u.ID), membership.WorkspaceID(fixtures.AcmeID)).Only(t.Context())
	require.NoError(t, err)
	return string(m.Role)
}

// Oscar is Verified, so only his own session accepts the Invitation to his address.
func TestSitePublicInvitationsAcceptOfAVerifiedUserNeedsTheirSession(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SitePublicInvitationsAcceptParams{Token: fixtures.InvitationAcmeOscarToken}

	for name, tc := range map[string]struct {
		client *siteapi.Client
		status int
	}{
		"with no session":        {env.SiteAnonymous(t), http.StatusUnauthorized},
		"with another's session": {env.SiteActor(t, fixtures.OwnerJaneEmail), http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			err := tc.client.SitePublicInvitationsAccept(t.Context(), &siteapi.SiteAcceptInvitationInput{}, params)

			testhelper.SiteRefusal(t, err, tc.status)
			ofOscar := activeRolesOf(t, env, fixtures.OutsiderOscarID)
			assert.NotContains(t, ofOscar, int64(fixtures.AcmeID))
			ofJane := activeRolesOf(t, env, fixtures.OwnerJaneID)
			assert.NotContains(t, ofJane, int64(fixtures.AcmeID))
		})
	}
}

// The name and the password a request carries are not read, and the Sign-up items are not asked: consent follows
// the User, whatever versions they accepted.
func TestSitePublicInvitationsAcceptOfAVerifiedUserChangesNothingOfTheirAccount(t *testing.T) {
	env := testhelper.Setup(t)
	oscar := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	params := siteapi.SitePublicInvitationsAcceptParams{Token: fixtures.InvitationAcmeOscarToken}
	form := fakeAcceptInvitationForm(gofakeit.New(1))
	form.SignupItems = nil
	before := env.DB.User.GetX(t.Context(), fixtures.OutsiderOscarID)
	answers := currentAnswers(t, env, fixtures.OutsiderOscarID)

	err := oscar.SitePublicInvitationsAccept(t.Context(), form, params)

	require.NoError(t, err)
	after := env.DB.User.GetX(t.Context(), fixtures.OutsiderOscarID)
	assert.Equal(t, before.PasswordHash, after.PasswordHash)
	assert.Equal(t, before.Name, after.Name)
	kept := currentAnswers(t, env, fixtures.OutsiderOscarID)
	assert.Equal(t, answers, kept)
}

// An Invitation raises a member and never lowers one: Oscar is new, Mary a Member, Alice an Admin and John the
// Owner. How a member got in is kept.
func TestSitePublicInvitationsAcceptNeverLowersARole(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		email, token string
		userID       int64
		role         memberrole.Role
		source       membershipsource.Source
	}{
		"of a new member, as an Admin": {fixtures.OutsiderOscarEmail, fixtures.InvitationAcmeOscarToken, fixtures.OutsiderOscarID, memberrole.Admin, membershipsource.Invitation},
		"of a Member, as an Admin":     {fixtures.MemberMaryEmail, fixtures.InvitationAcmeMaryAdminToken, fixtures.MemberMaryID, memberrole.Admin, membershipsource.Invitation},
		"of an Admin, as a Member":     {fixtures.AdminAliceEmail, fixtures.InvitationAcmeAliceMemberToken, fixtures.AdminAliceID, memberrole.Admin, membershipsource.Invitation},
		"of an Owner, as an Admin":     {fixtures.OwnerJohnEmail, fixtures.InvitationAcmeJohnAdminToken, fixtures.OwnerJohnID, memberrole.Owner, membershipsource.Creator},
	} {
		t.Run(name, func(t *testing.T) {
			invitee := env.SiteActor(t, tc.email)
			params := siteapi.SitePublicInvitationsAcceptParams{Token: tc.token}

			err := invitee.SitePublicInvitationsAccept(t.Context(), &siteapi.SiteAcceptInvitationInput{}, params)

			require.NoError(t, err)
			held, err := env.Unscoped.Membership.Query().
				Where(membership.UserID(tc.userID), membership.WorkspaceID(fixtures.AcmeID)).Only(t.Context())
			require.NoError(t, err)
			assert.Equal(t, tc.role, held.Role)
			assert.Equal(t, tc.source, held.Source)
		})
	}
}

// Whoever is signed in does not get in the way of an invitee whose address nobody verified.
func TestSitePublicInvitationsAcceptOfANewAccountReadsNoSession(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		client       *siteapi.Client
		token, email string
	}{
		"a stranger's session": {env.SiteActor(t, fixtures.OwnerJaneEmail), fixtures.InvitationAcmeFreshUnverifiedToken, fixtures.InvitationAcmeFreshUnverifiedEmail},
		"a stale session":      {env.SiteWithToken(t, "stale-garbage"), fixtures.InvitationAcmeNewcomerToken, fixtures.InvitationAcmeNewcomerEmail},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SitePublicInvitationsAcceptParams{Token: tc.token}
			form := fakeAcceptInvitationForm(gofakeit.New(1))

			err := tc.client.SitePublicInvitationsAccept(t.Context(), form, params)

			require.NoError(t, err)
			role := acmeRoleOf(t, env, tc.email)
			assert.Equal(t, "member", role)
		})
	}
}

func TestSitePublicInvitationsLookupOfAnExpiredInvitationIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicInvitationsLookupParams{Token: "inv_fixture_token_expired"}

	_, err := visitor.SitePublicInvitationsLookup(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSitePublicInvitationsAcceptOfAnExpiredInvitationIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicInvitationsAcceptParams{Token: "inv_fixture_token_expired"}
	form := fakeAcceptInvitationForm(gofakeit.New(1))

	err := visitor.SitePublicInvitationsAccept(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	exists := userExists(t, env, "expired@acme.test")
	assert.False(t, exists)
}
