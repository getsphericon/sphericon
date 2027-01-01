package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	entuser "github.com/getsphericon/sphericon/ent/user"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// selfHosted is an Instance in the selfhosted Mode, which already has its Owners (the fixtures): sign-up is closed
// until a Staff member opens it (ADR 0237).
func selfHosted(t *testing.T, opts ...testhelper.Option) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, append([]testhelper.Option{testhelper.WithMode(config.ModeSelfHosted)}, opts...)...)
}

// setSignUpSwitch is a Staff member opening or closing sign-up, as the Staff console does.
func setSignUpSwitch(t *testing.T, env *testhelper.TestEnv, open bool) {
	t.Helper()
	staff, err := env.DB.StaffMember.Get(t.Context(), fixtures.StaffEnrolledID)
	require.NoError(t, err)
	// test writes: the change of the switch is part of the rule under test: what it does to a Sign-up is asserted
	_, err = testhelper.Module[*instancestates.Settings](env).SetSignUp(t.Context(), staff, open)
	require.NoError(t, err)
}

// userIDsWithEmail are the Users of an address.
func userIDsWithEmail(t *testing.T, env *testhelper.TestEnv, email string) []int64 {
	t.Helper()
	ids, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(email))).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

func TestSiteAuthSignUpsCreateOnASaasInstanceIsOpenByDefault(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	form := fakePeopleSignUpForm(gofakeit.New(1))

	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

	require.NoError(t, err)
	made := userExists(t, env, string(form.Email))
	assert.True(t, made)
}

func TestSiteAuthSignUpsCreateOnASelfHostedInstanceAStaffMemberOpened(t *testing.T) {
	env := selfHosted(t)
	setSignUpSwitch(t, env, true)
	form := fakePeopleSignUpForm(gofakeit.New(1))

	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

	require.NoError(t, err)
	made := userExists(t, env, string(form.Email))
	assert.True(t, made)
}

func TestSiteAuthSignUpsCreateOnASaasInstanceAStaffMemberClosedIsRefused(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	setSignUpSwitch(t, env, false)
	form := fakePeopleSignUpForm(gofakeit.New(1))

	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	made := userExists(t, env, string(form.Email))
	assert.False(t, made)
}

// A selfhosted Instance is closed by default. The answer does not say whether an address has an account (ADR 0031),
// nor whether its domain is a Join domain: a password Sign-up proves no address. It is the one answer even to a form
// with a password too short: the form is not read.
func TestSiteAuthSignUpsCreateOnAClosedInstanceRefusesEveryoneTheSameWay(t *testing.T) {
	env := selfHosted(t)
	sound := fakePeopleSignUpForm(gofakeit.New(1))

	for name, tc := range map[string]struct {
		email    siteapi.EmailAddress
		password siteapi.OptString
		users    []int64
	}{
		"a new address":               {sound.Email, sound.Password, nil},
		"the address of a User":       {fixtures.OwnerJaneEmail, sound.Password, []int64{fixtures.OwnerJaneID}},
		"an address never verified":   {fixtures.FreshUnverifiedUserEmail, sound.Password, []int64{fixtures.FreshUnverifiedUserID}},
		"an address on a Join domain": {"stranger@handed-over.test", sound.Password, nil},
		"a password too short":        {sound.Email, siteapi.NewOptString("x"), nil},
	} {
		t.Run(name, func(t *testing.T) {
			form := fakePeopleSignUpForm(gofakeit.New(1))
			form.Email, form.Password = tc.email, tc.password

			_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

			refused := testhelper.SiteRefusal(t, err, http.StatusForbidden)
			assert.Equal(t, siteapi.SiteError{Fields: siteapi.SiteErrorFields{}, Form: siteapi.NewOptString("sign-up is by invitation on this instance: ask for an invitation, or sign in with a sign-in provider if your workspace allows it")}, refused)
			users := userIDsWithEmail(t, env, string(tc.email))
			assert.ElementsMatch(t, tc.users, users)
			mail := env.SystemMail.Messages()
			assert.Empty(t, mail)
		})
	}
}

// The first run has no Sign-up items, so the form asks nothing and sends no answers.
func TestTheFirstSignUpOfAnEmptyInstanceSucceedsWhateverTheSwitch(t *testing.T) {
	for name, tc := range map[string]struct {
		mode config.Mode
		open bool
	}{
		"an open selfhosted":  {config.ModeSelfHosted, true},
		"a closed selfhosted": {config.ModeSelfHosted, false},
		"an open saas":        {config.ModeSaaS, true},
		"a closed saas":       {config.ModeSaaS, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithMode(tc.mode), testhelper.WithFirstRun())
			setSignUpSwitch(t, env, tc.open)
			form := fakePeopleSignUpForm(gofakeit.New(1))
			form.SignupItems = nil

			_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

			require.NoError(t, err)
			made := userExists(t, env, string(form.Email))
			assert.True(t, made)
		})
	}
}

func TestSitePublicInvitationsAcceptCreatesItsUserOnAClosedInstance(t *testing.T) {
	env := selfHosted(t)
	params := siteapi.SitePublicInvitationsAcceptParams{Token: fixtures.InvitationAcmeColleagueToken}

	err := env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(), fakeAcceptInvitationForm(gofakeit.New(1)), params)

	require.NoError(t, err)
	member := isMemberOfAcme(t, env, fixtures.InvitationAcmeColleagueEmail)
	assert.True(t, member)
}

func TestAnOwnerMadeByCreateOwnerSignsInOnAClosedInstance(t *testing.T) {
	env := selfHosted(t)
	// test writes: CreateOwner is the operation under test: the password it mints, which no row can hold, signs the Owner in on a closed Instance
	owner, err := testhelper.Module[*signup.OwnerCreation](env).CreateOwner(t.Context(), signup.CreateOwnerInput{Email: "ada@example.com", Name: "Ada Lovelace"})
	require.NoError(t, err)
	form := &siteapi.SiteLoginInput{Email: "ada@example.com", Password: owner.Password}

	result, err := env.SiteAnonymous(t).SiteAuthSessionCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteLoginOutcomeSession, result.Response.Outcome)
}

// The sign-in page asks this to show or hide the way to a Sign-up. An empty Instance is open whatever the Mode.
func TestSiteAuthSignInProvidersListSaysWhetherSignUpIsOpen(t *testing.T) {
	for name, tc := range map[string]struct {
		opts []testhelper.Option
		open bool
	}{
		"closed by default in selfhosted": {nil, false},
		"opened by a Staff member":        {[]testhelper.Option{testhelper.WithSignUpOpen()}, true},
		"an empty Instance":               {[]testhelper.Option{testhelper.WithFirstRun()}, true},
	} {
		t.Run(name, func(t *testing.T) {
			env := selfHosted(t, tc.opts...)

			providers, err := env.SiteAnonymous(t).SiteAuthSignInProvidersList(t.Context())

			require.NoError(t, err)
			assert.Equal(t, tc.open, providers.SignUpOpen)
		})
	}
}

// The switch takes effect at once: nothing keeps the answer given before it.
func TestSiteAuthSignInProvidersListFollowsTheSwitchAtOnce(t *testing.T) {
	env := selfHosted(t, testhelper.WithSignUpOpen())
	setSignUpSwitch(t, env, false)

	providers, err := env.SiteAnonymous(t).SiteAuthSignInProvidersList(t.Context())

	require.NoError(t, err)
	assert.False(t, providers.SignUpOpen)
}
