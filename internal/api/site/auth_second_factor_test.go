package site_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	siteapi "github.com/getsphericon/sphericon/gen/site"

	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const secondStepPath = "/site/session/second-factor"

type loginRes struct {
	Outcome   string `json:"outcome"`
	Challenge string `json:"challenge"`
}

// twoStepEnv is a test env on a clock the test moves, for Sam (an active Second factor).
type twoStepEnv struct {
	env   *testhelper.TestEnv
	clock *testhelper.Clock
}

func newTwoStepEnv(t *testing.T, opts ...testhelper.Option) *twoStepEnv {
	t.Helper()
	c := testhelper.NewClock(time.Now())
	return &twoStepEnv{env: testhelper.Setup(t, append([]testhelper.Option{testhelper.WithClock(c.Now)}, opts...)...), clock: c}
}

// challenge passes Sam's password step and returns the challenge it answers with.
func (s *twoStepEnv) challenge(t *testing.T) string {
	t.Helper()
	rec := postLogin(t, s.env, fixtures.SecondFactorSamEmail, fixtures.SecondFactorSamPassword)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var res loginRes
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
	require.Equal(t, "challenge", res.Outcome)
	require.NotEmpty(t, res.Challenge)
	return res.Challenge
}

// code is Sam's authenticator code at the env clock.
func (s *twoStepEnv) code(t *testing.T) string {
	t.Helper()
	c, err := totp.GenerateCode(fixtures.SamSecondFactorTotpSecret, s.clock.Now())
	require.NoError(t, err)
	return c
}

func TestPasswordAloneGivesAUserWithASecondFactorAChallengeAndNoSession(t *testing.T) {
	s := newTwoStepEnv(t)
	rec := postLogin(t, s.env, fixtures.SecondFactorSamEmail, fixtures.SecondFactorSamPassword)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.Nil(t, sessionCookie(rec.Result()), "no session before the second step")
	var res loginRes
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
	assert.Equal(t, "challenge", res.Outcome)
	assert.NotEmpty(t, res.Challenge)
}

func TestTheSecondStepWithATOTPCodeStartsASessionAndIsAudited(t *testing.T) {
	s := newTwoStepEnv(t)
	rec := secondStepStatus(t, s.env, s.challenge(t), s.code(t))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.JSONEq(t, `{"outcome":"session"}`, rec.Body.String())
	cookie := sessionCookie(rec.Result())
	require.NotNil(t, cookie)
	status := workspacesStatus(t, s.env, cookie.Value)
	assert.Equal(t, http.StatusOK, status, "the cookie authorizes /site")

	logins := entriesNamed(t, s.env, fixtures.OwnerJaneEmail, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), events.ActionUserLogin)
	loginTargets := auditTargetIDs(logins)
	assert.Equal(t, []string{testhelper.ID(fixtures.SecondFactorSamID)}, loginTargets)
}

func TestTheSecondStepRejectsAWrongCodeWithoutASession(t *testing.T) {
	s := newTwoStepEnv(t)
	rec := secondStepStatus(t, s.env, s.challenge(t), "000000")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Nil(t, sessionCookie(rec.Result()))
}

func TestAReplayedTOTPCodeIsRejected(t *testing.T) {
	s := newTwoStepEnv(t)
	code := s.code(t)
	first := secondStepStatus(t, s.env, s.challenge(t), code)
	require.Equal(t, http.StatusOK, first.Code)

	rec := secondStepStatus(t, s.env, s.challenge(t), code)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Nil(t, sessionCookie(rec.Result()))
}

func TestARecoveryCodeWorksOnceAndIsAudited(t *testing.T) {
	s := newTwoStepEnv(t)
	first := secondStepStatus(t, s.env, s.challenge(t), fixtures.SecondFactorSamRecoveryCode)
	require.Equal(t, http.StatusOK, first.Code)
	again := secondStepStatus(t, s.env, s.challenge(t), fixtures.SecondFactorSamRecoveryCode)
	assert.Equal(t, http.StatusUnauthorized, again.Code)
	spent := secondStepStatus(t, s.env, s.challenge(t), fixtures.SecondFactorSamSpentRecoveryCode)
	assert.Equal(t, http.StatusUnauthorized, spent.Code)

	uses := entriesNamed(t, s.env, fixtures.OwnerJaneEmail, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), events.ActionUserRecoveryCodeUse)
	useTargets := auditTargetIDs(uses)
	assert.Equal(t, []string{testhelper.ID(fixtures.SecondFactorSamID)}, useTargets)
}

// The form sends the code as typed (ADR 0206): the spaces around a pasted Recovery code are not
// part of it.
func TestARecoveryCodeIsTakenWithTheSpacesAroundIt(t *testing.T) {
	s := newTwoStepEnv(t)

	rec := secondStepStatus(t, s.env, s.challenge(t), "  "+fixtures.SecondFactorSamRecoveryCode+" ")

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestAnExpiredChallengeIsRejected(t *testing.T) {
	s := newTwoStepEnv(t)
	challenge := s.challenge(t)
	s.clock.Advance(5*time.Minute + time.Second)
	rec := secondStepStatus(t, s.env, challenge, s.code(t))
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestAChallengeWorksOnlyOnce(t *testing.T) {
	t.Run("after a TOTP success", func(t *testing.T) {
		s := newTwoStepEnv(t)
		challenge := s.challenge(t)
		first := secondStepStatus(t, s.env, challenge, s.code(t))
		require.Equal(t, http.StatusOK, first.Code)
		s.clock.Advance(time.Minute) // a fresh, never-used code
		again := secondStepStatus(t, s.env, challenge, s.code(t))
		assert.Equal(t, http.StatusUnauthorized, again.Code)
	})
	t.Run("after a Recovery code success", func(t *testing.T) {
		s := newTwoStepEnv(t)
		challenge := s.challenge(t)
		first := secondStepStatus(t, s.env, challenge, fixtures.SecondFactorSamRecoveryCode)
		require.Equal(t, http.StatusOK, first.Code)
		again := secondStepStatus(t, s.env, challenge, s.code(t))
		assert.Equal(t, http.StatusUnauthorized, again.Code)
	})
}

func TestAForgedChallengeIsRejected(t *testing.T) {
	s := newTwoStepEnv(t)
	rec := secondStepStatus(t, s.env, "not-a-challenge", s.code(t))
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestUsersWithoutASecondFactorKeepTheOneStepLogin(t *testing.T) {
	s := newTwoStepEnv(t)
	rec := postLogin(t, s.env, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"outcome":"session"}`, rec.Body.String())
	assert.NotNil(t, sessionCookie(rec.Result()))
	logins := entriesNamed(t, s.env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), events.ActionUserLogin)
	loginTargets := auditTargetIDs(logins)
	assert.Equal(t, []string{testhelper.ID(fixtures.OwnerJohnID)}, loginTargets)
}
