package sources_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Event sources of Stark in fixtures/event_sources.yml; the Contact of Stark whose Subject ID the
// recorded messages name is user-1 (ContactStarkFull).
const (
	segmentKey  = "omes_starksegment_stark-segment-secret-0000000000000000000"
	rudderKey   = "omes_starkrudders_stark-rudderstack-secret-000000000000000"
	strangerIP  = "203.0.113.77"
	problemType = "application/problem+json"
)

var intakeNow = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

// The addresses of the Segment and RudderStack Event sources.
var (
	segmentPath         = paths.EventSourceDelivery.Link("segment").String()
	segmentTestPath     = paths.EventSourceTestDelivery.Link("segment").String()
	segmentTestAuthPath = paths.EventSourceTestAuth.Link("segment").String()
	rudderPath          = paths.EventSourceDelivery.Link("rudderstack").String()
)

func setup(t *testing.T, opts ...testhelper.Option) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, append([]testhelper.Option{testhelper.WithClock(func() time.Time { return intakeNow })}, opts...)...)
}

// recorded reads a recorded message of the platform from testdata.
func recorded(t *testing.T, platform, name string) string {
	t.Helper()
	raw, err := integrationstest.ForwardedFixture(platform, name)
	require.NoError(t, err)
	return string(raw)
}

type delivery struct{ path, key, ip, body string }

// deliver posts body to the Event source path the way a platform's webhook destination does: the
// Key as a bearer.
func deliver(t *testing.T, env *testhelper.TestEnv, d delivery) *httptest.ResponseRecorder {
	t.Helper()
	return deliverUnder(t.Context(), env, d)
}

// deliverUnder is deliver with ctx as the context of the request.
func deliverUnder(ctx context.Context, env *testhelper.TestEnv, d delivery) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, d.path, strings.NewReader(d.body))
	req.Header.Set("Content-Type", "application/json")
	if d.key != "" {
		req.Header.Set("Authorization", "Bearer "+d.key)
	}
	if d.ip != "" {
		req.Header.Set("X-Forwarded-For", d.ip)
	}
	return env.Serve(req)
}

// deliverOK is deliver for a delivery that must be accepted.
func deliverOK(t *testing.T, env *testhelper.TestEnv, d delivery) {
	t.Helper()
	rec := deliver(t, env, d)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

// deliverSegment posts the recorded Segment message to the Segment source with its Key.
func deliverSegment(t *testing.T, env *testhelper.TestEnv, message string) *httptest.ResponseRecorder {
	t.Helper()
	return deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", message)})
}

// deliverSegmentOK is deliverSegment for a message that must be accepted.
func deliverSegmentOK(t *testing.T, env *testhelper.TestEnv, message string) {
	t.Helper()
	rec := deliverSegment(t, env, message)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

// storedEvents is the time and properties of each Event of action Stark has, in order, each on the
// Contact user-1 names.
func storedEvents(t *testing.T, env *testhelper.TestEnv, action string) []string {
	t.Helper()
	rows, err := env.DB.Scoped(fixtures.StarkID).Event().Query().Where(event.Action(action)).Order(ent.Asc(event.FieldID)).All(t.Context())
	require.NoError(t, err)
	out := make([]string, len(rows))
	for i, e := range rows {
		props, err := json.Marshal(e.Properties)
		require.NoError(t, err)
		out[i] = e.OccurredAt.UTC().Format(time.RFC3339Nano) + " " + string(props)
		require.NotNil(t, e.ContactID)
		assert.Equal(t, int64(fixtures.ContactStarkFullID), *e.ContactID)
	}
	return out
}

func problemOf(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	assert.Equal(t, problemType, rec.Header().Get("Content-Type"))
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	detail, _ := body["detail"].(string)
	return detail
}

// attemptOutcomes is the outcome of each tracking attempt under source, newest first.
func attemptOutcomes(t *testing.T, env *testhelper.TestEnv, source string) []string {
	t.Helper()
	rows, err := env.DB.Scoped(fixtures.StarkID).TrackingAttempt().Query().Where(trackingattempt.Source(source)).
		Order(ent.Desc(trackingattempt.FieldCreatedAt, trackingattempt.FieldID)).All(t.Context())
	require.NoError(t, err)
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.Outcome
	}
	return out
}

func TestATrackOfEveryPlatformAndLibraryRecordsOneEventWithItsActionPropertiesAndTime(t *testing.T) {
	for name, tc := range map[string]struct {
		path, key, platform, message, action, recorded string
	}{
		"segment browser": {segmentPath, segmentKey, "segment", "track_browser", "Course Started",
			`2026-12-11T11:00:00.551Z {"course":"go-basics","lessons":12}`},
		"segment server": {segmentPath, segmentKey, "segment", "track_server", "Subscription Renewed",
			`2026-12-11T11:30:00Z {"plan":"pro","seats":3}`},
		"rudderstack browser": {rudderPath, rudderKey, "rudderstack", "track_browser", "Lesson Completed",
			`2026-12-11T11:20:00.95Z {"course":"go-basics","lesson":4}`},
		"rudderstack server": {rudderPath, rudderKey, "rudderstack", "track_server", "Invoice Paid",
			`2026-12-11T11:40:01.102Z {"amount":4200,"currency":"EUR"}`},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t)

			deliverOK(t, env, delivery{path: tc.path, key: tc.key, body: recorded(t, tc.platform, tc.message)})
			stored := storedEvents(t, env, tc.action)
			assert.Equal(t, []string{tc.recorded}, stored)
		})
	}
}

