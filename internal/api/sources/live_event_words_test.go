package sources_test

import (
	"net/http"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/segment"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The app's own limit on what one delivery normalizes to is worded in the Instance's language for
// Live events (ADR 0381). The stub stands for an adapter that hands back more than the limit: the
// Segment-format adapters refuse such a batch themselves, in their own English.
func TestMoreResultsThanTheLimitReadInTheInstancesLanguageInLiveEvents(t *testing.T) {
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(segment.New()))
	results := make([]*v1.EventSourceResult, providerexec.MaxEventSourceOperations+1)
	for i := range results {
		results[i] = &v1.EventSourceResult{MessageId: "m", UserId: "user-1"}
	}
	env := setup(t, testhelper.WithLocale(t, "ru"), testhelper.WithProviderExecutor(normalizedAdapter{Registry: registry, results: results}))

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: "{}"})

	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	problem := problemOf(t, rec)
	assert.Contains(t, problem, "batch exceeds the limit of 100 messages")
	reasons := env.Unscoped.TrackingAttempt.Query().Where(trackingattempt.Source("segment")).Select(trackingattempt.FieldReason).StringsX(t.Context())
	assert.Contains(t, reasons, "пакет превышает лимит сообщений: 100")
}

// A body that is no JSON, and a sample that names no messageId, are refused by the adapter in
// English and said in Live events in the Instance's language (ADR 0381).
func TestWhatTheAppRecognisesOfAnAdaptersRefusalReadsInTheInstancesLanguage(t *testing.T) {
	cases := map[string]struct{ path, body, reason string }{
		"not JSON":           {segmentPath, `{"type":`, "тело запроса не является корректным JSON"},
		"not JSON, a sample": {segmentPath + "/test", `{"type":`, "тело запроса не является корректным JSON"},
		"no messageId": {segmentPath, `{"type":"track","userId":"u-1","event":"Seen"}`,
			"событие отклонено: нужен messageId: передайте постоянный ID и повторяйте его при повторных отправках"},
		"no messageId, a sample": {segmentPath + "/test", `{"type":"track","userId":"u-1","event":"Seen"}`,
			"событие отклонено: нужен messageId: передайте постоянный ID и повторяйте его при повторных отправках"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := setup(t, testhelper.WithLocale(t, "ru"))

			rec := deliver(t, env, delivery{path: c.path, key: segmentKey, body: c.body})

			answered := rec.Body.String()
			assert.NotContains(t, answered, "не удалось", "the API answers in English")
			reasons := env.Unscoped.TrackingAttempt.Query().Where(trackingattempt.Source("segment")).Select(trackingattempt.FieldReason).StringsX(t.Context())
			assert.Contains(t, reasons, c.reason)
		})
	}
}
