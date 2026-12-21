package server_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/telemetry"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const humanLimit = 3

// humanEndpoints are the public, human-driven site endpoints the "human" policy
// covers (ADR 0025). Each one is its own bucket per IP.
var humanEndpoints = map[string]string{
	"reset password":  "PUT /site/password",
	"resend":          "POST /site/verification-emails",
	"verify email":    "POST /site/email-verifications",
	"invitation":      "POST /site/invitations/some-token/accept",
	"consent confirm": "POST /site/confirmations/some-token",
}

// sendEndpoint sends one JSON request to an endpoint of humanEndpoints, written "METHOD /path".
func sendEndpoint(t *testing.T, env *testhelper.TestEnv, endpoint, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	method, path, _ := strings.Cut(endpoint, " ")
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return env.Serve(req)
}

// getHuman sends one GET through the composed server.
func getHuman(t *testing.T, env *testhelper.TestEnv, path string) *httptest.ResponseRecorder {
	t.Helper()
	return env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
}

// The public Invitation lookup is a GET, so it has its own check (ADR 0237).
func TestTheInvitationLookupAnswers429OverTheHumanLimit(t *testing.T) {
	env := testhelper.Setup(t, withHumanLimit(humanLimit))
	for i := range humanLimit {
		rec := getHuman(t, env, "/site/invitations/some-token")
		require.NotEqual(t, http.StatusTooManyRequests, rec.Code, "request %d", i+1)
	}
	rec := getHuman(t, env, "/site/invitations/some-token")
	require.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.Equal(t, "60", rec.Header().Get("Retry-After"))
}

// postJSON sends one JSON POST through the composed server.
func postJSON(t *testing.T, env *testhelper.TestEnv, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return env.Serve(req)
}

func withHumanLimit(limit int) testhelper.Option {
	return testhelper.WithRateLimits(config.RateLimits{Human: limit})
}

func TestHumanEndpointsAnswer429OverTheLimit(t *testing.T) {
	for name, endpoint := range humanEndpoints {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, withHumanLimit(humanLimit))
			for i := range humanLimit {
				rec := sendEndpoint(t, env, endpoint, `{}`, nil)
				require.NotEqual(t, http.StatusTooManyRequests, rec.Code, "request %d", i+1)
			}
			rec := sendEndpoint(t, env, endpoint, `{}`, nil)
			require.Equal(t, http.StatusTooManyRequests, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			var refusal siteapi.SiteError
			require.NoError(t, refusal.UnmarshalJSON(rec.Body.Bytes()))
			assert.Empty(t, refusal.Fields)
			assert.NotEmpty(t, refusal.Form.Value)
			assert.Equal(t, int32(60), refusal.RetryAfter.Value)
			assert.Equal(t, "60", rec.Header().Get("Retry-After"))
			policies := testhelper.RateLimitItems(t, rec.Header(), "RateLimit-Policy")
			assert.Equal(t, map[string]map[string]int{"human": {"q": humanLimit, "w": 60}}, policies)
			limits := testhelper.RateLimitItems(t, rec.Header(), "RateLimit")
			assert.Equal(t, 0, limits["human"]["a"])
			testhelper.AssertNoLegacyRateLimitHeaders(t, rec.Header())
		})
	}
}

func TestHumanLimitKeysOnTheTrustedProxyHopNotASpoofedHeader(t *testing.T) {
	env := testhelper.Setup(t, withHumanLimit(humanLimit))
	endpoint := humanEndpoints["reset password"]
	// The client rotates the left-hand X-Forwarded-For entry; the trusted proxy
	// appended the real address (rightmost), so every request is the same caller.
	for i := range humanLimit {
		rec := sendEndpoint(t, env, endpoint, `{}`, map[string]string{"X-Forwarded-For": "10.0.0." + strconv.Itoa(i) + ", 203.0.113.7"})
		require.NotEqual(t, http.StatusTooManyRequests, rec.Code)
	}
	rec := sendEndpoint(t, env, endpoint, `{}`, map[string]string{"X-Forwarded-For": "10.9.9.9, 203.0.113.7"})
	assert.Equal(t, http.StatusTooManyRequests, rec.Code)

	// A different address behind the proxy has its own budget.
	other := sendEndpoint(t, env, endpoint, `{}`, map[string]string{"X-Forwarded-For": "10.9.9.9, 203.0.113.8"})
	assert.NotEqual(t, http.StatusTooManyRequests, other.Code)
}

