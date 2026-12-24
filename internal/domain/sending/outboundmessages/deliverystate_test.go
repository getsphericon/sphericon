package outboundmessages_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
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