func TestAMessageWithoutATimestampTakesItsOriginalTimestamp(t *testing.T) {
	env := setup(t)

	deliverSegmentOK(t, env, "track_without_timestamp")
	stored := storedEvents(t, env, "Report Exported")
	assert.Equal(t, []string{`2026-12-11T09:15:00Z {"format":"csv"}`}, stored)
}

func TestTheSameMessageIdRecordsOneEventAndAnswersSuccessBothTimes(t *testing.T) {
	env := setup(t)
	body := recorded(t, "segment", "track_server")

	first := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: body})
	second := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: body})

	assert.Equal(t, http.StatusOK, first.Code)
	assert.Equal(t, http.StatusOK, second.Code)
	stored := storedEvents(t, env, "Subscription Renewed")
	outcomes := attemptOutcomes(t, env, "segment")
	assert.Equal(t, []string{`2026-12-11T11:30:00Z {"plan":"pro","seats":3}`}, stored)
	assert.Equal(t, []string{"duplicate", "accepted"}, outcomes)
}

func TestAMessageIdIsDedupedInTheNamespaceOfItsOwnEventSource(t *testing.T) {
	env := setup(t)

	rudder := delivery{path: rudderPath, key: rudderKey, body: recorded(t, "rudderstack", "track_same_message_id")}
	for range 2 {
		deliverSegmentOK(t, env, "track_server")
		deliverOK(t, env, rudder)
	}
	renewed := storedEvents(t, env, "Subscription Renewed")
	paid := storedEvents(t, env, "Invoice Paid")
	assert.Equal(t, []string{`2026-12-11T11:30:00Z {"plan":"pro","seats":3}`}, renewed)
	assert.Equal(t, []string{`2026-12-11T11:30:00Z {"amount":4200}`}, paid)
}

func TestAKeyThatDoesNotMatchAnswers401(t *testing.T) {
	env := setup(t)
	body := recorded(t, "segment", "track_server")

	for name, key := range map[string]string{
		"none":                    "",
		"not a key":               "nope",
		"the right prefix":        "omes_starksegment_stark-segment-secret-1111111111111111111",
		"the key of the platform": rudderKey,
	} {
		rec := deliver(t, env, delivery{path: segmentPath, key: key, body: body})

		assert.Equal(t, http.StatusUnauthorized, rec.Code, name)
	}
	stored := storedEvents(t, env, "Subscription Renewed")
	assert.Empty(t, stored)
}

func TestARevokedKeyAnswers401(t *testing.T) {
	env := setup(t)
	sources := testhelper.Module[*eventsources.Module](env)
	// test writes: revoking the key is the operation whose 401 the test asserts
	err := sources.RevokeKey(t.Context(), env.DB.Scoped(fixtures.StarkID), fixtures.EventSourceStarkSegmentDefaultID)
	require.NoError(t, err)

	rec := deliverSegment(t, env, "track_server")

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestRepeatedWrongKeysFromOneAddressAreBlockedBeforeTheKeyIsRead(t *testing.T) {
	env := setup(t, testhelper.WithRateLimits(config.RateLimits{FailedAuth: 3}))
	body := recorded(t, "segment", "track_server")

	for range 3 {
		wrong := deliver(t, env, delivery{path: segmentPath, key: "omes_starksegment_wrong", ip: strangerIP, body: body})
		require.Equal(t, http.StatusUnauthorized, wrong.Code)
	}
	blocked := deliver(t, env, delivery{path: segmentPath, key: "omes_starksegment_wrong", ip: strangerIP, body: body})
	stillBlocked := deliver(t, env, delivery{path: segmentPath, key: segmentKey, ip: strangerIP, body: body})
	elsewhere := deliver(t, env, delivery{path: segmentPath, key: segmentKey, ip: "203.0.113.78", body: body})

	assert.Equal(t, http.StatusTooManyRequests, blocked.Code)
	assert.Equal(t, http.StatusTooManyRequests, stillBlocked.Code)
	assert.Equal(t, http.StatusOK, elsewhere.Code)
}

func TestOverTheEventSourcesBudgetAnswers429WithRetryAfterAndNotTheAPIsBudget(t *testing.T) {
	const limit = 2
	env := setup(t, testhelper.WithRateLimits(config.RateLimits{EventSource: limit, APIPerMinute: 1000}))
	for _, message := range []delivery{
		{path: segmentTestAuthPath, key: segmentKey},
		{path: segmentTestPath, key: segmentKey, body: recorded(t, "segment", "track_server")},
	} {
		rec := deliver(t, env, message)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	}

	rec := deliverSegment(t, env, "track_server")

	require.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.Equal(t, problemType, rec.Header().Get("Content-Type"))
	assert.Equal(t, "60", rec.Header().Get("Retry-After"))
	policies := testhelper.RateLimitItems(t, rec.Header(), "RateLimit-Policy")
	assert.Equal(t, map[string]map[string]int{"event-source": {"q": limit, "w": 60}}, policies)
}

func TestAMessageThatCanNeverBeValidAnswers400WithItsReason(t *testing.T) {
	for name, tc := range map[string]struct{ body, reason string }{
		"malformed JSON": {`{"type":"track",`, "the body is not valid JSON"},
		"not an object":  {`"track"`, "the body is not a JSON object or array"},
		"no one named":   {recorded(t, "segment", "track_nobody"), "the message names no one: it needs a userId or an anonymousId"},
		"reserved":       {recorded(t, "segment", "track_reserved"), `action "email.opened" is reserved for the system`},
		"invalid order":  {recorded(t, "segment", "track_order_invalid"), "total has more than 2 decimal places"},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t)

			rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: tc.body})

			require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
			detail := problemOf(t, rec)
			outcomes := attemptOutcomes(t, env, "segment")
			assert.Contains(t, detail, tc.reason)
			assert.Equal(t, []string{"rejected"}, outcomes)
		})
	}
}

