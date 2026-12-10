package server_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const (
	apiMe       = "/api/v1/auth/me"
	badBearer   = "omtk_deadbeef_invalidsecret"
	guesserAddr = "203.0.113.50"
)

func getAPI(t *testing.T, env *testhelper.TestEnv, bearer string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, apiMe, nil)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return env.Serve(req)
}

func anchorBearer() string {
	return credentials.APIToken.Value(fixtures.AnchorTokenPrefix, fixtures.AnchorTokenSecret)
}

// remaining is the quota of the Workspace's steady window still available after rec, as its
// RateLimit header says.
func remaining(t *testing.T, rec *httptest.ResponseRecorder) int {
	t.Helper()
	limits := testhelper.RateLimitItems(t, rec.Header(), "RateLimit")
	return limits["api"]["a"]
}

func TestAPIAnswers429OverTheSteadyWindow(t *testing.T) {
	const limit = 3
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{APIPerMinute: limit}))
	for i := range limit {
		rec := getAPI(t, env, anchorBearer(), nil)
		require.Equal(t, http.StatusOK, rec.Code, "request %d", i+1)
	}
	rec := getAPI(t, env, anchorBearer(), nil)
	require.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))
	assert.Contains(t, rec.Body.String(), `"status":429`)
	assert.Equal(t, "60", rec.Header().Get("Retry-After"))
	policies := testhelper.RateLimitItems(t, rec.Header(), "RateLimit-Policy")
	assert.Equal(t, map[string]map[string]int{"api": {"q": limit, "w": 60}}, policies)
	limits := testhelper.RateLimitItems(t, rec.Header(), "RateLimit")
	assert.Equal(t, 0, limits["api"]["a"])
	testhelper.AssertNoLegacyRateLimitHeaders(t, rec.Header())
}

func TestAPIAnswers429OverTheBurstWindow(t *testing.T) {
	const burst = 3
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{APIBurst: burst, APIPerMinute: 1000}))
	for i := range burst {
		served := getAPI(t, env, anchorBearer(), nil)
		require.Equal(t, http.StatusOK, served.Code, "request %d", i+1)
	}
	rec := getAPI(t, env, anchorBearer(), nil)
	require.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.Equal(t, "1", rec.Header().Get("Retry-After"))
	limits := testhelper.RateLimitItems(t, rec.Header(), "RateLimit")
	assert.Equal(t, 0, limits["api-burst"]["a"])
}

func TestSuccessfulResponsesCarryTheRateLimitHeaders(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{APIBurst: 20, APIPerMinute: 600}))
	rec := getAPI(t, env, anchorBearer(), nil)
	require.Equal(t, http.StatusOK, rec.Code)
	policies := testhelper.RateLimitItems(t, rec.Header(), "RateLimit-Policy")
	assert.Equal(t, map[string]map[string]int{"api-burst": {"q": 20, "w": 1}, "api": {"q": 600, "w": 60}}, policies)
	limits := testhelper.RateLimitItems(t, rec.Header(), "RateLimit")
	assert.Equal(t, 19, limits["api-burst"]["a"])
	assert.Equal(t, 599, limits["api"]["a"])
	assert.LessOrEqual(t, limits["api"]["w"], 60, "the steady window resets within its length")
	assert.Empty(t, rec.Header().Get("Retry-After"))
	testhelper.AssertNoLegacyRateLimitHeaders(t, rec.Header())
}

// The contract declares RateLimit and RateLimit-Policy on every success response, which makes ogen
// wrap the handlers' answers; a handler leaves both headers unset, so the rate-limit middleware's
// values reach the client whatever the shape of the answer (ADR 0222).
func TestEverySuccessShapeKeepsTheRateLimitHeadersOfTheMiddleware(t *testing.T) {
	for _, tc := range []struct {
		name, method, path, body string
		scope                    apitokens.Scope
		status                   int
	}{
		{"a bare body", http.MethodGet, "/api/v1/attention", "", apitokens.ScopeAttentionRead, http.StatusOK},
		{"a list", http.MethodGet, "/api/v1/contacts", "", apitokens.ScopeContactsRead, http.StatusOK},
		{"a create with its ETag and Location", http.MethodPost, "/api/v1/contacts", `{"email":"ratelimit-headers@example.test"}`, apitokens.ScopeContactsWrite, http.StatusCreated},
		{"an empty answer", http.MethodDelete, "/api/v1/captured-messages", "", apitokens.ScopeCapturedMessagesWrite, http.StatusNoContent},
		{"a stream", http.MethodGet, "/api/v1/export/events", "", apitokens.ScopeExportRead, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{APIBurst: 50, APIPerMinute: 600}))
			req := httptest.NewRequestWithContext(t.Context(), tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Authorization", "Bearer "+env.ScopedBearer(t, tc.scope))
			req.Header.Set("Content-Type", "application/json")
			rec := env.Serve(req)
			require.Equal(t, tc.status, rec.Code, rec.Body.String())
			policies := testhelper.RateLimitItems(t, rec.Header(), "RateLimit-Policy")
			assert.Equal(t, map[string]map[string]int{"api-burst": {"q": 50, "w": 1}, "api": {"q": 600, "w": 60}}, policies)
			limits := testhelper.RateLimitItems(t, rec.Header(), "RateLimit")
			assert.Equal(t, 49, limits["api-burst"]["a"])
			assert.Equal(t, 599, limits["api"]["a"])
			testhelper.AssertNoLegacyRateLimitHeaders(t, rec.Header())
		})
	}
}

