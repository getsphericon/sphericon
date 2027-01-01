package external_test

import (
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/event"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// knownEvent is an Event of Alice, named by her address: her fixture Contact holds no subject id.
func knownEvent(clientEventID string) externalapi.EventInput {
	in := personEvent("", clientEventID)
	in.SubjectID = externalapi.OptNilString{}
	in.Email = externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(fixtures.ContactAliceEmail))
	return in
}

// personEvent is an Event of subject that happened before eventsNow, with the client's id.
func personEvent(subject, clientEventID string) externalapi.EventInput {
	return externalapi.EventInput{
		SubjectID:     externalapi.NewOptNilString(subject),
		Action:        "warned",
		ClientEventID: externalapi.NewOptNilClientEventID(externalapi.ClientEventID(clientEventID)),
		OccurredAt:    externalapi.NewOptNilTimestamp(externalapi.Timestamp(eventsNow.Add(-time.Hour))),
	}
}

// warningsOf are the warnings of each Event of a request, in request order, every one accepted.
func warningsOf(t *testing.T, c *externalapi.Client, backfill bool, events ...externalapi.EventInput) [][]externalapi.EventWarning {
	t.Helper()
	// test writes: the Events are the operation under test, and every caller checks the answer
	answer, err := c.EventsCreate(t.Context(), &externalapi.RecordEventsInput{
		Backfill: externalapi.NewOptBool(backfill), Events: events,
	}, externalapi.EventsCreateParams{})
	require.NoError(t, err)
	statuses := lo.Map(answer.Results, func(r externalapi.EventResult, _ int) externalapi.EventResultStatus { return r.Status })
	accepted := lo.RepeatBy(len(events), func(int) externalapi.EventResultStatus { return externalapi.EventResultStatusAccepted })
	require.Equal(t, accepted, statuses)
	return lo.Map(answer.Results, func(r externalapi.EventResult, _ int) []externalapi.EventWarning { return r.Warnings })
}

func TestABackfilledEventOfAnUnknownPersonIsAcceptedWithAWarning(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)

	got := warningsOf(t, c, true, personEvent("nobody-1", "warned-unknown"), knownEvent("warned-known"), personEvent("nobody-2", "warned-other"))

	notFound := []externalapi.EventWarning{externalapi.EventWarningContactNotFound}
	assert.Equal(t, [][]externalapi.EventWarning{notFound, nil, notFound}, got)
}

// PeopleDesk's load took "warned-unknown" already: the Event sent again says the same.
func TestARepeatedBackfillWarnsTheSame(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.PeopleDeskID, apitokens.ScopeEventsWrite))

	repeated := warningsOf(t, c, true, personEvent("nobody-1", "warned-unknown"))

	assert.Equal(t, [][]externalapi.EventWarning{{externalapi.EventWarningContactNotFound}}, repeated)
	recorded := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.PeopleDeskID), event.Action("warned")).IDsX(t.Context())
	assert.Empty(t, recorded, "the load's Event is not recorded again")
	published := queuedCollected(t, env)
	assert.Empty(t, published, "no live Event reaches a consumer")
}

func TestALiveEventOfAnUnknownPersonHasNoWarning(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)

	got := warningsOf(t, c, false, personEvent("nobody-live", "warned-live"))

	assert.Equal(t, [][]externalapi.EventWarning{nil}, got)
}

// Acme takes the orders of storefront/forwarded-only from a forwarded copy alone, so the API's own
// report records nothing, and there is no Event to say a Contact is missing from.
func TestAnOrderOfAnotherFeedRecordsNothingAndHasNoWarning(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	order := personEvent("nobody-order", "warned-order")
	order.Action = "Order Completed"
	order.Properties = externalapi.NewOptNilJSONObject(externalapi.JSONObject{
		"order_id": jx.Raw(`"W-1"`), "total": jx.Raw(`5`), "currency": jx.Raw(`"USD"`),
		"order_system": jx.Raw(`"storefront"`), "order_store": jx.Raw(`"forwarded-only"`),
	})

	got := warningsOf(t, c, true, order)

	assert.Equal(t, [][]externalapi.EventWarning{nil}, got)
}
