package site_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/useridentity"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/domain/identity/userlogin"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

// The secrets one step of a sign-in flow hands to the next are minted here by the module that mints
// them in production, which stores nothing for them: a test starts at the step it is about, on a
// fixture User, and sends that step's request only.

// signinLinks mints and reads the mailed links.
func signinLinks(env *testhelper.TestEnv) *users.Links { return testhelper.Module[*users.Links](env) }

// signinResetToken is the token of the password reset link mailed to the User now.
func signinResetToken(t *testing.T, env *testhelper.TestEnv, userID int64) string {
	t.Helper()
	token, err := signinLinks(env).PasswordResetLink(env.User(t, userID))
	require.NoError(t, err)
	return token
}

// signinVerifyToken is the token of the verification link mailed to the User now.
func signinVerifyToken(t *testing.T, env *testhelper.TestEnv, userID int64) string {
	t.Helper()
	token, err := signinLinks(env).VerificationLink(env.User(t, userID))
	require.NoError(t, err)
	return token
}

// signinOwnBrowser is the cookie of the browser the User's stored password was entered in (the
// Sign-up browser, ADR 0358).
func signinOwnBrowser(t *testing.T, env *testhelper.TestEnv, userID int64) siteapi.OptString {
	t.Helper()
	value, err := signinLinks(env).SignUpBrowser(env.User(t, userID).PasswordHash)
	require.NoError(t, err)
	return siteapi.NewOptString(value)
}

// signinEmailChangeToken is the token of the link mailed to newEmail for the User's change to it.
func signinEmailChangeToken(t *testing.T, env *testhelper.TestEnv, userID int64, newEmail string) string {
	t.Helper()
	token, err := signinLinks(env).EmailChangeLink(env.User(t, userID), newEmail)
	require.NoError(t, err)
	return token
}

// signinChallengeBinding is what a challenge of the User's second step is keyed to now.
func signinChallengeBinding(t *testing.T, env *testhelper.TestEnv, userID int64) string {
	t.Helper()
	binding, err := testhelper.Module[*secondfactors.Module](env).ChallengeBinding(t.Context(), env.User(t, userID))
	require.NoError(t, err)
	return binding
}

// signinChallenge is the challenge the User's password step answers with now.
func signinChallenge(t *testing.T, env *testhelper.TestEnv, userID int64) string {
	t.Helper()
	return signinChallengeOf(t, env, env.User(t, userID))
}

// signinChallengeOf is the challenge the password step answers with when the User is u.
func signinChallengeOf(t *testing.T, env *testhelper.TestEnv, u *ent.User) string {
	t.Helper()
	binding, err := testhelper.Module[*secondfactors.Module](env).ChallengeBinding(t.Context(), u)
	require.NoError(t, err)
	challenge, err := testhelper.Module[*userlogin.Module](env).Challenge(u, binding, users.LoginPassword, time.Time{})
	require.NoError(t, err)
	return challenge
}

// signinSession is what a session cookie says: whose session it is, the session epoch it was issued
// under, how it began, and the time of the provider login or the Passkey check that stands in for a
// password in it.
type signinSession struct {
	UserID          int64
	Epoch           int64
	Method          sessions.Method
	ProviderLoginAt time.Time
	PasskeyCheckAt  time.Time
}

// signinSessionOf reads the session a Set-Cookie header starts. It must be a cookie the server
// itself accepts, issued under the epoch its User is at.
func signinSessionOf(t *testing.T, env *testhelper.TestEnv, setCookie string) signinSession {
	t.Helper()
	cookie := signinCookieOf(t, setCookie)
	require.Equal(t, apiauth.SessionCookie, cookie.Name)
	issuer := testhelper.Module[*apiauth.Sessions](env)
	userID, epoch, stands := issuer.Holder(cookie.Value)
	require.True(t, stands, "the cookie holds a session")
	holder := env.User(t, userID)
	require.Equal(t, holder.SessionEpoch, epoch, "the session is one of the User's current epoch")
	session, stands := issuer.SessionOf(cookie.Value)
	require.True(t, stands, "the cookie holds a session")
	return signinSession{
		UserID: userID, Epoch: epoch, Method: session.Method,
		ProviderLoginAt: session.ProviderLoginAt.UTC(), PasskeyCheckAt: session.PasskeyCheckAt.UTC(),
	}
}

func signinCookieOf(t *testing.T, setCookie string) *http.Cookie {
	t.Helper()
	cookie, err := http.ParseSetCookie(setCookie)
	require.NoError(t, err)
	return cookie
}

// assertSigninPassword checks that password, and no other, opens the User's account.
func assertSigninPassword(t *testing.T, env *testhelper.TestEnv, userID int64, password string) {
	t.Helper()
	stored := env.User(t, userID).PasswordHash
	opens := credentials.VerifyPassword(stored, password)
	assert.True(t, opens, "the stored password is %q", password)
}

// signinStep is the time of the TOTP step whose code SignetSpentSteve has used (fixtures/second_factors.yml).
// Everyone else's code of this time is unused.
var signinStep = time.Date(2026, 3, 10, 9, 0, 0, 0, time.UTC)

// signinEnvAt is a test env whose clock stands at the time.
func signinEnvAt(t *testing.T, at time.Time) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
}

