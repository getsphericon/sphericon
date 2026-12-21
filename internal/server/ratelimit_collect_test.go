package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const (
	collectEvents   = "/collect/events"
	collectIdentify = "/collect/identify"
	pageOrigin      = "https://shop.example.com"
	tinyEvent       = `{"events":[{"visitorId":"v1","action":"viewed"}]}`
)

type collectReq struct {
	path, key, ip, origin, body string
}

func postCollect(t *testing.T, env *testhelper.TestEnv, c collectReq) *httptest.ResponseRecorder {
	t.Helper()
	if c.path == "" {
		c.path = collectEvents
	}
	if c.body == "" {
		c.body = tinyEvent
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, c.path, strings.NewReader(c.body))
	req.Header.Set("Content-Type", "application/json")
	if c.key != "" {
		req.Header.Set("X-Collect-Key", c.key)
	}
	if c.ip != "" {
		req.Header.Set("X-Forwarded-For", c.ip)
	}
	if c.origin != "" {
		req.Header.Set("Origin", c.origin)
	}
	return env.Serve(req)
}

func TestCollectAnswers429OverTheWorkspaceLimitAndAnotherWorkspaceIsUnaffected(t *testing.T) {
	const limit = 3
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{Collect: limit}))
	for i := range limit {
		rec := postCollect(t, env, collectReq{key: fixtures.AcmeCollectKey})
		require.Equal(t, http.StatusNoContent, rec.Code, "request %d", i+1)
	}
	rec := postCollect(t, env, collectReq{key: fixtures.AcmeCollectKey})
	require.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))
	assert.Equal(t, "60", rec.Header().Get("Retry-After"))
	policies := testhelper.RateLimitItems(t, rec.Header(), "RateLimit-Policy")
	assert.Equal(t, map[string]map[string]int{"collect": {"q": limit, "w": 60}}, policies)
	limits := testhelper.RateLimitItems(t, rec.Header(), "RateLimit")
	assert.Equal(t, 0, limits["collect"]["a"])
	testhelper.AssertNoLegacyRateLimitHeaders(t, rec.Header())

	globex := postCollect(t, env, collectReq{key: fixtures.GlobexCollectKey})
	assert.Equal(t, http.StatusNoContent, globex.Code)
}

func TestCollectAnswers429ForOneIPOverItsLimitWhileOthersAreServed(t *testing.T) {
	const limit = 2
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{CollectIP: limit}))
	for range limit {
		served := postCollect(t, env, collectReq{key: fixtures.AcmeCollectKey, ip: "203.0.113.60"})
		require.Equal(t, http.StatusNoContent, served.Code)
	}
	rec := postCollect(t, env, collectReq{key: fixtures.AcmeCollectKey, ip: "203.0.113.60"})
	require.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))
	retryAfter := rec.Header().Get("Retry-After")
	require.NotEmpty(t, retryAfter)
	assert.JSONEq(t, `{"code":"rate_limited","title":"Too Many Requests","status":429,"detail":"rate limit exceeded, retry later","retryAfter":`+retryAfter+`}`, rec.Body.String())

	other := postCollect(t, env, collectReq{key: fixtures.AcmeCollectKey, ip: "203.0.113.61"})
	assert.Equal(t, http.StatusNoContent, other.Code)
}

func TestRepeatedWrongCollectKeysFromOneIPAreRefused(t *testing.T) {
	const limit = 3
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{FailedAuth: limit}))
	guess := collectReq{key: "omck_wrong", ip: guesserAddr}
	for i := range limit {
		failed := postCollect(t, env, guess)
		require.Equal(t, http.StatusUnauthorized, failed.Code, "failure %d", i+1)
	}
	over := postCollect(t, env, guess)
	require.Equal(t, http.StatusTooManyRequests, over.Code)

	// Even the right key is refused from the guesser; successes elsewhere are not counted.
	right := postCollect(t, env, collectReq{key: fixtures.AcmeCollectKey, ip: guesserAddr})
	assert.Equal(t, http.StatusTooManyRequests, right.Code)
	for range limit + 2 {
		elsewhere := postCollect(t, env, collectReq{key: fixtures.AcmeCollectKey, ip: "203.0.113.62"})
		require.Equal(t, http.StatusNoContent, elsewhere.Code)
	}
}

func TestCrossOrigin429And413CarryCORSHeaders(t *testing.T) {
	env := testhelper.Setup(t,
		testhelper.WithRateLimits(config.RateLimits{Collect: 1}),
		testhelper.WithConfig(func(c *config.Config) { c.BodyLimits.CollectEvent = 64 }),
	)
	first := postCollect(t, env, collectReq{key: fixtures.AcmeCollectKey, origin: pageOrigin})
	require.Equal(t, http.StatusNoContent, first.Code)

	limited := postCollect(t, env, collectReq{key: fixtures.AcmeCollectKey, origin: pageOrigin})
	require.Equal(t, http.StatusTooManyRequests, limited.Code)
	assert.Equal(t, pageOrigin, limited.Header().Get("Access-Control-Allow-Origin"))

	big := postCollect(t, env, collectReq{path: collectIdentify, key: fixtures.GlobexCollectKey, origin: pageOrigin,
		body: `{"visitorId":"` + strings.Repeat("x", 100) + `"}`})
	require.Equal(t, http.StatusRequestEntityTooLarge, big.Code)
	assert.Equal(t, pageOrigin, big.Header().Get("Access-Control-Allow-Origin"))
}

