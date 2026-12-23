package site_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	entuser "github.com/getsphericon/sphericon/ent/user"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// selfHosted is an Instance in the selfhosted Mode, which already has its Owners (the fixtures).
func selfHosted(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
}

// setSignUpSwitch is a Staff member opening or closing sign-up, as the console does.
func setSignUpSwitch(t *testing.T, env *testhelper.TestEnv, open bool) {
	t.Helper()
	staff := env.DB.StaffMember.GetX(t.Context(), fixtures.StaffEnrolledID)
	// test writes: the switch change is what the calling test asserts: the Staff member opening or closing sign-up and what the Providers answer, a sign-up or a pending sign-up then does
	_, err := testhelper.Module[*instancestates.Settings](env).SetSignUp(t.Context(), staff, open)
	require.NoError(t, err)
}

// refusedAsClosed is the answer of a closed sign-up, which must read the same whatever the address.
func refusedAsClosed(t *testing.T, err error) siteapi.SiteError {
	t.Helper()
	problem := testhelper.SiteRefusal(t, err, http.StatusForbidden)
	assert.NotEmpty(t, testhelper.SiteMessage(problem))
	return problem
}

// signUpAs is the password Sign-up of one address, whatever the Mode asks of it afterwards.
func signUpAs(t *testing.T, env *testhelper.TestEnv, email string) error {
	t.Helper()
	return trySignUpWithPassword(t, env, "Grace Hopper", email, formPassword)
}

func TestAPasswordSignUpOnASelfHostedInstanceIsClosedByDefault(t *testing.T) {
	env := selfHosted(t)

	refusedAsClosed(t, signUpAs(t, env, "grace@example.com"))

	_, err := env.DB.User.Query().Where(entuser.Email("grace@example.com")).Only(t.Context())
	assert.ErrorContains(t, err, "user not found", "nothing was created")
}

func TestAPasswordSignUpOnASaasInstanceIsOpenByDefault(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))

	err := signUpAs(t, env, "grace@example.com")

	require.NoError(t, err)
}

func TestAStaffMemberOpensSignUpOnASelfHostedInstance(t *testing.T) {
	env := selfHosted(t)
	setSignUpSwitch(t, env, true)

	signUpWithPassword(t, env, "Grace Hopper", "grace@example.com", formPassword)

	rec := postLogin(t, env, "grace@example.com", formPassword)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	spaces, err := env.SiteWithToken(t, sessionCookie(rec.Result()).Value).SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	names := lo.Map(spaces, func(w siteapi.SiteWorkspaceResource, _ int) string { return w.Name })
	assert.Equal(t, []string{users.FirstWorkspaceName}, names)
}

func TestAStaffMemberClosesSignUpOnASaasInstance(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	setSignUpSwitch(t, env, false)

	refusedAsClosed(t, signUpAs(t, env, "grace@example.com"))
}

func TestAClosedSignUpRefusesEveryAddressTheSameWay(t *testing.T) {
	env := selfHosted(t)

	fresh := refusedAsClosed(t, signUpAs(t, env, "grace@example.com"))
	existing := refusedAsClosed(t, signUpAs(t, env, fixtures.OwnerJaneEmail))
	unverified := refusedAsClosed(t, signUpAs(t, env, fixtures.FreshUnverifiedUserEmail))
	// acme.com is a verified Join domain; a password Sign-up proves no address, so it is refused too.
	joinDomain := refusedAsClosed(t, signUpAs(t, env, "newcomer@acme.com"))

	assert.Equal(t, fresh, existing, "the answer does not say whether an address has an account (ADR 0031)")
	assert.Equal(t, fresh, unverified)
	assert.Equal(t, fresh, joinDomain, "nor whether its domain is a Join domain")
	assert.Contains(t, testhelper.SiteMessage(fresh), "invitation", "the message points to an Invitation")
}

func TestAClosedSignUpRefusesBeforeItReadsTheForm(t *testing.T) {
	env := selfHosted(t)

	err := trySignUpWithPassword(t, env, "Grace Hopper", "grace@example.com", "x")

	refusedAsClosed(t, err)
}

func TestTheFirstSignUpOfAnEmptyInstanceSucceedsWhateverTheSwitch(t *testing.T) {
	for _, mode := range []config.Mode{config.ModeSelfHosted, config.ModeSaaS} {
		for _, open := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s with the switch open=%t", mode, open), func(t *testing.T) {
				env := testhelper.Setup(t, testhelper.WithMode(mode), testhelper.WithFirstRun())
				setSignUpSwitch(t, env, open)

				// The first run has no Sign-up items, so the form asks nothing and sends no answers.
				err := trySignUpAnswering(t, env, "Grace Hopper", "first@example.com", formPassword, nil)

				require.NoError(t, err)
			})
		}
	}
}

func TestAnInvitationAcceptCreatesItsUserOnAClosedInstance(t *testing.T) {
	env := selfHosted(t)

	acceptAnonymously(t, env, fixtures.InvitationAcmeColleagueToken)

	member := isMemberOfAcme(t, env, fixtures.InvitationAcmeColleagueEmail)
	assert.True(t, member)
}

func TestAnOwnerMadeByCreateOwnerSignsInOnAClosedInstance(t *testing.T) {
	env := selfHosted(t)

	// test writes: CreateOwner is the operation under test: the Owner it makes signs in on a closed Instance
	password, err := testhelper.Module[*signup.OwnerCreation](env).CreateOwner(t.Context(), "ada@example.com", "Ada Lovelace")
	require.NoError(t, err)

	rec := postLogin(t, env, "ada@example.com", password)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.NotNil(t, sessionCookie(rec.Result()))
	var body siteapi.SiteLoginResult
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, siteapi.SiteLoginOutcomeSession, body.Outcome)
}

func TestThePublicAnswerTheAuthPagesFetchSaysWhetherSignUpIsOpen(t *testing.T) {
	env := selfHosted(t)
	read := func() bool {
		providers, err := env.SiteAnonymous(t).SiteAuthSignInProvidersList(t.Context())
		require.NoError(t, err)
		return providers.SignUpOpen
	}

	assert.False(t, read(), "closed by default in selfhosted")
	setSignUpSwitch(t, env, true)
	assert.True(t, read(), "a Staff member's opening shows at once")
	setSignUpSwitch(t, env, false)
	assert.False(t, read())
}

func TestTheAuthPagesAnswerIsOpenOnAnEmptyInstance(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithFirstRun())

	providers, err := env.SiteAnonymous(t).SiteAuthSignInProvidersList(t.Context())

	require.NoError(t, err)
	assert.True(t, providers.SignUpOpen)
}
