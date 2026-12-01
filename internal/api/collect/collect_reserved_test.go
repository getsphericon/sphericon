package collect_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A tracked event never claims one of the system's actions, and the whole batch is refused.
func TestCollectRefusesReservedActions(t *testing.T) {
	env := testhelper.Setup(t)

	err := env.CollectAcme(t).CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{
			{VisitorId: "v-1", Action: "page_view"},
			{VisitorId: "v-1", Action: systemevent.EmailOpened},
			{VisitorId: "v-1", Action: systemevent.TelegramBound},
		},
	})
	refused := testhelper.CollectRefusal(t, err, http.StatusUnprocessableEntity)
	detail := refused.Detail.Or("")
	assert.Contains(t, detail, "reserved")
	published := env.QueuedEnvelopes(t)
	assert.Empty(t, published, "nothing of the batch is published")
}

// The sms. namespace is the system's: a tracked event cannot claim a text was received, delivered
// or clicked.
func TestCollectRefusesSMSActions(t *testing.T) {
	env := testhelper.Setup(t)

	err := env.CollectAcme(t).CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{VisitorId: "v-1", Action: systemevent.SmsReceived}},
	})
	refused := testhelper.CollectRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Detail.Or(""), "reserved")
	published := env.QueuedEnvelopes(t)
	assert.Empty(t, published, "nothing is published")
}
