package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	entinvitation "github.com/getsphericon/sphericon/ent/invitation"
	entuser "github.com/getsphericon/sphericon/ent/user"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An address is one account whatever case it is typed in (emailaddress.Address): it
// is stored lower-cased, so a second Sign-up in another case finds the first one instead of making
// a second account that sign-in could never reach.
func TestAnAddressInAnotherCaseIsTheSameAccount(t *testing.T) {
	env := gateOff(t)

	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: "Grace", Email: "Grace@Example.com", Password: siteapi.NewOptString("grace-password-1"),
		SignupItems: testhelper.RequiredSignupAnswers(),
	})
	require.NoError(t, err)
	_, err = env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: "Grace", Email: "grace@EXAMPLE.com", Password: siteapi.NewOptString("grace-password-2"),
		SignupItems: testhelper.RequiredSignupAnswers(),
	})
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	existing, err := env.DB.User.Query().Where(entuser.EmailEqualFold("grace@example.com")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "grace@example.com", existing.Email.String())
	status := loginStatus(t, env, "GRACE@example.com", "grace-password-1")
	assert.Equal(t, http.StatusOK, status)
}

func TestAnInvitationIsStoredLowerCased(t *testing.T) {
	env := testhelper.Setup(t)

	inviteToAcme(t, env, "NewUser@Example.com")

	exists, err := env.Unscoped.Invitation.Query().Where(entinvitation.Email("newuser@example.com")).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, exists)

	_, err = env.SiteActor(t, fixtures.OwnerJohnEmail).SiteInvitationsCreate(t.Context(),
		&siteapi.SiteCreateInvitationInput{Emails: []siteapi.SiteInvitationAddress{"newuser@example.com"}, Role: siteapi.SiteInvitableRoleMember},
		siteapi.SiteInvitationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	emails, err := env.Unscoped.Invitation.Query().Where(entinvitation.EmailEqualFold("newuser@example.com")).
		Select(entinvitation.FieldEmail).Strings(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{"newuser@example.com"}, emails, "the same address in another case renews the one invitation")
}

// An Owner invites an address as typed in the console, spaces around it included: the server trims
// it and stores it lower-cased (ADR 0206), and a padded address that is no address is refused on
// its field.
func TestAnInvitationTakesTheAddressAsTyped(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteInvitationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}

	created, err := owner.SiteInvitationsCreate(t.Context(),
		&siteapi.SiteCreateInvitationInput{Emails: []siteapi.SiteInvitationAddress{"  NewUser@Example.com "}, Role: siteapi.SiteInvitableRoleMember}, params)
	require.NoError(t, err)
	assert.Equal(t, "newuser@example.com", string(created.Invitations[0].Resource.Email))

	_, err = owner.SiteInvitationsCreate(t.Context(),
		&siteapi.SiteCreateInvitationInput{Emails: []siteapi.SiteInvitationAddress{"  newuser "}, Role: siteapi.SiteInvitableRoleMember}, params)
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/emails/0")
}
