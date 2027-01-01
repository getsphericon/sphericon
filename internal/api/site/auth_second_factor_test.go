package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/recoverycode"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/authtoken"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

const secondStepPath = "/ui/session/second-factor"

type loginRes struct {
	Outcome   string `json:"outcome"`
	Challenge string `json:"challenge"`
}

const secondStepExpired = "the sign-in step expired, sign in again"

func TestPasswordAloneGivesAUserWithASecondFactorAChallengeAndNoSession(t *testing.T) {
	env := testhelper.Setup(t)
	form := &siteapi.SiteLoginInput{Email: fixtures.SecondFactorSamEmail, Password: fixtures.SecondFactorSamPassword}

	login, err := env.SiteAnonymous(t).SiteAuthSessionCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteLoginOutcomeChallenge, login.Response.Outcome)
	binding := signinChallengeBinding(t, env, fixtures.SecondFactorSamID)
	challenged, claims, err := signer(t).Parse(login.Response.Challenge.Value, authtoken.PurposeLoginChallenge,
		func(int64) (string, error) { return binding, nil })
	require.NoError(t, err, "the challenge stands against what Sam's is keyed to now")
	assert.Equal(t, int64(fixtures.SecondFactorSamID), challenged)
	assert.Equal(t, map[string]string{"method": users.LoginPassword}, claims)
	assert.False(t, login.SetCookie.Set, "no session before the second step")
}

// A success moves what a challenge is keyed to, so the challenge starts one session only
// (TestTheSecondStepRefusesAChallengeThatDoesNotStand holds the refusal of one whose key moved).
func TestTheSecondStepWithATOTPCodeStartsASessionAndIsAudited(t *testing.T) {
	now := time.Now()
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	binding := signinChallengeBinding(t, env, fixtures.SecondFactorSamID)
	form := &siteapi.SiteLoginSecondFactorInput{
		Challenge: signinChallenge(t, env, fixtures.SecondFactorSamID),
		Code:      testhelper.TOTPCode(t, fixtures.SamSecondFactorTotpSecret, now),
	}

	login, err := env.SiteAnonymous(t).SiteAuthSessionSecondFactorCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteLoginResult{Outcome: siteapi.SiteLoginOutcomeSession}, login.Response)
	session := signinSessionOf(t, env, login.SetCookie.Value)
	assert.Equal(t, signinSession{UserID: fixtures.SecondFactorSamID, Method: sessions.MethodSecondFactor}, session)
	after := signinChallengeBinding(t, env, fixtures.SecondFactorSamID)
	assert.NotEqual(t, binding, after, "the challenge is spent")
	logins := env.AuditEntries(t, fixtures.GlobexID, auditaction.UserLogin)
	targets := auditTargetIDs(logins)
	assert.Equal(t, []string{testhelper.ID(fixtures.SecondFactorSamID)}, targets)
}

// The form sends the code as typed (ADR 0206): the spaces around a pasted Recovery code are not
// part of it.
func TestTheSecondStepSpendsARecoveryCodeTypedWithSpacesAroundItAndIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	binding := signinChallengeBinding(t, env, fixtures.SecondFactorSamID)
	form := &siteapi.SiteLoginSecondFactorInput{
		Challenge: signinChallenge(t, env, fixtures.SecondFactorSamID),
		Code:      "  " + fixtures.SecondFactorSamRecoveryCode + " ",
	}

	login, err := env.SiteAnonymous(t).SiteAuthSessionSecondFactorCreate(t.Context(), form)

	require.NoError(t, err)
	session := signinSessionOf(t, env, login.SetCookie.Value)
	assert.Equal(t, signinSession{UserID: fixtures.SecondFactorSamID, Method: sessions.MethodSecondFactor}, session)
	spent, err := env.Unscoped.RecoveryCode.Query().Where(recoverycode.UserID(fixtures.SecondFactorSamID), recoverycode.UsedAtNotNil()).IDs(t.Context())
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{fixtures.SecondFactorSamRecoveryID, fixtures.SecondFactorSamSpentRecoveryID}, spent)
	after := signinChallengeBinding(t, env, fixtures.SecondFactorSamID)
	assert.NotEqual(t, binding, after, "the challenge is spent")
	uses := env.AuditEntries(t, fixtures.GlobexID, auditaction.UserRecoveryCodeUse)
	targets := auditTargetIDs(uses)
	assert.Equal(t, []string{testhelper.ID(fixtures.SecondFactorSamID)}, targets)
}