func TestPayloadsOverTheEventAndBatchCapsGet413(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) {
		c.BodyLimits.CollectEvent = 200
		c.BodyLimits.Collect = 600
	}))
	event := func(pad int) string {
		return `{"visitorId":"v1","action":"viewed","properties":{"p":"` + strings.Repeat("x", pad) + `"}}`
	}
	post := func(body string) *httptest.ResponseRecorder {
		return postCollect(t, env, collectReq{key: fixtures.AcmeCollectKey, body: body})
	}

	accepted := post(`{"events":[` + event(50) + `]}`)
	assert.Equal(t, http.StatusNoContent, accepted.Code)
	largeEvent := post(`{"events":[` + event(50) + `,` + event(300) + `]}`)
	largeBatch := post(`{"events":[` + strings.Repeat(event(50)+",", 7) + event(50) + `]}`)
	// A single identify body is one event-sized payload.
	identify := postCollect(t, env, collectReq{path: collectIdentify, key: fixtures.AcmeCollectKey,
		body: `{"visitorId":"v1","traits":{"p":"` + strings.Repeat("x", 300) + `"}}`})
	for _, refused := range []*httptest.ResponseRecorder{largeEvent, largeBatch, identify} {
		require.Equal(t, http.StatusRequestEntityTooLarge, refused.Code)
		require.Equal(t, "application/problem+json", refused.Header().Get("Content-Type"))
		var problem collectapi.ProblemDetails
		require.NoError(t, json.Unmarshal(refused.Body.Bytes(), &problem))
		assert.Equal(t, collectapi.ProblemCodePayloadTooLarge, problem.Code)
		assert.Equal(t, int32(http.StatusRequestEntityTooLarge), problem.Status.Value)
	}
}

// The per-event cap counts the event's serialized bytes as sent: one at the cap is
// accepted, one over is refused, however the bytes split between keys, values and
// whitespace.
func TestPerEventCapInABatchIsExactInSerializedBytes(t *testing.T) {
	const eventCap = 200
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) {
		c.BodyLimits.CollectEvent = eventCap
		c.BodyLimits.Collect = 1000
	}))
	post := func(body string) int {
		return postCollect(t, env, collectReq{key: fixtures.AcmeCollectKey, body: body}).Code
	}
	const head = `{"visitorId":"v1","action":"viewed","properties":{"p":"x"}}`
	// eventCap bytes by construction: the head with whitespace before its closing brace.
	atCap := head[:len(head)-1] + strings.Repeat(" ", eventCap-len(head)) + "}"
	require.JSONEq(t, head, atCap)

	assert.Equal(t, http.StatusNoContent, post(`{"events":[`+atCap+`]}`))
	assert.Equal(t, http.StatusRequestEntityTooLarge, post(`{"events":[`+atCap[:len(atCap)-1]+` }]}`))
}

func TestAZeroCollectLimitNeverThrottles(t *testing.T) {
	env := testhelper.Setup(t)
	for range 30 {
		rec := postCollect(t, env, collectReq{key: fixtures.AcmeCollectKey})
		require.Equal(t, http.StatusNoContent, rec.Code)
	}
}

// The generated collect client types the 429, so a caller needs no string matching: the problem
// repeats the wait (the rate limit headers are asserted on the raw answer above).
func TestTheGeneratedCollectClientTypesTheRateLimitResponse(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{Collect: 1}))
	client := env.CollectAcme(t)

	// test writes: the collect calls are the requests the rate limit counts and refuses
	err := client.CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{})
	require.NoError(t, err)
	// test writes: the collect calls are the requests the rate limit counts and refuses
	err = client.CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{})

	limited := testhelper.CollectRefusal(t, err, http.StatusTooManyRequests)
	assert.Equal(t, collectapi.ProblemCodeRateLimited, limited.Code)
	assert.Equal(t, int32(60), limited.RetryAfter.Value)
}

// A harness actor's requests carry an address, so the per-IP bucket is keyed as in production.
// Beyond the X-Forwarded-For test above: the key is the connection's own address (direct peers), and
// an actor that names none comes from the harness's default address, ProxyAddr, with a bucket of its own.
func TestActorsAtDifferentAddressesHaveSeparatePerIPBuckets(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{CollectIP: 1}))
	first, sameAsFirst := env.CollectAcmeFrom(t, "203.0.113.70"), env.CollectAcmeFrom(t, "203.0.113.70")
	second, behindTheProxy := env.CollectAcmeFrom(t, "203.0.113.71"), env.CollectAcme(t)

	// test writes: the collect calls are the requests the per-IP limit counts and refuses
	require.NoError(t, first.CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{}))
	// test writes: the collect calls are the requests the per-IP limit counts and refuses
	err := sameAsFirst.CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{})
	testhelper.CollectRefusal(t, err, http.StatusTooManyRequests)

	// test writes: the collect calls are the requests the per-IP limit counts and refuses
	require.NoError(t, second.CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{}))
	// test writes: the collect calls are the requests the per-IP limit counts and refuses
	require.NoError(t, behindTheProxy.CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{}))
	// test writes: the collect calls are the requests the per-IP limit counts and refuses
	err = behindTheProxy.CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{})
	testhelper.CollectRefusal(t, err, http.StatusTooManyRequests)
}