func TestAZeroLimitNeverThrottles(t *testing.T) {
	env := testhelper.Setup(t, withHumanLimit(0))
	for range 200 {
		rec := sendEndpoint(t, env, humanEndpoints["reset password"], `{}`, nil)
		require.NotEqual(t, http.StatusTooManyRequests, rec.Code)
	}
}

func TestOperationalEndpointsAreNeverLimited(t *testing.T) {
	env := testhelper.Setup(t, withHumanLimit(1))
	for _, path := range []string{"/healthz", "/readyz", "/metrics", "/hooks/" + fixtures.IntegrationAcmeSesIngestKey} {
		for range 5 {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
			rec := env.Serve(req)
			require.NotEqual(t, http.StatusTooManyRequests, rec.Code, path)
		}
	}
}

func TestARejectionCarriesCORSHeaders(t *testing.T) {
	env := testhelper.Setup(t, withHumanLimit(1), testhelper.WithConfig(func(c *config.Config) {
		c.CORSOrigins = []string{"https://app.example"}
	}))
	headers := map[string]string{"Origin": "https://app.example"}
	sendEndpoint(t, env, humanEndpoints["reset password"], `{}`, headers)
	rec := sendEndpoint(t, env, humanEndpoints["reset password"], `{}`, headers)
	require.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.Equal(t, "https://app.example", rec.Header().Get("Access-Control-Allow-Origin"))
}

// The generated site client types the 429, so a caller needs no string matching: the problem
// repeats the wait (the rate limit headers are asserted on the raw answer above).
func TestTheGeneratedClientTypesTheRateLimitResponse(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{SignupIP: 1}))
	client := env.SiteAnonymous(t)
	input := &siteapi.SiteSignUpInput{Name: "Eve", Email: "eve@example.test", Password: siteapi.NewOptString("eve-password-1"), SignupItems: testhelper.RequiredSignupAnswers()}

	// test writes: the sign-up calls are the requests the rate limit counts and refuses
	_, err := client.SiteAuthSignUpsCreate(t.Context(), input)
	require.NoError(t, err)
	// test writes: the sign-up calls are the requests the rate limit counts and refuses
	_, err = client.SiteAuthSignUpsCreate(t.Context(), input)
	var limited *siteapi.SiteErrorStatusCodeWithHeaders
	require.ErrorAs(t, err, &limited, "expected the IP wait")
	assert.Equal(t, siteapi.NewOptInt32(3600), limited.RetryAfter)
	assert.Equal(t, siteapi.NewOptInt32(3600), limited.Response.RetryAfter)
	assert.Equal(t, http.StatusTooManyRequests, limited.StatusCode)
	assert.Equal(t, siteapi.OptTimestamp{}, limited.Response.NextRequestAt)
}

func TestARejectionIsCountedByPolicyAndLoggedWithoutTheEmail(t *testing.T) {
	logs := testhelper.CaptureJSONLogs(t)
	testhelper.InstallOtel(t, func(ctx context.Context) (func(context.Context) error, error) {
		return telemetry.Setup(ctx, &config.Config{OtelServiceName: "sphericon-test"}, "test", telemetry.BuildInfo{})
	})

	env := testhelper.Setup(t, withHumanLimit(1))
	body := `{"name":"Eve","email":"eve@leak.example","password":"hunter2hunter2"}`
	sendEndpoint(t, env, humanEndpoints["reset password"], body, nil)
	rec := sendEndpoint(t, env, humanEndpoints["reset password"], body, nil)
	require.Equal(t, http.StatusTooManyRequests, rec.Code)

	scrape := httptest.NewRecorder()
	telemetry.MetricsHandler().ServeHTTP(scrape, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil))
	assert.Regexp(t, `ratelimit_rejected_total\{[^}]*policy="human"[^}]*\} 1`, scrape.Body.String())

	assert.Contains(t, logs.String(), `"level":"WARN"`)
	assert.Contains(t, logs.String(), `"policy":"human"`)
	assert.NotContains(t, logs.String(), "eve@leak.example")
}