func TestTokensOfOneWorkspaceShareTheBudgetAndAnotherWorkspaceIsUnaffected(t *testing.T) {
	const limit = 2
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{APIPerMinute: limit}))
	second := env.ScopedBearer(t, apitokens.ScopeContactsRead)
	globex := env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeContactsRead)

	anchorServed := getAPI(t, env, anchorBearer(), nil)
	require.Equal(t, http.StatusOK, anchorServed.Code)
	secondServed := getAPI(t, env, second, nil)
	require.Equal(t, http.StatusOK, secondServed.Code)
	anchorRefused := getAPI(t, env, anchorBearer(), nil)
	assert.Equal(t, http.StatusTooManyRequests, anchorRefused.Code)
	secondRefused := getAPI(t, env, second, nil)
	assert.Equal(t, http.StatusTooManyRequests, secondRefused.Code)

	globexServed := getAPI(t, env, globex, nil)
	assert.Equal(t, http.StatusOK, globexServed.Code)
}

func whoami(session *mcp.ClientSession) error {
	_, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "whoami"})
	return err
}

func TestMCPAndAPIDrawFromOneBudgetAndAnMCPCallCostsOne(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{APIPerMinute: 30}))
	session := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead))

	before := getAPI(t, env, anchorBearer(), nil)
	require.Equal(t, http.StatusOK, before.Code)
	require.NoError(t, whoami(session))
	after := getAPI(t, env, anchorBearer(), nil)
	require.Equal(t, http.StatusOK, after.Code)

	// One MCP tool call is one HTTP request (it is authenticated again in-process
	// by /api and by the send lock, but charged once), plus the second /api call.
	remainingBefore := remaining(t, before)
	remainingAfter := remaining(t, after)
	assert.Equal(t, 2, remainingBefore-remainingAfter)
}

// spendBudget calls the API until a call is refused with 429 (or attempts calls have been made) and
// returns the last answer.
func spendBudget(t *testing.T, env *testhelper.TestEnv, attempts int) *httptest.ResponseRecorder {
	t.Helper()
	var rec *httptest.ResponseRecorder
	for range attempts {
		if rec = getAPI(t, env, anchorBearer(), nil); rec.Code == http.StatusTooManyRequests {
			break
		}
	}
	return rec
}

func TestMCPAnswers429WhenTheWorkspaceBudgetIsSpent(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{APIPerMinute: 8}))
	session := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead))

	rec := spendBudget(t, env, 20)
	require.Equal(t, http.StatusTooManyRequests, rec.Code)
	require.Error(t, whoami(session))
}

func TestFailedBearerAuthenticationsArePerIPLimitedAndSuccessesAreNotCounted(t *testing.T) {
	const limit = 3
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{FailedAuth: limit}))
	from := func(ip string) map[string]string { return map[string]string{"X-Forwarded-For": ip} }

	for range 10 {
		served := getAPI(t, env, anchorBearer(), from(guesserAddr))
		require.Equal(t, http.StatusOK, served.Code)
	}
	for i := range limit {
		failed := getAPI(t, env, badBearer, from(guesserAddr))
		require.Equal(t, http.StatusUnauthorized, failed.Code, "failure %d", i+1)
	}
	rec := getAPI(t, env, badBearer, from(guesserAddr))
	require.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.NotEmpty(t, rec.Header().Get("Retry-After"))
	policies := testhelper.RateLimitItems(t, rec.Header(), "RateLimit-Policy")
	assert.Equal(t, map[string]map[string]int{"failed-auth": {"q": limit, "w": 60}}, policies)
	limits := testhelper.RateLimitItems(t, rec.Header(), "RateLimit")
	assert.Equal(t, 0, limits["failed-auth"]["a"])
	testhelper.AssertNoLegacyRateLimitHeaders(t, rec.Header())

	// The guesser is cut off even with a good token; another address is not.
	guesser := getAPI(t, env, anchorBearer(), from(guesserAddr))
	assert.Equal(t, http.StatusTooManyRequests, guesser.Code)
	other := getAPI(t, env, anchorBearer(), from("203.0.113.51"))
	assert.Equal(t, http.StatusOK, other.Code)
}

func postMCP(t *testing.T, env *testhelper.TestEnv, bearer string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, testhelper.MCPEndpoint, nil)
	req.Header.Set("Authorization", "Bearer "+bearer)
	return env.Serve(req)
}

func TestFailedMCPAuthenticationsAreLimitedToo(t *testing.T) {
	const limit = 2
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{FailedAuth: limit}))
	for range limit {
		failed := postMCP(t, env, badBearer)
		require.Equal(t, http.StatusUnauthorized, failed.Code)
	}
	rec := postMCP(t, env, badBearer)
	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
}

func TestAZeroAPILimitNeverThrottles(t *testing.T) {
	env := testhelper.Setup(t)
	for range 50 {
		served := getAPI(t, env, anchorBearer(), nil)
		require.Equal(t, http.StatusOK, served.Code)
	}
	rec := getAPI(t, env, anchorBearer(), nil)
	assert.Empty(t, rec.Header().Get("Ratelimit"))
	assert.Empty(t, rec.Header().Get("Ratelimit-Policy"))
}

// The generated external client types the 429, so a caller needs no string matching: the problem
// repeats the wait (the rate limit headers are asserted on the raw answer above).
func TestTheGeneratedExternalClientTypesTheRateLimitResponse(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{APIPerMinute: 1}))
	client := env.ExternalAnchor(t)

	_, err := client.AuthMeGet(t.Context())
	require.NoError(t, err)
	_, err = client.AuthMeGet(t.Context())

	limited := testhelper.ExternalRefusal(t, err, http.StatusTooManyRequests)
	assert.Equal(t, int32(60), limited.RetryAfter.Value)
	assert.Equal(t, int32(http.StatusTooManyRequests), limited.Status.Value)
}
