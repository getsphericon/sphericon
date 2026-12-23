package userlogin_test

import (
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/auditentry"
	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/domain/identity/passkeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/userlogin"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/kernel/authtoken"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type rig struct {
	env    *testhelper.TestEnv
	module *userlogin.Module
	users  *users.Module
	links  *users.Links
}

func newRig(t *testing.T) rig {
	t.Helper()
	env := testhelper.Setup(t)
	acc := testhelper.Module[*users.Module](env)
	party, err := passkeys.NewRelyingParty("https://app.example", "secret")
	require.NoError(t, err)
	keys := passkeys.New(env.DB, env.Bus, acc, testhelper.Module[*users.Profile](env), party, time.Now)
	links := testhelper.Module[*users.Links](env)
	module := userlogin.New(userlogin.Config{
		Users:               acc,
		Links:               links,
		SecondFactors:       testhelper.Module[*secondfactors.Module](env),
		Passkeys:            keys,
		Throttle:            throttle.NewAttempts(env.DB, time.Now).For(throttle.KindLogin),
		Passwords:           testhelper.Passwords(),
		Challenges:          authtoken.New("secret", time.Now),
		Now:                 time.Now,
		RequireVerification: true,
	})
	return rig{env: env, module: module, users: acc, links: links}
}

// logins are the methods of the `user.login` entries of the User, one per Workspace entry.
func (r rig) logins(t *testing.T, userID int64) map[int64]any {
	t.Helper()
	r.env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
	entries := r.env.Unscoped.AuditEntry.Query().
		Where(auditentry.Action(events.ActionUserLogin), auditentry.TargetID(testhelper.ID(userID))).
		AllX(t.Context())
	out := map[int64]any{}
	for _, e := range entries {
		out[e.WorkspaceID] = e.Diff["method"]
	}
	return out
}

// samsCode is Sam's current authenticator code.
func samsCode(t *testing.T) string {
	t.Helper()
	c, err := totp.GenerateCode(fixtures.SamSecondFactorTotpSecret, time.Now())
	require.NoError(t, err)
	return c
}

// ADR 0022: a sign-in is recorded as `user.login` in each of the User's Workspaces, naming how
// the person was proven; a refused one is not.
func TestAPasswordLoginIsRecordedInEachOfTheUsersWorkspaces(t *testing.T) {
	r := newRig(t)

	_, refused := r.module.Password(t.Context(), fixtures.MemberMaryEmail, "not her password")
	res, err := r.module.Password(t.Context(), fixtures.MemberMaryEmail, fixtures.MemberMaryPassword)

	require.ErrorIs(t, refused, login.ErrInvalidCredentials)
	require.NoError(t, err)
	assert.Equal(t, login.Authenticated, res.Outcome)
	logins := r.logins(t, fixtures.MemberMaryID)
	assert.Equal(t, map[int64]any{fixtures.AcmeID: users.LoginPassword, fixtures.GlobexID: users.LoginPassword}, logins)
}

// A User with a Second factor is not signed in by the password: the challenge is no login, and the
// second step is, by the method that began it.
func TestTheSecondStepRecordsTheLoginByTheMethodThatBeganIt(t *testing.T) {
	r := newRig(t)

	first, err := r.module.Password(t.Context(), fixtures.SecondFactorSamEmail, fixtures.SecondFactorSamPassword)
	require.NoError(t, err)
	require.Equal(t, login.SecondFactor, first.Outcome)
	logins := r.logins(t, fixtures.SecondFactorSamID)
	assert.Empty(t, logins, "the challenge alone is not a login")

	second, err := r.module.SecondFactor(t.Context(), first.Challenge, samsCode(t))

	require.NoError(t, err)
	assert.Equal(t, users.LoginPassword, second.Method)
	logins = r.logins(t, fixtures.SecondFactorSamID)
	assert.Equal(t, map[int64]any{fixtures.GlobexID: users.LoginPassword, fixtures.UmbrellaID: users.LoginPassword}, logins)
}

// ADR 0048: a provider sign-in that finds a Second factor due hands the second step a challenge
// that carries the provider and the time of its login, and the login is recorded by the provider.
func TestAProvidersChallengeCarriesItsMethodAndTimeToTheSecondStep(t *testing.T) {
	r := newRig(t)
	sam, err := r.users.User(t.Context(), fixtures.SecondFactorSamID)
	require.NoError(t, err)
	binding, err := testhelper.Module[*secondfactors.Module](r.env).ChallengeBinding(t.Context(), sam)
	require.NoError(t, err)
	at := time.Now().Add(-time.Minute).Truncate(time.Second)
	challenge, err := r.module.Challenge(sam, binding, "google", at)
	require.NoError(t, err)

	res, err := r.module.SecondFactor(t.Context(), challenge, samsCode(t))

	require.NoError(t, err)
	assert.Equal(t, "google", res.Method)
	assert.True(t, at.Equal(res.ProviderLoginAt), "the provider login's time, %v", res.ProviderLoginAt)
	logins := r.logins(t, fixtures.SecondFactorSamID)
	assert.Equal(t, map[int64]any{fixtures.GlobexID: "google", fixtures.UmbrellaID: "google"}, logins)
}

// ADR 0030: an Unverified User is stopped by the gate, and nothing is recorded. ADR 0358: the
// browser is given the value that stands for the password entered.
func TestTheVerificationGateStopsAnUnverifiedUserAndMarksTheBrowser(t *testing.T) {
	r := newRig(t)
	res, err := r.module.Password(t.Context(), fixtures.VictimGmailSquatterEmail, fixtures.VictimGmailSquatterPassword)

	require.NoError(t, err)
	assert.Equal(t, login.Gated, res.Outcome)
	squatter, err := r.users.User(t.Context(), fixtures.VictimGmailSquatterID)
	require.NoError(t, err)
	own, err := r.links.SignUpBrowser(squatter.PasswordHash)
	require.NoError(t, err)
	assert.Equal(t, own, res.Browser)
	logins := r.logins(t, fixtures.VictimGmailSquatterID)
	assert.Empty(t, logins)
}
