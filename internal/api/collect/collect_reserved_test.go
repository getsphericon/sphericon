package collect_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A tracked event never claims one of the system's actions. It is refused alone, with the problem it
// would have been answered with, and the other events of the batch are recorded (ADR 0356).
func TestCollectRefusesOnlyTheEventsOfReservedActions(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := env.CollectAcme(t).CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{
		SentAt: collectapi.Timestamp(time.Now()),
		Events: []collectapi.CollectEventInput{
			{VisitorID: "v-1", ClientEventID: "evt-1", Action: systemevent.EmailOpened},
			{VisitorID: "v-1", ClientEventID: "evt-2", Action: "page_view"},
			{VisitorID: "v-1", ClientEventID: "evt-3", Action: strings.Repeat("a", 256)},
		},
	})

	require.NoError(t, err)
	statuses := lo.Map(res.Results, func(r collectapi.CollectEventResult, _ int) collectapi.CollectEventStatus { return r.Status })
	assert.Equal(t, []collectapi.CollectEventStatus{collectapi.CollectEventStatusFailed, collectapi.CollectEventStatusAccepted, collectapi.CollectEventStatusFailed}, statuses)
	assert.Contains(t, res.Results[0].Error.Value.Detail.Or(""), "reserved")
	pointers := lo.Map(res.Results[2].Error.Value.Errors, func(f collectapi.FieldProblem, _ int) string { return f.Pointer })
	assert.Equal(t, []string{"/events/2/action"}, pointers)
	recorded := testhelper.Queued[*events.CollectedEvent](t, env, events.NameCollected)
	assert.Equal(t, []string{"page_view"}, lo.Map(recorded, func(e *events.CollectedEvent, _ int) string { return e.Action }))
}

// The sms. namespace is the system's: a tracked event cannot claim a text was received, delivered
// or clicked.
func TestCollectRefusesSMSActions(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: collecting a reserved action is the operation under test: its refusal is asserted
	err := testhelper.CollectEvents(t.Context(), env.CollectAcme(t), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{VisitorID: "v-1", Action: systemevent.SmsReceived}},
	})
	refused := testhelper.CollectRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "reserved")
	published := env.QueuedEnvelopes(t)
	assert.Empty(t, published, "nothing is published")
}
