package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/membership"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// An account email on an internationalized domain is kept in its ASCII form (ADR 0244).
func TestSiteAuthSignUpsCreateStoresAnInternationalizedAddressInASCII(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	form := &siteapi.SiteSignUpInput{
		Name: "Ada Lovelace", Email: "Ada@" + idnDomain, Password: siteapi.NewOptString(formPassword),
		SignupItems: testhelper.RequiredSignupAnswers(),
	}

	_, err := visitor.SiteAuthSignUpsCreate(t.Context(), form)

	require.NoError(t, err)
	recipients := testhelper.MailRecipients(env.SystemMail.Messages())
	assert.Equal(t, []string{"ada@" + idnDomainASCII}, recipients)
	stored := userByEmail(t, env, "ada@"+idnDomainASCII)
	assert.Equal(t, "Ada Lovelace", stored.Name)
}

// The Unicode form reaches the User kept under the ASCII one.
func TestSiteAuthSessionCreateFindsAUserByTheUnicodeFormOfTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	form := &siteapi.SiteLoginInput{Email: "GRETA@" + idnDomain, Password: fixtures.ContactRecordsAdminGretaPassword}

	session, err := visitor.SiteAuthSessionCreate(t.Context(), form)

	require.NoError(t, err)
	assert.True(t, session.SetCookie.Set)
}

// recordsRoleOf is the role the User of the address holds in ContactRecords.
func recordsRoleOf(t *testing.T, env *testhelper.TestEnv, email string) memberrole.Role {
	t.Helper()
	member, err := env.Unscoped.Membership.Query().
		Where(membership.WorkspaceID(fixtures.ContactRecordsID), membership.UserID(userByEmail(t, env, email).ID)).Only(t.Context())
	require.NoError(t, err)
	return member.Role
}

// An Invitation is accepted by the person whom the provider names by the Unicode form of its address.
func TestSiteAnInvitationIsAcceptedByTheUnicodeFormOfItsAddress(t *testing.T) {
	env, fake := signinEnv(t)
	nina := newcomer
	nina.Email, nina.HostedDomain = "Nina@"+idnDomain, idnDomain

	accepted := signInToAccept(t, fake, env.NewRedirectBrowser(t), nina, fixtures.InvitationContactRecordsNinaToken)

	assert.Equal(t, "/", accepted.Header.Get("Location"))
	role := recordsRoleOf(t, env, fixtures.InvitationContactRecordsNinaEmail)
	assert.Equal(t, memberrole.Admin, role)
}

// An address typed on the Unicode form of a verified Join domain is admitted to the Workspace.
func TestSiteAnAddressOnTheUnicodeFormOfAVerifiedJoinDomainJoinsTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: a state no row can hold: the verification link is a signed credential the sign-up mails
	_, err := testhelper.Module[*signup.Registration](env).SignUp(t.Context(), signup.SignUpInput{
		Name: "New Colleague", Email: "newbie@münchen.test", Password: joinerPassword, SignupItems: testhelper.RequiredAnswers(),
	})
	require.NoError(t, err)
	_, mail := lastSystemEmail(t, env)
	form := &siteapi.SiteVerifyEmailInput{
		Token: tokenFromEmail(t, mail), Password: siteapi.NewOptString(joinerPassword), SignupItems: testhelper.RequiredSignupAnswers(),
	}

	joined, err := env.SiteAnonymous(t).SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilEntityID(eid(fixtures.ContactRecordsID)), joined.Response.LandingWorkspaceID)
	role := recordsRoleOf(t, env, "newbie@"+fixtures.JoinDomainContactRecordsDomain)
	assert.Equal(t, memberrole.Member, role)
}
