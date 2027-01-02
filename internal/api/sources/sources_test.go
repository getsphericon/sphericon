package sources_test

import (
	"context"
	"encoding/json"
	"fmt"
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
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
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

// batchOf is the messages as one batch, which the source takes in their order.
func batchOf(t *testing.T, messages ...string) string {
	t.Helper()
	items := lo.Map(messages, func(m string, _ int) json.RawMessage { return json.RawMessage(m) })
	return testhelper.Document(t, map[string]any{"batch": items})
}

// segmentBatch delivers the recorded Segment messages to the Segment source as one batch.
func segmentBatch(t *testing.T, env *testhelper.TestEnv, names ...string) {
	t.Helper()
	messages := lo.Map(names, func(name string, _ int) string { return recorded(t, "segment", name) })
	deliverOK(t, env, delivery{path: segmentPath, key: segmentKey, body: batchOf(t, messages...)})
}

// storedEvent is when an Event happened, as RFC 3339, and its properties.
type storedEvent struct {
	at         string
	properties map[string]any
}

// storedEvents is each Event of action Stark has, in order, each on the Contact user-1 names.
func storedEvents(t *testing.T, env *testhelper.TestEnv, action string) []storedEvent {
	t.Helper()
	rows, err := scoped.New(env.DB, fixtures.StarkID).Event().Query().Where(event.Action(action)).Order(ent.Asc(event.FieldID)).All(t.Context())
	require.NoError(t, err)
	out := make([]storedEvent, len(rows))
	for i, e := range rows {
		out[i] = storedEvent{e.OccurredAt.UTC().Format(time.RFC3339Nano), e.Properties}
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
	rows, err := scoped.New(env.DB, fixtures.StarkID).TrackingAttempt().Query().Where(trackingattempt.Source(source)).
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
		path, key, platform, message, action string
		recorded                             storedEvent
	}{
		"segment browser": {segmentPath, segmentKey, "segment", "track_browser", "Course Started",
			storedEvent{"2026-12-11T11:00:00.551Z", map[string]any{"course": "go-basics", "lessons": 12.0}}},
		"segment server": {segmentPath, segmentKey, "segment", "track_server", "Subscription Renewed",
			storedEvent{"2026-12-11T11:30:00Z", map[string]any{"plan": "pro", "seats": 3.0}}},
		"rudderstack browser": {rudderPath, rudderKey, "rudderstack", "track_browser", "Lesson Completed",
			storedEvent{"2026-12-11T11:20:00.95Z", map[string]any{"course": "go-basics", "lesson": 4.0}}},
		"rudderstack server": {rudderPath, rudderKey, "rudderstack", "track_server", "Invoice Paid",
			storedEvent{"2026-12-11T11:40:01.102Z", map[string]any{"amount": 4200.0, "currency": "EUR"}}},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t)

			deliverOK(t, env, delivery{path: tc.path, key: tc.key, body: recorded(t, tc.platform, tc.message)})
			stored := storedEvents(t, env, tc.action)
			assert.Equal(t, []storedEvent{tc.recorded}, stored)
		})
	}
}

func TestAMessageWithoutATimestampTakesItsOriginalTimestamp(t *testing.T) {
	env := setup(t)

	deliverSegmentOK(t, env, "track_without_timestamp")
	stored := storedEvents(t, env, "Report Exported")
	assert.Equal(t, []storedEvent{{"2026-12-11T09:15:00Z", map[string]any{"format": "csv"}}}, stored)
}

// takenTrack is a track of the message id the Segment source has already taken (a receipt of
// fixtures/event_receipts.yml).
func takenTrack(t *testing.T) string {
	t.Helper()
	return testhelper.Document(t, map[string]any{
		"type": "track", "messageId": "taken-1", "userId": "user-ada", "event": "Subscription Renewed", "timestamp": "2026-12-11T11:30:00Z",
	})
}

