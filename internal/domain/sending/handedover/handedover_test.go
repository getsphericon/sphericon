package handedover_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/handedover"
)

func TestHandedOverAreTheSentAndTheUnconfirmed(t *testing.T) {
	assert.Equal(t, []outboundmessage.DeliveryState{outboundmessage.DeliveryStateSent, outboundmessage.DeliveryStateUnconfirmed}, handedover.States())
	assert.Equal(t, []outboundmessage.DeliveryState{outboundmessage.DeliveryStateSent, outboundmessage.DeliveryStateUnconfirmed, outboundmessage.DeliveryStateSkipped},
		handedover.With(outboundmessage.DeliveryStateSkipped))
}
