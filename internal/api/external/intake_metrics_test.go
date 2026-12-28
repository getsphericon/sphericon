package external_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
)

var apiDoor = map[string]string{"channel": "api", "platform": "none"}

func apiEvent(action string) externalapi.EventInput {
	return externalapi.EventInput{SubjectID: externalapi.NewOptNilString("metrics-person"), Action: action}
}

// Each Event of a batch is counted where it is read and stored: the batch is received as many
// Events as it holds and written as many as were stored, so a refused item counts as refused with
// its reason and not as written, and the repeat of a client event id counts as neither.
func TestEventsOfTheExternalAPIAreCountedReceivedWrittenAndRefused(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)

	repeated := apiEvent("Plan Viewed")
	repeated.ClientEventID = externalapi.NewOptNilClientEventID("evt-1")
	_, err := c.EventsCreate(t.Context(), &externalapi.RecordEventsInput{Events: []externalapi.EventInput{
		apiEvent("Plan Viewed"), repeated, repeated, apiEvent("message.sent"), apiEvent(" "),
	}}, externalapi.EventsCreateParams{})
	require.NoError(t, err)

	value := metricstest.ScrapeMetrics(t).Reader(t)
	assert.InDelta(t, 5, value("ingest_events_received_total", apiDoor), 0)
	assert.InDelta(t, 2, value("ingest_events_written_total", apiDoor), 0, "the repeat of evt-1 is no new Event")
	reason := func(r string) map[string]string {
		return map[string]string{"channel": "api", "platform": "none", "reason": r}
	}
	assert.InDelta(t, 1, value("ingest_refusals_total", reason("reserved_action")), 0)
	assert.InDelta(t, 1, value("ingest_refusals_total", reason("rejected")), 0)
}

// A Backfill is stored, so it is written.
func TestABackfillOfTheExternalAPIIsCountedWritten(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)

	past := apiEvent("Plan Viewed")
	past.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(env.FixturesNow().AddDate(0, 0, -30)))
	past.ClientEventID = externalapi.NewOptNilClientEventID("metrics-past")
	_, err := c.EventsCreate(t.Context(), &externalapi.RecordEventsInput{Backfill: externalapi.NewOptBool(true), Events: []externalapi.EventInput{past}}, externalapi.EventsCreateParams{})
	require.NoError(t, err)

	value := metricstest.ScrapeMetrics(t).Reader(t)
	assert.InDelta(t, 1, value("ingest_events_received_total", apiDoor), 0)
	assert.InDelta(t, 1, value("ingest_events_written_total", apiDoor), 0)
}

// A Contact the API creates, edits and erases is counted under the origin api, and an edit that
// changes nothing counts no write.
func TestContactWritesOfTheExternalAPIAreCountedByOperation(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsErase)
	ctx := t.Context()

	created, err := c.ContactsCreate(ctx, &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress("new-person@example.com")}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	_, err = c.ContactsUpdate(ctx, &externalapi.UpdateContactInput{FirstName: externalapi.NewOptNilContactName("Renamed")},
		externalapi.ContactsUpdateParams{ContactID: entityIDString(fixtures.ContactBobID), IfMatch: testhelper.ETag(env.ContactRevision(ctx, t, testhelper.Key(entityIDString(fixtures.ContactBobID))))})
	require.NoError(t, err)
	err = c.ContactsDelete(ctx, externalapi.ContactsDeleteParams{ContactID: created.Response.ID})
	require.NoError(t, err)

	value := metricstest.ScrapeMetrics(t).Reader(t)
	for op, want := range map[string]float64{"created": 1, "updated": 1, "erased": 1, "merged": 0} {
		got := value("contacts_writes_total", map[string]string{"op": op, "origin": "api"})
		assert.InDelta(t, want, got, 0, op)
	}
	assert.Zero(t, value("contacts_writes_total", map[string]string{"op": "created", "origin": "manual"}))
}
