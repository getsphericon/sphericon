package server_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/authattempt"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const (
	loginPath     = "/ui/session"
	loginFailures = 5
	// An address no account has.
	unknownLoginEmail = "nobody@nowhere.test"
)

func loginEnv(t *testing.T, ipLimit int) (*testhelper.TestEnv, *testhelper.Clock) {
	t.Helper()
	c := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t,
		testhelper.WithClock(c.Now),
		testhelper.WithRateLimits(config.RateLimits{LoginFailures: loginFailures, LoginIP: ipLimit}))
	return env, c
}

func login(t *testing.T, env *testhelper.TestEnv, user, password string) *httptest.ResponseRecorder {
	t.Helper()
	return postJSON(t, env, loginPath, testhelper.JSONOf(t, &siteapi.SiteLoginInput{Email: user, Password: password}), nil)
}

func failLogins(t *testing.T, env *testhelper.TestEnv, user string, times int) {
	t.Helper()
	for i := range times {
		rec := login(t, env, user, "wrong-password")
		require.Equal(t, http.StatusUnauthorized, rec.Code, "failure %d", i+1)
	}
}

func TestLoginAnswers429AfterTheConfiguredFailuresEvenWithTheRightPassword(t *testing.T) {
	env, _ := loginEnv(t, 0)
	failLogins(t, env, fixtures.OwnerJohnEmail, loginFailures)

	for name, password := range map[string]string{"wrong": "wrong-password", "correct": fixtures.OwnerJohnPassword} {
		rec := login(t, env, fixtures.OwnerJohnEmail, password)
		require.Equal(t, http.StatusTooManyRequests, rec.Code, name)
		assert.Equal(t, "1", rec.Header().Get("Retry-After"), name)
		limits := testhelper.RateLimitItems(t, rec.Header(), "RateLimit")
		assert.Equal(t, map[string]map[string]int{"login-account": {"a": 0, "w": 1}}, limits, name)
		assert.Contains(t, rec.Header().Get("Content-Type"), "application/json")
		var body struct {
			RetryAfter int `json:"retryAfter"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, 1, body.RetryAfter)
		assert.Empty(t, jwtOf(rec), "a correct password during the delay must not log in")
	}
}

func TestLoginWorksAgainOnceTheDelayHasPassedAndResetsTheCounter(t *testing.T) {
	env, clock := loginEnv(t, 0)
	failLogins(t, env, fixtures.OwnerJohnEmail, loginFailures)
	clock.Advance(2 * time.Second)

	rec := login(t, env, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.NotEmpty(t, jwtOf(rec))

	counted, err := env.DB.AuthAttempt.Query().Where(authattempt.Email(fixtures.OwnerJohnEmail)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, counted, "a success resets the counter")
}

func TestASuccessBeforeTheThresholdResetsTheCounter(t *testing.T) {
	env, _ := loginEnv(t, 0)
	failLogins(t, env, fixtures.OwnerJohnEmail, loginFailures-1)
	first := login(t, env, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword)
	require.Equal(t, http.StatusOK, first.Code)
	failLogins(t, env, fixtures.OwnerJohnEmail, loginFailures-1)
	second := login(t, env, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword)
	assert.Equal(t, http.StatusOK, second.Code)
}

func TestUnknownEmailsThrottleLikeKnownOnesAndLeaveRows(t *testing.T) {
	env, clock := loginEnv(t, 0)
	failLogins(t, env, unknownLoginEmail, loginFailures)
	rec := login(t, env, unknownLoginEmail, "whatever")
	assert.Equal(t, http.StatusTooManyRequests, rec.Code)

	row, err := env.DB.AuthAttempt.Query().Where(authattempt.Email(unknownLoginEmail)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, loginFailures, row.Failures)

	// A counter deep into its delay (fixture) answers 429 straight away: on the fixtures' clock, as
	// its delay counts from the instant they were loaded.
	clock.Set(env.FixturesNow())
	ghost := login(t, env, fixtures.GhostLoginAttemptEmail, "whatever")
	assert.Equal(t, http.StatusTooManyRequests, ghost.Code)
}

func TestLoginIsLimitedPerIPAcrossAccounts(t *testing.T) {
	const ipLimit = 3
	env, _ := loginEnv(t, ipLimit)
	for i := range ipLimit {
		rec := login(t, env, fmt.Sprintf("spray%d@nowhere.test", i), "x")
		require.Equal(t, http.StatusUnauthorized, rec.Code)
	}
	rec := login(t, env, "spray-last@nowhere.test", "x")
	require.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.NotEmpty(t, rec.Header().Get("Retry-After"))

	other := postJSON(t, env, loginPath, `{"email":"a@nowhere.test","password":"x"}`, map[string]string{"X-Forwarded-For": "203.0.113.9"})
	assert.Equal(t, http.StatusUnauthorized, other.Code, "another address has its own budget")
}

func TestDisabledLoginLimitsNeverThrottle(t *testing.T) {
	env := testhelper.Setup(t)
	failLogins(t, env, fixtures.OwnerJohnEmail, loginFailures+3)
	rec := login(t, env, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func jwtOf(rec *httptest.ResponseRecorder) string {
	for _, c := range rec.Result().Cookies() {
		if c.Name == "JWT" {
			return c.Value
		}
	}
	return ""
}

// samChallenge passes Sam's password step (he has a Second factor) and returns the
// challenge.
func samChallenge(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	rec := login(t, env, fixtures.SecondFactorSamEmail, fixtures.SecondFactorSamPassword)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var res struct {
		Challenge string `json:"challenge"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
	require.NotEmpty(t, res.Challenge)
	return res.Challenge
}

func secondStep(t *testing.T, env *testhelper.TestEnv, challenge, code string) *httptest.ResponseRecorder {
	t.Helper()
	return postJSON(t, env, "/ui/session/second-factor", testhelper.JSONOf(t, &siteapi.SiteLoginSecondFactorInput{Challenge: challenge, Code: code}), nil)
}

func TestWrongSecondStepCodesFeedTheLoginThrottle(t *testing.T) {
	env, clock := loginEnv(t, 0)
	challenge := samChallenge(t, env)
	for i := range loginFailures {
		wrong := secondStep(t, env, challenge, "000000")
		require.Equal(t, http.StatusUnauthorized, wrong.Code, "failure %d", i+1)
	}

	good, err := totp.GenerateCode(fixtures.SamSecondFactorTotpSecret, clock.Now())
	require.NoError(t, err)
	rec := secondStep(t, env, challenge, good)
	assert.Equal(t, http.StatusTooManyRequests, rec.Code, "a correct code during the delay must not log in")
	assert.Empty(t, jwtOf(rec))
	password := login(t, env, fixtures.SecondFactorSamEmail, fixtures.SecondFactorSamPassword)
	assert.Equal(t, http.StatusTooManyRequests, password.Code, "one counter for both steps")
}

// Knowing the password must not buy a fresh round of code guesses: the password
// step does not reset the counter of a User with a Second factor.
func TestThePasswordStepDoesNotResetSecondStepFailures(t *testing.T) {
	env, _ := loginEnv(t, 0)
	for i := range loginFailures - 1 {
		challenge := samChallenge(t, env)
		wrong := secondStep(t, env, challenge, "000000")
		require.Equal(t, http.StatusUnauthorized, wrong.Code, "failure %d", i+1)
	}
	challenge := samChallenge(t, env)
	wrong := secondStep(t, env, challenge, "000000")
	require.Equal(t, http.StatusUnauthorized, wrong.Code)
	rec := login(t, env, fixtures.SecondFactorSamEmail, fixtures.SecondFactorSamPassword)
	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
}

func TestASuccessfulSecondStepResetsTheCounter(t *testing.T) {
	env, clock := loginEnv(t, 0)
	challenge := samChallenge(t, env)
	for range loginFailures - 1 {
		wrong := secondStep(t, env, challenge, "000000")
		require.Equal(t, http.StatusUnauthorized, wrong.Code)
	}
	good, err := totp.GenerateCode(fixtures.SamSecondFactorTotpSecret, clock.Now())
	require.NoError(t, err)
	rec := secondStep(t, env, challenge, good)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.NotEmpty(t, jwtOf(rec))

	counted, err := env.DB.AuthAttempt.Query().Where(authattempt.Email(fixtures.SecondFactorSamEmail)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, counted)
}

func TestTheSecondStepSharesThePerIPLoginCap(t *testing.T) {
	const ipLimit = 2
	env, _ := loginEnv(t, ipLimit)
	for range ipLimit {
		forged := secondStep(t, env, "forged", "000000")
		require.Equal(t, http.StatusUnauthorized, forged.Code)
	}
	rec := secondStep(t, env, "forged", "000000")
	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
}

// A session holder proving the password to manage the Second factor guesses the same
// password as a login does: wrong ones feed the account's Login throttle, and while
// its delay runs even the right one answers 429.
func TestSecondFactorPasswordChecksFeedTheLoginThrottle(t *testing.T) {
	env, _ := loginEnv(t, 0)
	cookie := map[string]string{"Cookie": "JWT=" + env.SiteToken(t, fixtures.SecondFactorSamEmail, nil)}
	regenerate := func(password string) int {
		return postJSON(t, env, "/ui/me/second-factor/recovery-codes",
			testhelper.JSONOf(t, &siteapi.SiteRecoveryCodesInput{CurrentPassword: siteapi.NewOptString(password), Code: fixtures.SecondFactorSamRecoveryCode}), cookie).Code
	}
	for i := range loginFailures {
		require.Equal(t, http.StatusForbidden, regenerate("wrong-password"), "failure %d", i+1)
	}

	assert.Equal(t, http.StatusTooManyRequests, regenerate(fixtures.SecondFactorSamPassword))
	for _, call := range []struct{ method, path, body string }{
		{http.MethodDelete, "/ui/me/second-factor", testhelper.JSONOf(t, &siteapi.SiteSecondFactorDisableInput{CurrentPassword: siteapi.NewOptString(fixtures.SecondFactorSamPassword), Code: fixtures.SecondFactorSamRecoveryCode})},
		{http.MethodPost, "/ui/me/second-factor/enrollment", testhelper.JSONOf(t, &siteapi.SiteSecondFactorStartInput{CurrentPassword: siteapi.NewOptString(fixtures.SecondFactorSamPassword)})},
	} {
		req := httptest.NewRequestWithContext(t.Context(), call.method, call.path, strings.NewReader(call.body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Cookie", cookie["Cookie"])
		rec := env.Serve(req)
		assert.Equal(t, http.StatusTooManyRequests, rec.Code, call.path)
	}
	rec := login(t, env, fixtures.SecondFactorSamEmail, fixtures.SecondFactorSamPassword)
	assert.Equal(t, http.StatusTooManyRequests, rec.Code, "one counter with the login")
}
