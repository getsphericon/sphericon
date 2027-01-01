package sources_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/getsphericon/integrations/examples/examplecdp"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
)

// A message an Event source stores is counted received and written under the shared Event source label, whichever
// call it is: a track, a late track that is stored as a Backfill, and an identify.
func TestAnEventSourceMessageIsCountedReceivedAndWritten(t *testing.T) {
	for name, tc := range map[string]struct{ platform, path, key, message string }{
		"segment track":        {"segment", segmentPath, segmentKey, "track_server"},
		"segment late track":   {"segment", segmentPath, segmentKey, "track_late"},
		"segment identify":     {"segment", segmentPath, segmentKey, "identify_new_user"},
		"rudderstack track":    {"rudderstack", rudderPath, rudderKey, "track_server"},
		"rudderstack identify": {"rudderstack", rudderPath, rudderKey, "identify_traits_whole"},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t)
			metricstest.StartMetrics(t)

			deliverOK(t, env, delivery{path: tc.path, key: tc.key, body: recorded(t, tc.platform, tc.message)})

			value := metricstest.ScrapeMetrics(t).Reader(t)
			door := map[string]string{"channel": "source", "platform": "other"}
			assert.InDelta(t, 1, value("ingest_events_received_total", door), 0)
			assert.InDelta(t, 1, value("ingest_events_written_total", door), 0)
		})
	}
}

// An identify that creates a Contact counts it created through an Event source, and one that fills
// an existing Contact counts it updated.
func TestAnIdentifyThroughAnEventSourceCountsTheContactItCreatesAndUpdates(t *testing.T) {
	env := setup(t)
	metricstest.StartMetrics(t)

	deliverSegmentOK(t, env, "identify_new_user")
	deliverSegmentOK(t, env, "identify_existing_user")

	value := metricstest.ScrapeMetrics(t).Reader(t)
	assert.InDelta(t, 1, value("contacts_writes_total", map[string]string{"op": "created", "origin": "event_source"}), 0)
	assert.InDelta(t, 1, value("contacts_writes_total", map[string]string{"op": "updated", "origin": "event_source"}), 0)
}

// A refused message is counted received and refused with its reason, and not written.
func TestARefusedEventSourceMessageIsCountedWithItsReason(t *testing.T) {
	for name, tc := range map[string]struct{ message, reason string }{
		"a reserved action": {"track_reserved", "reserved_action"},
		"no alias key":      {"identify_no_alias_key", "rejected"},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t)
			metricstest.StartMetrics(t)

			rec := deliverSegment(t, env, tc.message)
			require.Equal(t, 400, rec.Code)

			value := metricstest.ScrapeMetrics(t).Reader(t)
			door := map[string]string{"channel": "source", "platform": "other"}
			assert.InDelta(t, 1, value("ingest_events_received_total", door), 0)
			assert.Zero(t, value("ingest_events_written_total", door))
			refused := map[string]string{"channel": "source", "platform": "other", "reason": tc.reason}
			assert.InDelta(t, 1, value("ingest_refusals_total", refused), 0)
		})
	}
}

// A body that is no message at all is refused as invalid, and a call type the door leaves
// unrecorded is received and neither written nor refused.
func TestAnUnreadableBodyIsRefusedAndAnUnrecordedCallIsNot(t *testing.T) {
	env := setup(t)
	metricstest.StartMetrics(t)

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: `{"type":`})
	require.Equal(t, 400, rec.Code)
	deliverSegmentOK(t, env, "group")

	value := metricstest.ScrapeMetrics(t).Reader(t)
	door := map[string]string{"channel": "source", "platform": "other"}
	assert.InDelta(t, 2, value("ingest_events_received_total", door), 0)
	assert.Zero(t, value("ingest_events_written_total", door))
	assert.InDelta(t, 1, value("ingest_refusals_total", map[string]string{"channel": "source", "platform": "other", "reason": "invalid"}), 0)
}

// A body over the cap that the server enforces is refused before the Event source's door reads it,
// and is counted received and refused as invalid all the same.
func TestAnOversizedEventSourceBodyIsCountedAsInvalid(t *testing.T) {
	env := setup(t)
	metricstest.StartMetrics(t)

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: testhelper.Document(t, map[string]any{"type": "track", "pad": strings.Repeat("a", 1<<20)})})
	require.Equal(t, 413, rec.Code)

	value := metricstest.ScrapeMetrics(t).Reader(t)
	assert.InDelta(t, 1, value("ingest_events_received_total", map[string]string{"channel": "source", "platform": "other"}), 0)
	assert.InDelta(t, 1, value("ingest_refusals_total", map[string]string{"channel": "source", "platform": "other", "reason": "invalid"}), 0)
}

func TestAnUnfamiliarEventSourceUsesTheSharedMetricSeries(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(examplecdp.New()))
	env := setup(t, testhelper.WithProviderExecutor(registry))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: issue a Key for the unfamiliar Event source before forwarding a delivery.
	issued, err := owner.SiteEventSourcesAddInput(t.Context(), &siteapi.SiteCreateEventSourceInput{Name: "Website"},
		siteapi.SiteEventSourcesAddInputParams{
			WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), Platform: examplecdp.ID,
		})
	require.NoError(t, err)
	metricstest.StartMetrics(t)
	path := paths.EventSourceDelivery.Link(examplecdp.ID).String()

	deliverOK(t, env, delivery{path: path, key: issued.Key, body: `{"id":"fixture","operation":"track","visitor":"shared","name":"Visited"}`})
	rec := deliver(t, env, delivery{path: path, key: issued.Key, body: `{"events":[1,2,3],"extra":"\u0000"}`})
	require.Equal(t, http.StatusBadRequest, rec.Code)

	value := metricstest.ScrapeMetrics(t).Reader(t)
	assert.InDelta(t, 1, value("ingest_events_written_total", map[string]string{"channel": "source", "platform": "other"}), 0)
	assert.InDelta(t, 1, value("ingest_refusals_total", map[string]string{"channel": "source", "platform": "other", "reason": "invalid"}), 0)
}
