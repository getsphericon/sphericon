package server_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const (
	signupPath  = "/site/auth/sign-up"
	signupLimit = 5
)

func signupFrom(t *testing.T, env *testhelper.TestEnv, ip string) *http.Response {
	t.Helper()
	rec := postJSON(t, env, signupPath, `{}`, map[string]string{"X-Forwarded-For": "10.0.0.1, " + ip})
	return rec.Result()
}

func TestSignupAnswers429OnTheSixthRequestOfOneIP(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{SignupIP: signupLimit}))
	for i := range signupLimit {
		res := signupFrom(t, env, "203.0.113.7")
		require.NotEqual(t, http.StatusTooManyRequests, res.StatusCode, "request %d", i+1)
	}
	res := signupFrom(t, env, "203.0.113.7")
	require.Equal(t, http.StatusTooManyRequests, res.StatusCode)
	assert.Equal(t, "3600", res.Header.Get("Retry-After"))
	policies := testhelper.RateLimitItems(t, res.Header, "RateLimit-Policy")
	assert.Equal(t, map[string]map[string]int{"signup": {"q": signupLimit, "w": 3600}}, policies)

	other := signupFrom(t, env, "203.0.113.8")
	assert.NotEqual(t, http.StatusTooManyRequests, other.StatusCode, "another IP has its own budget")
}

func TestSignupIsNotLimitedByTheHumanLimit(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{Human: 1}))
	for range 5 {
		res := signupFrom(t, env, "203.0.113.7")
		require.NotEqual(t, http.StatusTooManyRequests, res.StatusCode)
	}
}

func TestAZeroSignupLimitNeverThrottles(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{SignupIP: 0}))
	for range 20 {
		res := signupFrom(t, env, "203.0.113.7")
		require.NotEqual(t, http.StatusTooManyRequests, res.StatusCode)
	}
}
