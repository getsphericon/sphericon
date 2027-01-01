package site_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/pendingsignup"
	entuser "github.com/getsphericon/sphericon/ent/user"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

// A closed sign-up still admits a Sign-in provider's address on a verified Join domain whose
// Workspace has Domain join on, and refuses every other new address (ADR 0237). Globex has it on and holds
// handed-over.test verified; Acme holds acme.com verified with Domain join off.

// closedPendingForm is the screen's answer for the pending sign-up with the required items accepted. Its signed
// reference is minted here, as the callback that held it does.
func closedPendingForm(t *testing.T, env *testhelper.TestEnv, pendingID int64) *siteapi.SiteSigninPendingSubmitInput {
	t.Helper()
	pending, err := env.DB.PendingSignup.Get(t.Context(), pendingID)
	require.NoError(t, err)
	reference, err := testhelper.Module[*users.Links](env).PendingSignupReference(pending)
	require.NoError(t, err)
	return &siteapi.SiteSigninPendingSubmitInput{Token: reference, SignupItems: testhelper.RequiredSignupAnswers()}
}

// closedMembershipsOf are the Workspaces the User of an address is in, with the Role there.
func closedMembershipsOf(t *testing.T, env *testhelper.TestEnv, email string) map[int64]memberrole.Role {
	t.Helper()
	held, err := env.Unscoped.Membership.Query().Where(membership.HasUserWith(entuser.Email(emailaddress.Address(email)))).All(t.Context())
	require.NoError(t, err)
	return lo.SliceToMap(held, func(m *ent.Membership) (int64, memberrole.Role) { return m.WorkspaceID, m.Role })
}

// The callback holds the person for the Sign-up items instead of refusing them.
func TestAClosedInstanceAdmitsAProviderAddressOnAJoinDomain(t *testing.T) {
	env, fake := signinEnv(t, testhelper.WithMode(config.ModeSelfHosted))
	nora := testhelper.SigninIdentity{Subject: "google-subject-of-nora", Email: "nora@handed-over.test", EmailVerified: true, HostedDomain: "handed-over.test", Name: "Nora"}
	params := peopleProviderReturn(t, env, fake, nora)

	held, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	landing := signinLandingOf(t, held.Location)
	assert.Equal(t, signinPendingPage, landing.Path)
	pending, err := signinLinks(env).PendingSignup(t.Context(), landing.Query.Get("token"))
	require.NoError(t, err)
	assert.Equal(t, "google", pending.Provider)
	assert.Equal(t, nora.Subject, pending.Subject)
	assert.Equal(t, nora.Email, pending.Email.String())
	made := signupUserIDs(t, env, nora.Email)
	assert.Empty(t, made)
}

func TestAClosedInstanceRefusesAProviderAddress(t *testing.T) {
	for name, who := range map[string]testhelper.SigninIdentity{
		"outside every Join domain":             {Subject: "google-subject-of-nora", Email: "nora@gmail.com", EmailVerified: true, Name: "Nora"},
		"on a Join domain with the join off":    {Subject: "google-subject-of-nora", Email: "nora@acme.com", EmailVerified: true, HostedDomain: "acme.com", Name: "Nora"},
		"on a Join domain that is not verified": {Subject: "google-subject-of-nora", Email: "nora@globex.test", EmailVerified: true, HostedDomain: "globex.test", Name: "Nora"},
	} {
		t.Run(name, func(t *testing.T) {
			env, fake := signinEnv(t, testhelper.WithMode(config.ModeSelfHosted))
			params := peopleProviderReturn(t, env, fake, who)

			refused, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, pagelinks.SignIn().With(url.Values{"error": {string(signinreason.SignupClosed)}}).String(), refused.Location)
			made := userExists(t, env, who.Email)
			assert.False(t, made)
			held, err := env.DB.PendingSignup.Query().Where(pendingsignup.Email(emailaddress.Address(who.Email))).Exist(t.Context())
			require.NoError(t, err)
			assert.False(t, held)
		})
	}
}

func TestAnOpenInstanceAdmitsAProviderAddressOutsideEveryJoinDomain(t *testing.T) {
	env, fake := signinEnv(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithSignUpOpen())
	nora := testhelper.SigninIdentity{Subject: "google-subject-of-nora", Email: "nora@gmail.com", EmailVerified: true, Name: "Nora"}
	params := peopleProviderReturn(t, env, fake, nora)

	held, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	landing := signinLandingOf(t, held.Location)
	assert.Equal(t, signinPendingPage, landing.Path)
	pending, err := signinLinks(env).PendingSignup(t.Context(), landing.Query.Get("token"))
	require.NoError(t, err)
	assert.Equal(t, "google", pending.Provider)
	assert.Equal(t, nora.Subject, pending.Subject)
	assert.Equal(t, nora.Email, pending.Email.String())
	made := signupUserIDs(t, env, nora.Email)
	assert.Empty(t, made)
}

// Mary's Linked identity signs her in: only a new person meets the closed sign-up.
func TestAClosedInstanceStillSignsInExistingUsers(t *testing.T) {
	env, fake := signinEnv(t, testhelper.WithMode(config.ModeSelfHosted))
	params := peopleProviderReturn(t, env, fake, mary)

	landed, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, "/", landed.Location)
	assert.True(t, landed.SetCookie.Set)
}

// The pending sign-up began while sign-up was open; the Instance is closed when its answers come.
func TestSiteAuthPendingSignUpAcceptIsRefusedOnceTheSignUpClosed(t *testing.T) {
	env := selfHosted(t)
	form := closedPendingForm(t, env, fixtures.PendingSignupOpenID)

	_, err := env.SiteAnonymous(t).SiteAuthPendingSignUpAccept(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	made := userExists(t, env, fixtures.PendingSignupOpenEmail)
	assert.False(t, made)
	kept, err := env.DB.PendingSignup.Query().Where(pendingsignup.ID(fixtures.PendingSignupOpenID)).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, kept)
}

// A Join domain and an Invitation each admit a person whatever the switch, into the Workspace they name.
func TestSiteAuthPendingSignUpAcceptOnAClosedInstance(t *testing.T) {
	for name, tc := range map[string]struct {
		pendingID int64
		email     string
		joined    map[int64]memberrole.Role
	}{
		"of an address on a Join domain": {fixtures.PendingSignupHandedOverID, fixtures.PendingSignupHandedOverEmail, map[int64]memberrole.Role{fixtures.GlobexID: memberrole.Member}},
		"begun from an Invitation":       {fixtures.PendingSignupLarchIrisID, fixtures.PendingSignupLarchIrisEmail, map[int64]memberrole.Role{fixtures.LarchID: memberrole.Admin}},
	} {
		t.Run(name, func(t *testing.T) {
			env := selfHosted(t)
			form := closedPendingForm(t, env, tc.pendingID)

			accepted, err := env.SiteAnonymous(t).SiteAuthPendingSignUpAccept(t.Context(), form)

			require.NoError(t, err)
			cookie, err := http.ParseSetCookie(accepted.SetCookie)
			require.NoError(t, err)
			holder, _, stands := testhelper.Module[*apiauth.Sessions](env).Holder(cookie.Value)
			assert.True(t, stands)
			made := signupUserIDs(t, env, tc.email)
			assert.Equal(t, []int64{holder}, made)
			joined := closedMembershipsOf(t, env, tc.email)
			assert.Equal(t, tc.joined, joined)
		})
	}
}