func TestTheSecondStepRefusesACodeThatDoesNotStand(t *testing.T) {
	env := testhelper.Setup(t)
	for name, code := range map[string]string{
		"wrong":                 "000000",
		"a spent Recovery code": fixtures.SecondFactorSamSpentRecoveryCode,
	} {
		t.Run(name, func(t *testing.T) {
			form := &siteapi.SiteLoginSecondFactorInput{Challenge: signinChallenge(t, env, fixtures.SecondFactorSamID), Code: code}

			_, err := env.SiteAnonymous(t).SiteAuthSessionSecondFactorCreate(t.Context(), form)

			refused := testhelper.SiteRefusal(t, err, http.StatusUnauthorized)
			assert.Equal(t, "the code is not valid", testhelper.SiteMessage(refused))
		})
	}
}

// Steve signed in with the code of this very time step (fixtures/second_factors.yml), so the code is
// spent though it is still current.
func TestTheSecondStepRefusesAReplayedTOTPCode(t *testing.T) {
	now := time.Date(2026, 3, 10, 9, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	form := &siteapi.SiteLoginSecondFactorInput{
		Challenge: signinChallenge(t, env, fixtures.SignetSpentSteveID),
		Code:      testhelper.TOTPCode(t, fixtures.SignetSteveSecondFactorTotpSecret, now),
	}

	_, err := env.SiteAnonymous(t).SiteAuthSessionSecondFactorCreate(t.Context(), form)

	refused := testhelper.SiteRefusal(t, err, http.StatusUnauthorized)
	assert.Equal(t, "the code is not valid", testhelper.SiteMessage(refused))
}

func TestTheSecondStepRefusesAnExpiredChallenge(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	challenge := signinChallenge(t, env, fixtures.SecondFactorSamID)
	clock.Advance(5*time.Minute + time.Second)
	form := &siteapi.SiteLoginSecondFactorInput{
		Challenge: challenge, Code: testhelper.TOTPCode(t, fixtures.SamSecondFactorTotpSecret, clock.Now()),
	}

	_, err := env.SiteAnonymous(t).SiteAuthSessionSecondFactorCreate(t.Context(), form)

	refused := testhelper.SiteRefusal(t, err, http.StatusUnauthorized)
	assert.Equal(t, secondStepExpired, testhelper.SiteMessage(refused))
}

// A challenge is keyed to the binding of its password step: once that moves, a fresh, never used code starts
// no session under it. A success moves it too (TestTheSecondStepWithATOTPCodeStartsASessionAndIsAudited,
// TestTheSecondStepSpendsARecoveryCodeTypedWithSpacesAroundItAndIsAudited).
func TestTheSecondStepRefusesAChallengeThatDoesNotStand(t *testing.T) {
	now := time.Now()
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	formerPassword, endedSessions := env.User(t, fixtures.SecondFactorSamID), env.User(t, fixtures.SecondFactorSamID)
	formerPassword.PasswordHash = "an-earlier-hash"
	endedSessions.SessionEpoch = -1
	for name, challenge := range map[string]string{
		"forged":                                 "not-a-challenge",
		"begun before the password was replaced": signinChallengeOf(t, env, formerPassword),
		"begun before every session was ended":   signinChallengeOf(t, env, endedSessions),
	} {
		t.Run(name, func(t *testing.T) {
			form := &siteapi.SiteLoginSecondFactorInput{
				Challenge: challenge, Code: testhelper.TOTPCode(t, fixtures.SamSecondFactorTotpSecret, now),
			}

			_, err := env.SiteAnonymous(t).SiteAuthSessionSecondFactorCreate(t.Context(), form)

			refused := testhelper.SiteRefusal(t, err, http.StatusUnauthorized)
			assert.Equal(t, secondStepExpired, testhelper.SiteMessage(refused))
		})
	}
}
