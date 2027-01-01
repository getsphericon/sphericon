package server_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/eventrecordingbounds"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
)

// refused is the series of Events refused as invalid on channel, and received, after a scrape.
func refused(t *testing.T, channel string) (received, invalid float64) {
	t.Helper()
	value := metricstest.ScrapeMetrics(t).Reader(t)
	entry := map[string]string{"channel": channel, "platform": "none"}
	return value("ingest_events_received_total", entry),
		value("ingest_refusals_total", map[string]string{"channel": channel, "platform": "none", "reason": "invalid"})
}

// A call that ogen's request validation or one of the server's caps refuses never reaches a
// handler, and is still counted as many Events received and refused as invalid as it holds, under
// the channel its path belongs to (ADR 0260).
func TestCallsRefusedBeforeTheHandlerAreCountedAsInvalid(t *testing.T) {
	event := `{"subjectId":"s-1","action":"Plan Viewed"}`
	batch := func(n int) string {
		return testhelper.Document(t, map[string]any{"events": slices.Repeat([]json.RawMessage{json.RawMessage(event)}, n)})
	}
	collectKey := map[string]string{"x-collect-key": fixtures.AcmeCollectKey}
	for name, tc := range map[string]struct {
		path, body, channel string
		wantEvents          float64
	}{
		"a batch over maxItems on the API":      {"/api/events", batch(eventrecordingbounds.EventBatchMaxItems + 1), "api", eventrecordingbounds.EventBatchMaxItems + 1},
		"a body that is no JSON on the API":     {"/api/events", `{"events":`, "api", 1},
		"a bad email on the tracker":            {"/collect/identify", `{"visitorId":"v-1","email":"not-an-email"}`, "tracker", 1},
		"a body that is no JSON on the tracker": {"/collect/events", `{"events":`, "tracker", 1},
		"a tracker batch with no sentAt":        {"/collect/events", `{"events":[{"visitorId":"v","clientEventId":"id-v","action":"a"}]}`, "tracker", 1},
		"a tracker event with no id":            {"/collect/events", `{"sentAt":"2026-01-01T00:00:00Z","events":[{"visitorId":"v","action":"a"}]}`, "tracker", 1},
		"a NUL in a tracker batch":              {"/collect/events", `{"sentAt":"2026-01-01T00:00:00Z","events":[{"visitorId":"v","clientEventId":"id-v","action":"a\u0000"},{"visitorId":"v","clientEventId":"id-w","action":"b"}]}`, "tracker", 2},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			metricstest.StartMetrics(t)
			headers := map[string]map[string]string{
				"tracker": collectKey,
				"api":     {"Authorization": "Bearer " + env.ScopedBearer(t, apitokens.ScopeEventsWrite)},
			}[tc.channel]

			rec := postJSON(t, env, tc.path, tc.body, headers)

			require.GreaterOrEqual(t, rec.Code, 400, rec.Body.String())
			require.Less(t, rec.Code, 500, rec.Body.String())
			received, invalid := refused(t, tc.channel)
			assert.InDelta(t, tc.wantEvents, received, 0, "received")
			assert.InDelta(t, tc.wantEvents, invalid, 0, "refused as invalid")
		})
	}
}

// The Events of a call that carries an Idempotency-Key, whose layer copies the request and reads its
// body before the server does, are counted too.
func TestARefusedCallWithAnIdempotencyKeyCountsEveryEvent(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)
	event := `{"subjectId":"s-1","action":"Plan Viewed"}`
	body := testhelper.Document(t, map[string]any{"events": slices.Repeat([]json.RawMessage{json.RawMessage(event)}, eventrecordingbounds.EventBatchMaxItems+1)})

	rec := postJSON(t, env, "/api/events", body, map[string]string{
		"Authorization":   "Bearer " + env.ScopedBearer(t, apitokens.ScopeEventsWrite),
		"Idempotency-Key": "refused-batch",
	})

	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	received, invalid := refused(t, "api")
	assert.InDelta(t, eventrecordingbounds.EventBatchMaxItems+1, received, 0, "received")
	assert.InDelta(t, eventrecordingbounds.EventBatchMaxItems+1, invalid, 0, "refused as invalid")
}

// A call another door refuses as invalid is counted under its own channel only.
func TestACallRefusedBeforeTheHandlerCountsUnderItsOwnChannelOnly(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)

	rec := postJSON(t, env, "/collect/identify", `{"visitorId":"v-1","email":"not-an-email"}`, map[string]string{"x-collect-key": fixtures.AcmeCollectKey})

	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	received, _ := refused(t, "api")
	assert.Zero(t, received)
}
