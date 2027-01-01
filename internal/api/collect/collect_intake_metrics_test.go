package collect_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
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

	repeated := collectapi.CollectEventInput{VisitorID: "v-1", Action: "page_view", ClientEventID: "evt-1"}
	// test writes: collecting the batch is the operation under test: what it counts is asserted
	err := testhelper.CollectEvents(t.Context(), env.CollectAcme(t), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{VisitorID: "v-1", Action: "page_view"}, repeated, repeated},
	})
	require.NoError(t, err)

	value := metricstest.ScrapeMetrics(t).Reader(t)
	assert.InDelta(t, 3, value("ingest_events_received_total", trackerDoor), 0)
	assert.InDelta(t, 2, value("ingest_events_written_total", trackerDoor), 0)
	assert.Zero(t, value("ingest_events_written_total", map[string]string{"channel": "api", "platform": "none"}))
}

// An Event that claims a reserved action is refused alone: it counts as refused with the reason, and the
// other Event of the batch as written.
func TestARefusedTrackerEventIsCountedWithItsReason(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)

	// test writes: collecting the batch is the operation under test: the refusal it counts is asserted
	err := testhelper.CollectEvents(t.Context(), env.CollectAcme(t), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{VisitorID: "v-1", Action: "page_view"}, {VisitorID: "v-1", Action: systemevent.EmailOpened}},
	})
	require.ErrorContains(t, err, "is reserved for the system")

	value := metricstest.ScrapeMetrics(t).Reader(t)
	assert.InDelta(t, 2, value("ingest_events_received_total", trackerDoor), 0)
	assert.InDelta(t, 1, value("ingest_events_written_total", trackerDoor), 0)
	reserved := map[string]string{"channel": "tracker", "platform": "none", "reason": "reserved_action"}
	assert.InDelta(t, 1, value("ingest_refusals_total", reserved), 0)
}

// An Identify is an event of the tracker too: stored, it is written and counts the Contact it creates.
func TestTrackerIdentifyIsCountedWrittenAndAsAContactWrite(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)
	form := fakeCollectIdentifyForm(gofakeit.New(1))

	err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), form)

	require.NoError(t, err)
	value := metricstest.ScrapeMetrics(t).Reader(t)
	assert.InDelta(t, 1, value("ingest_events_received_total", trackerDoor), 0)
	assert.InDelta(t, 1, value("ingest_events_written_total", trackerDoor), 0)
	assert.InDelta(t, 1, value("contacts_writes_total", map[string]string{"op": "created", "origin": "tracker"}), 0)
}

// A refused Identify counts as refused and creates nothing.
func TestTrackerIdentifyIsCountedRefused(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)
	form := fakeCollectIdentifyForm(gofakeit.New(1))
	form.Email = collectapi.OptNilEmailAddress{}

	err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), form)

	require.ErrorContains(t, err, "subject_id, email or phone is required")
	value := metricstest.ScrapeMetrics(t).Reader(t)
	assert.InDelta(t, 1, value("ingest_events_received_total", trackerDoor), 0)
	assert.Zero(t, value("ingest_events_written_total", trackerDoor))
	assert.InDelta(t, 1, value("ingest_refusals_total", map[string]string{"channel": "tracker", "platform": "none", "reason": "invalid"}), 0)
	assert.Zero(t, value("contacts_writes_total", map[string]string{"op": "created", "origin": "tracker"}))
}
