package site_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/userlogin"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// diffOf is the entry's diff as JSON text.
func diffOf(t *testing.T, e *events.AuditEntry) string {
	t.Helper()
	diff, err := json.Marshal(e.Diff)
	require.NoError(t, err)
	return string(diff)
}

// auditedOfUser is what one entry about a User's account says: the Workspace whose log it is in, the User it is
// about, who acted, and the diff as JSON text, which shows no secret, subject or address.
type auditedOfUser struct {
	workspaceID   int64
	targetID      string
	actor, change string
}

// auditedOfUsers are the queued entries of action, in every Workspace.
func auditedOfUsers(t *testing.T, env *testhelper.TestEnv, action auditaction.Action) []auditedOfUser {
	t.Helper()
	entries := lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) bool { return e.Action == action })
	return lo.Map(entries, func(e *events.AuditEntry, _ int) auditedOfUser {
		return auditedOfUser{e.WorkspaceID, e.TargetID, e.Actor.Kind + " " + e.Actor.Name, diffOf(t, e)}
	})
}

// ofMaryWith is Mary's entry of the change in each of her Workspaces, Acme and Globex.
func ofMaryWith(change string) []auditedOfUser {
	mary := testhelper.ID(fixtures.MemberMaryID)
	return []auditedOfUser{{fixtures.AcmeID, mary, "user Mary", change}, {fixtures.GlobexID, mary, "user Mary", change}}
}

// A login is recorded in each of the User's Workspaces, and in no other, with its method.
func TestSiteAuthLoginIsAuditedInEachOfTheUsersWorkspaces(t *testing.T) {
	for name, tc := range map[string]struct {
		email, password string
		status          int
		audited         []auditedOfUser
	}{
		"of a member of two":            {fixtures.MemberMaryEmail, fixtures.MemberMaryPassword, http.StatusOK, ofMaryWith(`{"method":"password"}`)},
		"of a member of one":            {fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword, http.StatusOK, []auditedOfUser{{fixtures.AcmeID, testhelper.ID(fixtures.OwnerJohnID), "user John", `{"method":"password"}`}}},
		"but not with another password": {fixtures.OwnerJohnEmail, "wrong", http.StatusUnauthorized, []auditedOfUser{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			status := loginStatus(t, env, tc.email, tc.password)

			assert.Equal(t, tc.status, status)
			audited := auditedOfUsers(t, env, auditaction.UserLogin)
			assert.ElementsMatch(t, tc.audited, audited)
		})
	}
}

// The provider names the method; its raw subject is never recorded.
func TestSiteAuthSignInProviderCallbackIsAuditedWithTheProvider(t *testing.T) {
	env, fake := signinEnv(t)
	params := peopleProviderReturn(t, env, fake, mary)

	_, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	audited := auditedOfUsers(t, env, auditaction.UserLogin)
	assert.ElementsMatch(t, ofMaryWith(`{"method":"google"}`), audited)
}

// The login that waits for a Second factor is not one yet. Its challenge carries the provider and the time of its
// login to the second step, which records them.
func TestSiteAuthSignInProviderCallbackThatAsksForASecondFactorIsNotAudited(t *testing.T) {
	fake := testhelper.NewFakeSignin(t)
	env, now := signinEnvNow(t, testhelper.WithSignin(fake))
	sam := env.User(t, fixtures.SecondFactorSamID)
	ofGoogle, err := testhelper.Module[*userlogin.Module](env).Challenge(sam, signinChallengeBinding(t, env, sam.ID), "google", now)
	require.NoError(t, err)
	params := peopleProviderReturn(t, env, fake, testhelper.SigninIdentity{Subject: fixtures.SamGoogleIdentitySubject})

	landed, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	landing, err := url.Parse(landed.Location)
	require.NoError(t, err)
	assert.Equal(t, "/sign-in/second-factor", landing.Path)
	assert.Equal(t, ofGoogle, landing.Query().Get("challenge"))
	audited := auditedOfUsers(t, env, auditaction.UserLogin)
	assert.Empty(t, audited)
}

// The second step records the login with the provider that began it.
func TestSiteAuthSessionSecondFactorCreateIsAuditedWithTheProvider(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	sam := env.User(t, fixtures.SecondFactorSamID)
	binding, err := testhelper.Module[*secondfactors.Module](env).ChallengeBinding(t.Context(), sam)
	require.NoError(t, err)
	challenge, err := testhelper.Module[*userlogin.Module](env).Challenge(sam, binding, "google", now)
	require.NoError(t, err)
	code, err := totp.GenerateCode(fixtures.SamSecondFactorTotpSecret, now)
	require.NoError(t, err)
	form := &siteapi.SiteLoginSecondFactorInput{Challenge: challenge, Code: code}

	_, err = env.SiteAnonymous(t).SiteAuthSessionSecondFactorCreate(t.Context(), form)

	require.NoError(t, err)
	audited := auditedOfUsers(t, env, auditaction.UserLogin)
	assert.ElementsMatch(t, []auditedOfUser{
		{fixtures.GlobexID, testhelper.ID(fixtures.SecondFactorSamID), "user " + fixtures.SecondFactorSamName, `{"method":"google"}`},
		{fixtures.UmbrellaID, testhelper.ID(fixtures.SecondFactorSamID), "user " + fixtures.SecondFactorSamName, `{"method":"google"}`},
	}, audited)
}

// A link and an unlink name the provider, never the account's subject or address.
func TestSiteAuthSignInProviderCallbackOfALinkIsAuditedWithTheProvider(t *testing.T) {
	env, fake := signinEnv(t)
	params := peopleProviderReturn(t, env, fake, maryAtWork, linkingTo(fixtures.MemberMaryID))
	params.JWT = siteapi.NewOptString(env.SiteToken(t, fixtures.MemberMaryEmail, nil))

	_, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	audited := auditedOfUsers(t, env, auditaction.UserIdentityLink)
	assert.ElementsMatch(t, ofMaryWith(`{"provider":"google"}`), audited)
}

func TestSiteIdentitiesUnlinkIsAuditedWithTheProvider(t *testing.T) {
	env, _ := signinEnv(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteIdentitiesUnlinkParams{IdentityID: eid(fixtures.MaryGoogleIdentityID)}
	form := &siteapi.SiteIdentityUnlinkInput{CurrentPassword: siteapi.NewOptString(fixtures.MemberMaryPassword)}

	_, err := mary.SiteIdentitiesUnlink(t.Context(), form, params)

	require.NoError(t, err)
	audited := auditedOfUsers(t, env, auditaction.UserIdentityUnlink)
	assert.ElementsMatch(t, ofMaryWith(`{"provider":"google"}`), audited)
}
