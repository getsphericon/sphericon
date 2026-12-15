package collect_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

var trackerDoor = map[string]string{"channel": "tracker", "platform": "none"}

// A batch of tracker events is received as many Events as it holds, and each stored one is
// written; a repeat of a client event id is neither written nor refused.
func TestTrackerEventsAreCountedReceivedAndWritten(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)

	repeated := collectapi.CollectEventInput{VisitorId: "v-1", Action: "page_view", ClientEventId: collectapi.NewOptNilClientEventId("evt-1")}
	err := env.CollectAcme(t).CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{VisitorId: "v-1", Action: "page_view"}, repeated, repeated},
	})
	require.NoError(t, err)

	value := metricstest.ScrapeMetrics(t).Reader(t)
	assert.InDelta(t, 3, value("ingest_events_received_total", trackerDoor), 0)
	assert.InDelta(t, 2, value("ingest_events_written_total", trackerDoor), 0)
	assert.Zero(t, value("ingest_events_written_total", map[string]string{"channel": "api", "platform": "none"}))
}

// A batch that claims a reserved action is refused whole: every Event of it is received and
// refused with the reason, none is written.
func TestARefusedTrackerBatchIsCountedWithItsReason(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)

	err := env.CollectAcme(t).CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{VisitorId: "v-1", Action: "page_view"}, {VisitorId: "v-1", Action: systemevent.EmailOpened}},
	})
	require.Error(t, err)

	value := metricstest.ScrapeMetrics(t).Reader(t)
	assert.InDelta(t, 2, value("ingest_events_received_total", trackerDoor), 0)
	assert.Zero(t, value("ingest_events_written_total", trackerDoor))
	reserved := map[string]string{"channel": "tracker", "platform": "none", "reason": "reserved_action"}
	assert.InDelta(t, 2, value("ingest_refusals_total", reserved), 0)
}

// An Identify is an event of the tracker too: stored, it is written and counts the Contact it
// creates; refused, it counts as refused and creates nothing.
func TestTrackerIdentifyIsCountedWrittenRefusedAndAsAContactWrite(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)
	c := env.CollectAcme(t)

	_, err := c.CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
		VisitorId: "dev-1", Email: collectapi.NewOptNilEmailAddress("new-visitor@example.com"),
	})
	require.NoError(t, err)
	_, err = c.CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{VisitorId: "dev-2"})
	require.Error(t, err)

	value := metricstest.ScrapeMetrics(t).Reader(t)
	assert.InDelta(t, 2, value("ingest_events_received_total", trackerDoor), 0)
	assert.InDelta(t, 1, value("ingest_events_written_total", trackerDoor), 0)
	assert.InDelta(t, 1, value("ingest_refusals_total", map[string]string{"channel": "tracker", "platform": "none", "reason": "invalid"}), 0)
	assert.InDelta(t, 1, value("contacts_writes_total", map[string]string{"op": "created", "origin": "tracker"}), 0)
}
