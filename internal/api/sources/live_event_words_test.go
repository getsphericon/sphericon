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

// A batch over the limit is refused in English to whoever sent it and kept for Live events in the
// Instance's language (ADR 0381).
func TestABatchOverTheLimitReadsInTheInstancesLanguageInLiveEvents(t *testing.T) {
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
