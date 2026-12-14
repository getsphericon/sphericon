package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/user"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

func acceptInvitation(t *testing.T, c *siteapi.Client, token string, in *siteapi.SiteAcceptInvitationInput) error {
	t.Helper()
	// test writes: accepting the invitation is the operation under test: every caller asserts the membership, the account setup or the refusal it answers
	return c.SitePublicInvitationsAccept(t.Context(), in, siteapi.SitePublicInvitationsAcceptParams{Token: token})
}

func isMemberOfAcme(t *testing.T, env *testhelper.TestEnv, email string) bool {
	t.Helper()
	u, err := env.DB.User.Query().Where(user.Email(emailaddress.Address(email))).Only(t.Context())
	require.NoError(t, err)
	ok, err := env.Unscoped.Membership.Query().
		Where(membership.UserID(u.ID), membership.WorkspaceID(fixtures.AcmeID)).Exist(t.Context())
	require.NoError(t, err)
	return ok
}

func TestAnInvitationForAVerifiedUserNeedsTheirSession(t *testing.T) {
	env := testhelper.Setup(t)
	token := fixtures.InvitationAcmeOscarToken

	err := acceptInvitation(t, env.SiteAnonymous(t), token, &siteapi.SiteAcceptInvitationInput{})
	testhelper.SiteRefusal(t, err, http.StatusUnauthorized)
	oscarMember := isMemberOfAcme(t, env, fixtures.OutsiderOscarEmail)
	assert.False(t, oscarMember)
}

func TestAnInvitationForAVerifiedUserRefusesAnotherUsersSession(t *testing.T) {
	env := testhelper.Setup(t)
	token := fixtures.InvitationAcmeOscarToken

	err := acceptInvitation(t, env.SiteActor(t, fixtures.OwnerJaneEmail), token, &siteapi.SiteAcceptInvitationInput{})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	oscarMember := isMemberOfAcme(t, env, fixtures.OutsiderOscarEmail)
	assert.False(t, oscarMember)
	janeMember := isMemberOfAcme(t, env, fixtures.OwnerJaneEmail)
	assert.False(t, janeMember)
}

func TestAnInvitationForAVerifiedUserAcceptsTheirSessionAndReadsNoPassword(t *testing.T) {
	env := testhelper.Setup(t)
	token := fixtures.InvitationAcmeOscarToken
	before, err := env.DB.User.Query().Where(user.Email(fixtures.OutsiderOscarEmail)).Only(t.Context())
	require.NoError(t, err)

	err = acceptInvitation(t, env.SiteActor(t, fixtures.OutsiderOscarEmail), token, &siteapi.SiteAcceptInvitationInput{
		Name: siteapi.NewOptUserName("Hijacker"), Password: siteapi.NewOptString("another-password-1"),
	})
	require.NoError(t, err)
	oscarMember := isMemberOfAcme(t, env, fixtures.OutsiderOscarEmail)
	assert.True(t, oscarMember)

	after, err := env.DB.User.Query().Where(user.Email(fixtures.OutsiderOscarEmail)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, before.PasswordHash, after.PasswordHash)
	assert.Equal(t, before.Name, after.Name)
}

func TestAnInvitationForAnUnverifiedAddressNeedsNoSession(t *testing.T) {
	env := testhelper.Setup(t)
	token := fixtures.InvitationAcmeFreshUnverifiedToken // to FreshUnverifiedUser

	// A signed-in stranger does not get in the way of the invitee's own accept.
	err := acceptInvitation(t, env.SiteActor(t, fixtures.OwnerJaneEmail), token, &siteapi.SiteAcceptInvitationInput{
		Name: siteapi.NewOptUserName("Victim"), Password: siteapi.NewOptString("victim-password-1"),
		SignupItems: testhelper.RequiredSignupAnswers(),
	})
	require.NoError(t, err)
	member := isMemberOfAcme(t, env, fixtures.FreshUnverifiedUserEmail)
	assert.True(t, member)
}

func TestAStaleSessionDoesNotBlockAnInvitationForAnUnverifiedAddress(t *testing.T) {
	env := testhelper.Setup(t)
	token := fixtures.InvitationAcmeNewcomerToken

	err := acceptInvitation(t, env.SiteWithToken(t, "stale-garbage"), token, &siteapi.SiteAcceptInvitationInput{
		Name: siteapi.NewOptUserName("Newcomer"), Password: siteapi.NewOptString("newcomer-password-1"),
		SignupItems: testhelper.RequiredSignupAnswers(),
	})
	assert.NoError(t, err)
}