func TestAnOrderCompletedIsAnEventUnderItsOwnName(t *testing.T) {
	env := setup(t)

	deliverSegmentOK(t, env, "track_order_completed")
	stored := storedEvents(t, env, "Order Completed")
	assert.Equal(t, []string{`2026-12-11T10:00:00Z {"currency":"USD","order_id":"A-7731","products":[{"name":"Go basics course","price":59.9,"product_id":"sku-1","quantity":1}],"total":59.9}`}, stored)
}

func TestEveryRequestIsAnAttemptUnderItsPlatformAndNoRowHoldsTheKey(t *testing.T) {
	env := setup(t)
	leaky := strings.Replace(recorded(t, "segment", "track_server"), `"plan": "pro"`, `"plan": "`+segmentKey+`"`, 1)
	deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: leaky})
	deliver(t, env, delivery{path: rudderPath, key: rudderKey, body: recorded(t, "rudderstack", "track_server")})
	deliver(t, env, delivery{path: rudderPath, key: rudderKey, body: `{"type":"track","event":"x"}`})

	rows, err := env.DB.Scoped(fixtures.StarkID).TrackingAttempt().Query().Order(ent.Asc(trackingattempt.FieldID)).All(t.Context())
	require.NoError(t, err)

	sources := lo.Map(rows, func(r *ent.TrackingAttempt, _ int) string {
		return r.Source
	})
	for _, r := range rows {
		stored := r.String()
		assert.NotContains(t, stored, "stark-segment-secret")
		assert.NotContains(t, stored, "stark-rudderstack-secret")
	}
	require.Equal(t, []string{
		"segment", "rudderstack", "rudderstack",
	}, sources)
	assert.Equal(t, "Subscription Renewed", rows[0].Action)
	assert.Equal(t, "node-5a3e9c21-8d17-4c6b-b0a4-91e3f7d2c5aa", rows[0].ClientEventID)
	assert.Equal(t, "user-1", rows[0].SubjectID)
}

func TestAnEventSourceAuthenticatesBeforeResolvingAnUnavailableAdapter(t *testing.T) {
	for _, platform := range []struct{ name, path, key, action string }{
		{"segment", segmentPath, segmentKey, "Subscription Renewed"},
		{"rudderstack", rudderPath, rudderKey, "Invoice Paid"},
	} {
		t.Run(platform.name, func(t *testing.T) {
			env := setup(t, testhelper.WithConfig(func(c *config.Config) {
				c.ProviderExecution = config.ProviderExecution{Allowed: []string{"vonage"}}
			}))
			body := recorded(t, platform.name, "track_server")

			untrusted := deliver(t, env, delivery{path: platform.path, key: "invalid", body: body})
			unavailable := deliver(t, env, delivery{path: platform.path, key: platform.key, body: body})

			require.Equal(t, http.StatusUnauthorized, untrusted.Code, untrusted.Body.String())
			require.Equal(t, http.StatusServiceUnavailable, unavailable.Code, unavailable.Body.String())
			assert.NotEmpty(t, unavailable.Header().Get("Retry-After"))
			detail := problemOf(t, unavailable)
			outcomes := attemptOutcomes(t, env, platform.name)
			stored := storedEvents(t, env, platform.action)
			assert.Equal(t, "Event source adapter unavailable", detail)
			assert.Equal(t, []string{"rejected"}, outcomes)
			assert.Empty(t, stored)
		})
	}
}