func TestTheSameMessageIdRecordsOneEventAndAnswersSuccessBothTimes(t *testing.T) {
	env := setup(t)

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: takenTrack(t)})

	assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	stored := storedEvents(t, env, "Subscription Renewed")
	outcomes := attemptOutcomes(t, env, "segment")
	assert.Empty(t, stored, "the repeat records nothing")
	assert.Equal(t, []string{"duplicate"}, outcomes)
}

// The message id the Segment source has taken is new to the RudderStack one.
func TestAMessageIdIsDedupedInTheNamespaceOfItsOwnEventSource(t *testing.T) {
	env := setup(t)

	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: takenTrack(t)})

	outcomes := attemptOutcomes(t, env, "rudderstack")
	stored, err := scoped.New(env.DB, fixtures.StarkID).Event().Query().Where(event.Action("Subscription Renewed")).All(t.Context())
	require.NoError(t, err)
	actions := lo.Map(stored, func(e *ent.Event, _ int) string { return e.Action })
	assert.Equal(t, []string{"accepted"}, outcomes)
	assert.Equal(t, []string{"Subscription Renewed"}, actions)
}

func TestAKeyThatDoesNotMatchAnswers401(t *testing.T) {
	for name, key := range map[string]string{
		"none":                    "",
		"not a key":               "nope",
		"the right prefix":        "omes_starksegment_stark-segment-secret-1111111111111111111",
		"the key of the platform": rudderKey,
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t)

			rec := deliver(t, env, delivery{path: segmentPath, key: key, body: recorded(t, "segment", "track_server")})

			assert.Equal(t, http.StatusUnauthorized, rec.Code)
			stored := storedEvents(t, env, "Subscription Renewed")
			assert.Empty(t, stored)
		})
	}
}

func TestARevokedKeyAnswers401(t *testing.T) {
	env := setup(t)
	sources := testhelper.Module[*eventsources.Module](env)
	// test writes: revoking the key is the operation whose 401 the test asserts
	err := sources.RevokeKey(t.Context(), scoped.New(env.DB, fixtures.StarkID), fixtures.EventSourceStarkSegmentDefaultID)
	require.NoError(t, err)

	rec := deliverSegment(t, env, "track_server")

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	stored := storedEvents(t, env, "Subscription Renewed")
	assert.Empty(t, stored)
}

// A second key of Stark's Segment source expires on 2026-06-01 at noon: it is good until that instant and not from it.
func TestAKeyIsGoodUntilItExpires(t *testing.T) {
	expiry := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	const key = "omes_starkexpires_stark-expiring-secret-000000000000000000"
	for _, tc := range []struct {
		name string
		at   time.Time
		want int
		kept []string
	}{
		{"a second before", expiry.Add(-time.Second), http.StatusOK, []string{"Subscription Renewed"}},
		{"at the instant", expiry, http.StatusUnauthorized, nil},
		{"a second after", expiry.Add(time.Second), http.StatusUnauthorized, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return tc.at }))

			rec := deliver(t, env, delivery{path: segmentPath, key: key, body: recorded(t, "segment", "track_server")})

			assert.Equal(t, tc.want, rec.Code, rec.Body.String())
			kept, err := scoped.New(env.DB, fixtures.StarkID).Event().Query().Where(event.Action("Subscription Renewed")).Select(event.FieldAction).Strings(t.Context())
			require.NoError(t, err)
			assert.ElementsMatch(t, tc.kept, kept)
		})
	}
}

// request sequence: the failures of one address add up to the block the later requests meet.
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

// request sequence: the deliveries before it spend the budget the last one is refused for.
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

// completedOrder is the Event of the recorded track_order_completed.
var completedOrder = storedEvent{"2026-12-11T10:00:00Z", map[string]any{
	orders.OrderIDProperty: "A-7731", orders.CurrencyProperty: "USD", "total": 59.9,
	"products": []any{map[string]any{
		string(conditiontree.LineKeyProductID): "sku-1", string(conditiontree.LineKeyName): "Go basics course",
		string(conditiontree.LineKeyPrice): 59.9, string(conditiontree.LineKeyQuantity): 1.0,
	}},
}}

