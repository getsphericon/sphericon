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

	sent := outboundmessages.DeliveryStatusOf(&ent.OutboundMessage{Status: outboundmessage.StatusSent})
	delivered := outboundmessages.DeliveryStatusOf(&ent.OutboundMessage{Status: outboundmessage.StatusSent, DeliveredAt: &reported})
	bounced := outboundmessages.DeliveryStatusOf(&ent.OutboundMessage{Status: outboundmessage.StatusSent, DeliveredAt: &reported, BouncedAt: &reported})

	assert.Equal(t, outboundmessages.DeliverySent, sent)
	assert.Equal(t, outboundmessages.DeliveryDelivered, delivered)
	assert.Equal(t, outboundmessages.DeliveryBounced, bounced)
}

func TestTheSendsOwnDecisionIsTheStatusWhateverTheProviderReported(t *testing.T) {
	reported := time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)

	pending := outboundmessages.DeliveryStatusOf(&ent.OutboundMessage{Status: outboundmessage.StatusPending})
	skipped := outboundmessages.DeliveryStatusOf(&ent.OutboundMessage{Status: outboundmessage.StatusSkipped, BouncedAt: &reported})
	failed := outboundmessages.DeliveryStatusOf(&ent.OutboundMessage{Status: outboundmessage.StatusFailed, DeliveredAt: &reported})

	assert.Equal(t, outboundmessages.DeliveryPending, pending)
	assert.Equal(t, outboundmessages.DeliverySkipped, skipped)
	assert.Equal(t, outboundmessages.DeliveryFailed, failed)
}
