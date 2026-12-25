package outboundmessages_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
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
// reports a message has: over the fixtures of Workspaces that hold every state between them.
func TestAListOfADeliveryStateHoldsTheMessagesThatShowIt(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)
	states := []outboundmessages.DeliveryState{
		outboundmessages.DeliveryPending, outboundmessages.DeliverySent, outboundmessages.DeliveryDelivered, outboundmessages.DeliveryBounced,
		outboundmessages.DeliveryUndelivered, outboundmessages.DeliverySkipped, outboundmessages.DeliveryFailed, outboundmessages.DeliveryUnconfirmed,
	}
	shown := map[outboundmessages.DeliveryState]int{}
	for _, workspace := range []int64{fixtures.AcmeID, fixtures.GothamID, fixtures.MeterID} {
		s := env.DB.Scoped(workspace)
		byState := lo.GroupBy(messagesBy(t, m, s, outboundmessages.ListFilter{}), outboundmessages.DeliveryStateOf)
		for _, state := range states {
			listed := messagesBy(t, m, s, outboundmessages.ListFilter{DeliveryState: state})

			want, got := messageIDs(byState[state]), messageIDs(listed)
			assert.Equal(t, want, got, "%s in Workspace %d", state, workspace)
			shown[state] += len(got)
		}
	}
	for _, state := range states {
		assert.Positive(t, shown[state], "the fixtures hold a %s message", state)
	}
}

// messagesBy reads every page of the Workspace's messages that f keeps.
func messagesBy(t *testing.T, m *outboundmessages.Module, s *ent.Scoped, f outboundmessages.ListFilter) []*ent.OutboundMessage {
	t.Helper()
	var all []*ent.OutboundMessage
	for number, pages := 1, 1; number <= pages; number++ {
		page, err := m.List(t.Context(), s, pagination.Params{Page: number, PageSize: 100}, f)
		require.NoError(t, err)
		all = append(all, page.Items...)
		pages = page.TotalPages
	}
	return all
}

func messageIDs(messages []*ent.OutboundMessage) []int64 {
	return lo.Map(messages, func(msg *ent.OutboundMessage, _ int) int64 { return msg.ID })
}
