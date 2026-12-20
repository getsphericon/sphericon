package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The proof-of-work of a Form submit rests on the /collect budgets (ADR 0088): the Form host's
// challenge and submit spend the per-IP and the per-Workspace /collect budget, and are refused with
// the answer /collect gives once one is spent.

func TestFormRequestsFromAnAddressThatSpentItsCollectBudgetAreRefused(t *testing.T) {
	const (
		limit       = 2
		spentAddr   = "203.0.113.70"
		anotherAddr = "203.0.113.71"
	)
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{CollectIP: limit}))
	form := testhelper.EID[siteapi.EntityId](fixtures.OnsiteFormSqConfirmerSignupID)
	version := displayedFormVersion(t, env, fixtures.SqConfirmerCollectKey, form)
	require.NotEmpty(t, version)
	const filling = "spent-address-filling"
	answers := displayedFormAnswers("", "spent-address@example.com")
	// The harness's own address asks for the challenge, so the spent address's budget goes to /collect alone.
	submission := formSubmission(t, env, form, version, fixtures.SqConfirmerCollectKey, filling, answers, false)

	for i := range limit {
		served := postCollect(t, env, collectReq{key: fixtures.AcmeCollectKey, ip: spentAddr})
		require.Equal(t, http.StatusNoContent, served.Code, "request %d", i+1)
	}
	limited := postCollect(t, env, collectReq{key: fixtures.AcmeCollectKey, ip: spentAddr})
	collect := rateLimitAnswerOf(t, limited)
	assertCollectRefusal(t, collect, ratelimit.PolicyCollectIP, limit)

	query := formFillingQuery(form, version, fixtures.SqConfirmerCollectKey, filling)
	challengeResponse := getFormHostFrom(t, env, "/forms/challenge", query, spentAddr)
	challenge := rateLimitAnswerOf(t, challengeResponse)
	assert.Equal(t, collect, challenge)
	// test writes: the submit the spent address's budget refuses, then accepted from another address
	refusedResponse := postFormSubmit(t, env, submission, spentAddr)
	refused := rateLimitAnswerOf(t, refusedResponse)
	assert.Equal(t, collect, refused)
	accepted := postFormSubmit(t, env, submission, anotherAddr)
	assert.Equal(t, http.StatusNoContent, accepted.Code, accepted.Body.String())
}

func TestAFormSubmitUnderAWorkspaceThatSpentItsCollectBudgetIsRefused(t *testing.T) {
	const limit = 2
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{Collect: limit}))
	form := testhelper.EID[siteapi.EntityId](fixtures.OnsiteFormSqConfirmerSignupID)
	version := displayedFormVersion(t, env, fixtures.SqConfirmerCollectKey, form)
	require.NotEmpty(t, version)
	answers := displayedFormAnswers("", "spent-workspace@example.com")
	// The challenge spends the first request of the Workspace's budget, /collect the second.
	submission := formSubmission(t, env, form, version, fixtures.SqConfirmerCollectKey, "spent-workspace-filling", answers, false)
	served := postCollect(t, env, collectReq{key: fixtures.SqConfirmerCollectKey})
	require.Equal(t, http.StatusNoContent, served.Code, served.Body.String())
	limited := postCollect(t, env, collectReq{key: fixtures.SqConfirmerCollectKey})
	collect := rateLimitAnswerOf(t, limited)
	assertCollectRefusal(t, collect, ratelimit.PolicyCollect, limit)

	// test writes: the submit the spent Workspace's budget refuses
	refusedResponse := postFormSubmit(t, env, submission, "")
	refused := rateLimitAnswerOf(t, refusedResponse)
	assert.Equal(t, collect, refused)

	guide := testhelper.EID[siteapi.EntityId](fixtures.OnsiteFormBrightpathGuideID)
	guideVersion := displayedFormVersion(t, env, fixtures.BrightpathCollectKey, guide)
	require.NotEmpty(t, guideVersion)
	// test writes: another Workspace's submit, which its own budget accepts
	accepted := submitDisplayedForm(t, env, guide, guideVersion, fixtures.BrightpathCollectKey, "another-workspace-filling",
		"", "another-workspace@example.com", false)
	assert.Equal(t, http.StatusNoContent, accepted.Code, accepted.Body.String())
}

// rateLimitAnswer is what a client reads from a refusal by a rate limit: the status, the problem
// and the headers of the limit. The seconds until a window resets are left out, since two answers a
// second apart differ there.
type rateLimitAnswer struct {
	Status      int
	ContentType string
	RetryAfter  string
	Policies    map[string]map[string]int
	Available   map[string]int
	Problem     map[string]any
}

// assertCollectRefusal holds the /collect answer the Form host's refusals are compared with to what a
// spent budget answers: a problem of 429, the wait of the one-minute window and none of policy's quota left.
func assertCollectRefusal(t *testing.T, collect rateLimitAnswer, policy string, limit int) {
	t.Helper()
	assert.Equal(t, "application/problem+json", collect.ContentType)
	assert.Equal(t, "60", collect.RetryAfter)
	assert.Equal(t, map[string]int{"q": limit, "w": 60}, collect.Policies[policy])
	assert.Equal(t, 0, collect.Available[policy])
	assert.Equal(t, map[string]any{
		"code": "rate_limited", "status": float64(http.StatusTooManyRequests), "title": "Too Many Requests",
		"detail": "rate limit exceeded, retry later", "retryAfter": float64(60),
	}, collect.Problem)
}

func rateLimitAnswerOf(t *testing.T, rec *httptest.ResponseRecorder) rateLimitAnswer {
	t.Helper()
	require.Equal(t, http.StatusTooManyRequests, rec.Code, rec.Body.String())
	testhelper.AssertNoLegacyRateLimitHeaders(t, rec.Header())
	available := map[string]int{}
	for policy, params := range testhelper.RateLimitItems(t, rec.Header(), "RateLimit") {
		available[policy] = params["a"]
	}
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	return rateLimitAnswer{
		Status: rec.Code, ContentType: rec.Header().Get("Content-Type"), RetryAfter: rec.Header().Get("Retry-After"),
		Policies: testhelper.RateLimitItems(t, rec.Header(), "RateLimit-Policy"), Available: available, Problem: body,
	}
}
