package outboundmessages_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
)

func TestADeliveryReportMovesASentMessageAndABounceWinsOverAnEarlierDelivery(t *testing.T) {
	reported := time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)

	sent := outboundmessages.DeliveryStateOf(&ent.OutboundMessage{DeliveryState: deliverystate.Sent})
	delivered := outboundmessages.DeliveryStateOf(&ent.OutboundMessage{DeliveryState: deliverystate.Sent, DeliveredAt: &reported})
	bounced := outboundmessages.DeliveryStateOf(&ent.OutboundMessage{DeliveryState: deliverystate.Sent, DeliveredAt: &reported, BouncedAt: &reported})

	undelivered := outboundmessages.DeliveryStateOf(&ent.OutboundMessage{DeliveryState: deliverystate.Sent, UndeliveredAt: &reported})

	assert.Equal(t, outboundmessages.DeliverySent, sent)
	assert.Equal(t, outboundmessages.DeliveryUndelivered, undelivered)
	assert.Equal(t, outboundmessages.DeliveryDelivered, delivered)
	assert.Equal(t, outboundmessages.DeliveryBounced, bounced)
}

func TestTheSendsOwnDecisionIsTheDeliveryStateWhateverTheProviderReported(t *testing.T) {
	reported := time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)

	pending := outboundmessages.DeliveryStateOf(&ent.OutboundMessage{DeliveryState: deliverystate.Pending})
	skipped := outboundmessages.DeliveryStateOf(&ent.OutboundMessage{DeliveryState: deliverystate.Skipped, BouncedAt: &reported})
	failed := outboundmessages.DeliveryStateOf(&ent.OutboundMessage{DeliveryState: deliverystate.Failed, DeliveredAt: &reported})

	assert.Equal(t, outboundmessages.DeliveryPending, pending)
	assert.Equal(t, outboundmessages.DeliverySkipped, skipped)
	assert.Equal(t, outboundmessages.DeliveryFailed, failed)
}

// A list narrowed to a delivery state holds exactly the messages that show it, whatever mix of
// reports a message has. Each case names a fixture message in the state.
func TestAListOfADeliveryStateHoldsTheMessagesThatShowIt(t *testing.T) {
	for state, c := range map[outboundmessages.DeliveryState]struct{ workspace, message int64 }{
		outboundmessages.DeliveryPending:     {fixtures.AcmeID, fixtures.OutboundMessageStaleClaimID},
		outboundmessages.DeliverySent:        {fixtures.AcmeID, fixtures.OutboundMessageWelcomeID},
		outboundmessages.DeliveryDelivered:   {fixtures.GothamID, fixtures.OutboundMessageGothamGoogleClickedID},
		outboundmessages.DeliveryBounced:     {fixtures.AcmeID, fixtures.OutboundMessageAutomationTrackedID},
		outboundmessages.DeliveryUndelivered: {fixtures.GothamID, fixtures.OutboundMessageGothamUndeliveredID},
		outboundmessages.DeliverySkipped:     {fixtures.AcmeID, fixtures.OutboundMessageSkippedID},
		outboundmessages.DeliveryFailed:      {fixtures.AcmeID, fixtures.OutboundMessageFailedID},
		outboundmessages.DeliveryUnconfirmed: {fixtures.MeterID, fixtures.OutboundMessageMeterUnconfirmedID},
	} {
		t.Run(string(state), func(t *testing.T) {
			env := testhelper.Setup(t)
			s := scoped.New(env.DB, c.workspace)
			showing := lo.Filter(messagesBy(t, s, outboundmessages.ListFilter{}), func(msg *ent.OutboundMessage, _ int) bool {
				return outboundmessages.DeliveryStateOf(msg) == state
			})

			listed := messageIDs(messagesBy(t, s, outboundmessages.ListFilter{DeliveryStates: []outboundmessages.DeliveryState{state}}))

			assert.Contains(t, listed, c.message)
			assert.Equal(t, messageIDs(showing), listed)
		})
	}
}

// messagesBy reads every page of the Workspace's messages that f keeps.
func messagesBy(t *testing.T, s *scoped.Scoped, f outboundmessages.ListFilter) []*ent.OutboundMessage {
	t.Helper()
	var all []*ent.OutboundMessage
	for number, pages := 1, 1; number <= pages; number++ {
		page, err := outboundmessages.NewMessages().List(t.Context(), s, pagination.Params{Page: number, PageSize: 100}, f)
		require.NoError(t, err)
		all = append(all, page.Items...)
		pages = page.TotalPages
	}
	return all
}

func messageIDs(messages []*ent.OutboundMessage) []int64 {
	return lo.Map(messages, func(msg *ent.OutboundMessage, _ int) int64 { return msg.ID })
}
