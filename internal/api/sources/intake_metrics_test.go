package sources_test

import (
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
)

// A message an Event source stores is counted received and written under its platform, whichever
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
			door := map[string]string{"channel": "source", "platform": tc.platform}
			assert.InDelta(t, 1, value("ingest_events_received_total", door), 0)
			assert.InDelta(t, 1, value("ingest_events_written_total", door), 0)
			for _, name := range lo.Without(intakemetrics.Platforms.Values(), tc.platform, string(intakemetrics.PlatformNone)) {
				other := map[string]string{"channel": "source", "platform": name}
				assert.Zero(t, value("ingest_events_received_total", other), "no other platform counts it")
			}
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
			door := map[string]string{"channel": "source", "platform": "segment"}
			assert.InDelta(t, 1, value("ingest_events_received_total", door), 0)
			assert.Zero(t, value("ingest_events_written_total", door))
			refused := map[string]string{"channel": "source", "platform": "segment", "reason": tc.reason}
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
	door := map[string]string{"channel": "source", "platform": "segment"}
	assert.InDelta(t, 2, value("ingest_events_received_total", door), 0)
	assert.Zero(t, value("ingest_events_written_total", door))
	assert.InDelta(t, 1, value("ingest_refusals_total", map[string]string{"channel": "source", "platform": "segment", "reason": "invalid"}), 0)
}

// The platform of the Event source is the label of its messages, whichever it is: a refused
// message of a RudderStack source is refused under rudderstack and none under segment.
func TestARefusedRudderStackMessageIsCountedUnderItsPlatform(t *testing.T) {
	env := setup(t)
	metricstest.StartMetrics(t)

	rec := deliver(t, env, delivery{path: rudderPath, key: rudderKey, body: recorded(t, "segment", "track_reserved")})
	require.Equal(t, 400, rec.Code)

	value := metricstest.ScrapeMetrics(t).Reader(t)
	assert.InDelta(t, 1, value("ingest_events_received_total", map[string]string{"channel": "source", "platform": "rudderstack"}), 0)
	assert.InDelta(t, 1, value("ingest_refusals_total", map[string]string{"channel": "source", "platform": "rudderstack", "reason": "reserved_action"}), 0)
	assert.Zero(t, value("ingest_refusals_total", map[string]string{"channel": "source", "platform": "segment", "reason": "reserved_action"}))
}

// A body over the cap that the server enforces is refused before the Event source's door reads it,
// and is counted received and refused as invalid all the same.
func TestAnOversizedEventSourceBodyIsCountedAsInvalid(t *testing.T) {
	env := setup(t)
	metricstest.StartMetrics(t)

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: `{"type":"track","pad":"` + strings.Repeat("a", 64<<10) + `"}`})
	require.Equal(t, 413, rec.Code)

	value := metricstest.ScrapeMetrics(t).Reader(t)
	assert.InDelta(t, 1, value("ingest_events_received_total", map[string]string{"channel": "source", "platform": "segment"}), 0)
	assert.InDelta(t, 1, value("ingest_refusals_total", map[string]string{"channel": "source", "platform": "segment", "reason": "invalid"}), 0)
}