// signinFactorOf is the state of the User's stored Second factor.
func signinFactorOf(t *testing.T, env *testhelper.TestEnv, userID int64) secondfactors.Status {
	t.Helper()
	status, err := testhelper.Module[*secondfactors.Module](env).Status(t.Context(), userID)
	require.NoError(t, err)
	return status
}

// assertSigninAudited checks that the one entry of action in the Workspace is about the User, by the actor named
// actor, and holds none of the secrets.
func assertSigninAudited(t *testing.T, env *testhelper.TestEnv, entry signinAudit, secrets ...string) {
	t.Helper()
	entries := env.AuditEntries(t, entry.workspaceID, entry.action)
	targets := auditTargetIDs(entries)
	require.Equal(t, []string{testhelper.ID(entry.userID)}, targets)
	assert.Equal(t, entry.actor, entries[0].Actor.Name)
	assert.Equal(t, "user", entries[0].TargetType)
	assert.Empty(t, entries[0].Diff, "no diff: nothing secret to show")
	written := fmt.Sprintf("%+v", entries[0])
	for _, secret := range secrets {
		assert.NotContains(t, written, secret)
	}
}

// signinAudit names an Audit entry about a User.
type signinAudit struct {
	workspaceID int64
	action      auditaction.Action
	userID      int64
	actor       string
}

// signinUTC is at in UTC, as the tests state instants: a response states them in the server's zone.
func signinUTC(at siteapi.Timestamp) siteapi.Timestamp {
	return siteapi.Timestamp(time.Time(at).UTC())
}

// signinReturn is what a browser sends to the callback of provider once who consented there: the code and
// the state in the address, and the flow it began in the cookie. Each edit changes the flow as an address of
// `start` does: an Invitation, a Join link, a page to return to.
func signinReturn(t *testing.T, env *testhelper.TestEnv, fake *testhelper.FakeSignin, provider string, who testhelper.SigninIdentity, edits ...func(*signinprovider.Flow)) siteapi.SiteAuthSignInProviderCallbackParams {
	t.Helper()
	providers := testhelper.Module[*signinprovider.Providers](env)
	authURL, flow, err := providers.Start(provider, "")
	require.NoError(t, err)
	for _, edit := range edits {
		edit(&flow)
	}
	sealed, err := providers.SealFlow(flow)
	require.NoError(t, err)
	callback, err := url.Parse(fake.Authorize(t, authURL, who))
	require.NoError(t, err)
	return siteapi.SiteAuthSignInProviderCallbackParams{
		Provider: provider,
		Code:     siteapi.NewOptString(callback.Query().Get("code")),
		State:    siteapi.NewOptString(callback.Query().Get("state")),
		SIGNIN:   siteapi.NewOptString(sealed),
	}
}

// signinLanding is the page of the frontend a sign-in answers with.
type signinLanding struct {
	Path  string
	Query url.Values
}

func signinLandingOf(t *testing.T, location string) signinLanding {
	t.Helper()
	u, err := url.Parse(location)
	require.NoError(t, err)
	return signinLanding{Path: u.Path, Query: u.Query()}
}

// signinRefusedOn is the page a refused sign-in lands on, with the reason it shows.
func signinRefusedOn(page string, reason signinreason.Reason) signinLanding {
	return signinLanding{Path: page, Query: url.Values{"error": {string(reason)}}}
}

// signinEnvNow is a test env with the option's provider whose clock stands at the whole second it answers:
// a provider's ID token is valid now, by the real clock.
func signinEnvNow(t *testing.T, opts ...testhelper.Option) (*testhelper.TestEnv, time.Time) {
	t.Helper()
	at := time.Now().UTC().Truncate(time.Second)
	return testhelper.Setup(t, append(opts, testhelper.WithClock(func() time.Time { return at }))...), at
}

// assertSigninNoSession checks that the answer of the callback starts no session: it only takes the flow
// back.
func assertSigninNoSession(t *testing.T, setCookie siteapi.OptString) {
	t.Helper()
	cookie := signinCookieOf(t, setCookie.Value)
	assert.Equal(t, apiauth.SigninFlowCookie, cookie.Name)
	assert.Empty(t, cookie.Value)
	assert.Equal(t, time.Unix(0, 0).UTC(), cookie.Expires)
}

// signinSubjectsOf are the provider accounts linked to the User, each as its provider and subject.
func signinSubjectsOf(t *testing.T, env *testhelper.TestEnv, userID int64) []string {
	t.Helper()
	identities, err := env.DB.UserIdentity.Query().Where(useridentity.UserID(userID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(identities, func(i *ent.UserIdentity, _ int) string { return i.Provider + " " + i.Subject })
}

// signinRolesIn are the Roles the User holds in the Workspace, none when they are no member.
func signinRolesIn(t *testing.T, env *testhelper.TestEnv, userID, workspaceID int64) []string {
	t.Helper()
	members, err := env.Unscoped.Membership.Query().Where(membership.UserID(userID), membership.WorkspaceID(workspaceID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(members, func(m *ent.Membership, _ int) string { return string(m.Role) })
}

// signinPendingInvitations are the ids of the Invitations to the address not accepted yet.
func signinPendingInvitations(t *testing.T, env *testhelper.TestEnv, email string) []int64 {
	t.Helper()
	ids, err := env.Unscoped.Invitation.Query().Where(invitation.Email(emailaddress.Address(email)), invitation.AcceptedAtIsNil()).IDs(t.Context())
	require.NoError(t, err)
	return ids
}
