package outboundmessages_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
)

func TestADeliveryReportMovesASentMessageAndABounceWinsOverAnEarlierDelivery(t *testing.T) {
	reported := time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)

	sent := outboundmessages.DeliveryStateOf(&ent.OutboundMessage{DeliveryState: outboundmessage.DeliveryStateSent})
	delivered := outboundmessages.DeliveryStateOf(&ent.OutboundMessage{DeliveryState: outboundmessage.DeliveryStateSent, DeliveredAt: &reported})
	bounced := outboundmessages.DeliveryStateOf(&ent.OutboundMessage{DeliveryState: outboundmessage.DeliveryStateSent, DeliveredAt: &reported, BouncedAt: &reported})

	assert.Equal(t, outboundmessages.DeliverySent, sent)
	assert.Equal(t, outboundmessages.DeliveryDelivered, delivered)
	assert.Equal(t, outboundmessages.DeliveryBounced, bounced)
}

func TestTheSendsOwnDecisionIsTheDeliveryStateWhateverTheProviderReported(t *testing.T) {
	reported := time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)

	pending := outboundmessages.DeliveryStateOf(&ent.OutboundMessage{DeliveryState: outboundmessage.DeliveryStatePending})
	skipped := outboundmessages.DeliveryStateOf(&ent.OutboundMessage{DeliveryState: outboundmessage.DeliveryStateSkipped, BouncedAt: &reported})
	failed := outboundmessages.DeliveryStateOf(&ent.OutboundMessage{DeliveryState: outboundmessage.DeliveryStateFailed, DeliveredAt: &reported})

	assert.Equal(t, outboundmessages.DeliveryPending, pending)
	assert.Equal(t, outboundmessages.DeliverySkipped, skipped)
	assert.Equal(t, outboundmessages.DeliveryFailed, failed)
}