func TestAnOrderCompletedIsAnEventUnderItsOwnName(t *testing.T) {
	env := setup(t)

	deliverSegmentOK(t, env, "track_order_completed")
	stored := storedEvents(t, env, "Order Completed")
	assert.Equal(t, []storedEvent{completedOrder}, stored)
}

func TestEveryRequestIsAnAttemptUnderItsPlatformAndNoRowHoldsTheKey(t *testing.T) {
	track := recorded(t, "segment", "track_server")
	var leaking map[string]any
	require.NoError(t, json.Unmarshal([]byte(track), &leaking))
	leaking["properties"] = map[string]any{"plan": segmentKey, "seats": 3}
	leaky := testhelper.Document(t, leaking)
	for name, tc := range map[string]struct {
		d       delivery
		attempt string
	}{
		"a Key in the body": {delivery{path: segmentPath, key: segmentKey, body: leaky},
			"segment|Subscription Renewed|node-5a3e9c21-8d17-4c6b-b0a4-91e3f7d2c5aa|user-1"},
		"a track": {delivery{path: rudderPath, key: rudderKey, body: recorded(t, "rudderstack", "track_server")},
			"rudderstack|Invoice Paid|go-3c8e1a5d-7f24-4b90-a6d3-1e5c9b7f2a48|user-1"},
		"a refused message": {delivery{path: rudderPath, key: rudderKey, body: `{"type":"track","event":"x"}`},
			"rudderstack|||"},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t)

			deliver(t, env, tc.d)

			rows, err := scoped.New(env.DB, fixtures.StarkID).TrackingAttempt().Query().All(t.Context())
			require.NoError(t, err)
			attempts := lo.Map(rows, func(r *ent.TrackingAttempt, _ int) string {
				return strings.Join([]string{r.Source, r.Action, r.ClientEventID, r.SubjectID}, "|")
			})
			stored := fmt.Sprint(rows)
			assert.Equal(t, []string{tc.attempt}, attempts)
			assert.NotContains(t, stored, "stark-segment-secret")
			assert.NotContains(t, stored, "stark-rudderstack-secret")
		})
	}
}

func TestAnEventSourceAuthenticatesBeforeResolvingAnUnavailableAdapter(t *testing.T) {
	for _, platform := range []struct{ name, path, key, action string }{
		{"segment", segmentPath, segmentKey, "Subscription Renewed"},
		{"rudderstack", rudderPath, rudderKey, "Invoice Paid"},
	} {
		t.Run(platform.name+" untrusted", func(t *testing.T) {
			env := setup(t, withoutEventSourceAdapters)

			rec := deliver(t, env, delivery{path: platform.path, key: "invalid", body: recorded(t, platform.name, "track_server")})

			require.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
		})
		t.Run(platform.name+" trusted", func(t *testing.T) {
			env := setup(t, withoutEventSourceAdapters)

			rec := deliver(t, env, delivery{path: platform.path, key: platform.key, body: recorded(t, platform.name, "track_server")})

			require.Equal(t, http.StatusServiceUnavailable, rec.Code, rec.Body.String())
			assert.NotEmpty(t, rec.Header().Get("Retry-After"))
			detail := problemOf(t, rec)
			outcomes := attemptOutcomes(t, env, platform.name)
			stored := storedEvents(t, env, platform.action)
			assert.Equal(t, "Event source adapter unavailable", detail)
			assert.Equal(t, []string{"rejected"}, outcomes)
			assert.Empty(t, stored)
		})
	}
}

// withoutEventSourceAdapters is an Instance that may execute no Event source's adapter.
var withoutEventSourceAdapters = testhelper.WithConfig(func(c *config.Config) {
	c.ProviderExecution = config.ProviderExecution{Allowed: []string{"vonage"}}
})
