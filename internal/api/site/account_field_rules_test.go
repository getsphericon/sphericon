package site_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Every way a person sets a password, a name or an address of their own goes through the same
// rules as Sign-up (internal/kernel/validation), so none of them is a way around it.

const (
	shortPasswordMessage = "the password must be 8 to 256 characters long"
	badNameMessage       = "the name must be at most 100 characters on one line, with at least one visible character and no control or invisible ones"
)

func TestSigningUpWithANameThatBreaksALineIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: "Grace\r\nBcc: all@example.com", Email: "grace@example.com", Password: siteapi.NewOptString("grace-password-1"),
		SignupItems: testhelper.RequiredSignupAnswers(),
	})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, map[string]string{"name": badNameMessage}, map[string]string(problem.Fields))
	assert.Empty(t, env.SystemMail.Messages())
}

func TestSigningUpATakenAddressWithABadNameIsAnsweredAsANewOne(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: "John\u2028Smith", Email: fixtures.OwnerJohnEmail, Password: siteapi.NewOptString("john-password-12"),
		SignupItems: testhelper.RequiredSignupAnswers(),
	})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, map[string]string{"name": badNameMessage}, map[string]string(problem.Fields))
	assert.Empty(t, env.SystemMail.Messages(), "nothing says the address is taken")
}

func TestAcceptingAnInvitationWithATooLongNameIsRefusedByTheContract(t *testing.T) {
	env := testhelper.Setup(t)
	token := fixtures.InvitationAcmeNewcomerToken

	err := env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(),
		&siteapi.SiteAcceptInvitationInput{Name: siteapi.NewOptUserName(siteapi.UserName(strings.Repeat("a", 101))), Password: siteapi.NewOptString(formPassword), SignupItems: testhelper.RequiredSignupAnswers()},
		siteapi.SitePublicInvitationsAcceptParams{Token: token})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	status := loginStatus(t, env, fixtures.InvitationAcmeNewcomerEmail, formPassword)
	assert.Equal(t, http.StatusUnauthorized, status, "no account was made")
}

func TestAcceptingAnInvitationWithAnInvisibleNameIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	token := fixtures.InvitationAcmeNewcomerToken

	err := env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(),
		&siteapi.SiteAcceptInvitationInput{Name: siteapi.NewOptUserName("\u200b\u200d"), Password: siteapi.NewOptString(formPassword), SignupItems: testhelper.RequiredSignupAnswers()},
		siteapi.SitePublicInvitationsAcceptParams{Token: token})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, map[string]string{"name": badNameMessage}, map[string]string(problem.Fields))
	status := loginStatus(t, env, fixtures.InvitationAcmeNewcomerEmail, formPassword)
	assert.Equal(t, http.StatusUnauthorized, status, "no account was made")
}

func TestRenamingToANameWithABidiOverrideIsRefusedAndKeepsTheOldOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	before, err := c.SiteUserGetMe(t.Context())
	require.NoError(t, err)

	_, err = c.SiteUserUpdateMe(t.Context(), &siteapi.SiteUpdateMeInput{Name: siteapi.NewOptUserName("John \u202eetisoppo")})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, map[string]string{"name": badNameMessage}, map[string]string(problem.Fields))
	after, err := c.SiteUserGetMe(t.Context())
	require.NoError(t, err)
	assert.Equal(t, before.Name, after.Name)
}

func TestSigningUpWithAPasswordOfSpacesIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: "Grace Hopper", Email: "grace@example.com", Password: siteapi.NewOptString("        "),
		SignupItems: testhelper.RequiredSignupAnswers(),
	})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, map[string]string{"password": "the password must not be only spaces"}, map[string]string(problem.Fields))
}

func TestResettingToAShortPasswordIsRefusedAndKeepsTheLink(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)
	err := c.SiteAuthPasswordResetsCreate(t.Context(), &siteapi.SiteForgotPasswordInput{Email: fixtures.OwnerJohnEmail})
	require.NoError(t, err)
	_, body := lastSystemEmail(t, env)
	token := tokenFromEmail(t, body)

	err = c.SiteAuthPasswordUpdate(t.Context(), &siteapi.SiteResetPasswordInput{Token: token, Password: "1"}, siteapi.SiteAuthPasswordUpdateParams{})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, map[string]string{"password": shortPasswordMessage}, map[string]string(problem.Fields))
	assert.Equal(t, shortPasswordMessage, testhelper.SiteMessage(problem), "a single failure is the detail the SPA shows")
	status := loginStatus(t, env, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword)
	assert.Equal(t, http.StatusOK, status)

	err = c.SiteAuthPasswordUpdate(t.Context(), &siteapi.SiteResetPasswordInput{Token: token, Password: "brandnewpass1"}, siteapi.SiteAuthPasswordUpdateParams{})
	assert.NoError(t, err, "the refused request spent nothing")
}

func TestTheLinkInAnotherBrowserRefusesAShortPasswordAndStaysValid(t *testing.T) {
	env := testhelper.Setup(t)
	token := signUpIn(t, env, env.SiteBrowser(t), "Grace Hopper", "grace@example.com", formPassword)

	_, err := env.SiteBrowser(t).SiteAuthEmailVerificationsCreate(t.Context(),
		&siteapi.SiteVerifyEmailInput{Token: token, Password: siteapi.NewOptString("1")}, siteapi.SiteAuthEmailVerificationsCreateParams{})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, map[string]string{"password": shortPasswordMessage}, map[string]string(problem.Fields))
	grace := userByEmail(t, env, "grace@example.com")
	assert.Nil(t, grace.EmailVerifiedAt)

	_, err = env.SiteBrowser(t).SiteAuthEmailVerificationsCreate(t.Context(),
		&siteapi.SiteVerifyEmailInput{Token: token, Password: siteapi.NewOptString("grace-password-2"), SignupItems: testhelper.RequiredSignupAnswers()}, siteapi.SiteAuthEmailVerificationsCreateParams{})
	assert.NoError(t, err)
}

func TestAcceptingAnInvitationWithAShortPasswordIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	token := fixtures.InvitationAcmeNewcomerToken

	err := env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(),
		&siteapi.SiteAcceptInvitationInput{Name: siteapi.NewOptUserName("Newcomer"), Password: siteapi.NewOptString("1"), SignupItems: testhelper.RequiredSignupAnswers()},
		siteapi.SitePublicInvitationsAcceptParams{Token: token})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, map[string]string{"password": shortPasswordMessage}, map[string]string(problem.Fields))
	status := loginStatus(t, env, "newcomer@example.com", "1")
	assert.Equal(t, http.StatusUnauthorized, status, "no account was made")
}

func TestChangingToAShortPasswordIsRefusedAndKeepsTheOldOne(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteUserUpdateMe(t.Context(), &siteapi.SiteUpdateMeInput{
		CurrentPassword: siteapi.NewOptString(fixtures.OwnerJohnPassword), NewPassword: siteapi.NewOptString("1"),
	})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, map[string]string{"newPassword": shortPasswordMessage}, map[string]string(problem.Fields))
	status := loginStatus(t, env, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword)
	assert.Equal(t, http.StatusOK, status)
}

// A blank new password is no password, so it is refused rather than read as no change: the answer
// would otherwise say that the password changed.
func TestChangingToABlankPasswordIsRefusedUnderItsField(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteUserUpdateMe(t.Context(), &siteapi.SiteUpdateMeInput{
		CurrentPassword: siteapi.NewOptString(fixtures.OwnerJohnPassword), NewPassword: siteapi.NewOptString(""),
	})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	details := map[string]string(problem.Fields)
	assert.Contains(t, details, "newPassword")
}

// Only the field left blank is refused: the name given is not called missing.
func TestAcceptingAnInvitationWithoutAPasswordRefusesThePasswordAlone(t *testing.T) {
	env := testhelper.Setup(t)

	err := env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(),
		&siteapi.SiteAcceptInvitationInput{Name: siteapi.NewOptUserName("Newcomer"), Password: siteapi.NewOptString(""), SignupItems: testhelper.RequiredSignupAnswers()},
		siteapi.SitePublicInvitationsAcceptParams{Token: fixtures.InvitationAcmeNewcomerToken})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	details := map[string]string(problem.Fields)
	assert.Equal(t, map[string]string{"password": "password is required"}, details)
}

func TestInvitingAnUnreachableAddressIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteInvitationsCreate(t.Context(),
		&siteapi.SiteCreateInvitationInput{Emails: []siteapi.SiteInvitationAddress{"newcomer@example"}, Role: siteapi.SiteInvitableRoleAdmin},
		siteapi.SiteInvitationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(problem.Fields), "emails[0]")
	assert.Empty(t, env.SystemMail.Messages())
}

func TestChangingTheEmailToAnUnreachableAddressIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteUserEmailChangesCreate(t.Context(), &siteapi.SiteEmailChangeInput{
		NewEmail: "john@example", CurrentPassword: fixtures.OwnerJohnPassword,
	})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(problem.Fields), "newEmail")
	assert.Empty(t, env.SystemMail.Messages())
}
