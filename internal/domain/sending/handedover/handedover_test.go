package handedover_test

import (
	"testing"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/handedover"
)

func TestHandedOverAreTheSentAndTheUnconfirmed(t *testing.T) {
	assert.Equal(t, []outboundmessage.DeliveryState{outboundmessage.DeliveryStateSent, outboundmessage.DeliveryStateUnconfirmed}, handedover.States())
	assert.Equal(t, []outboundmessage.DeliveryState{outboundmessage.DeliveryStateSent, outboundmessage.DeliveryStateUnconfirmed, outboundmessage.DeliveryStateSkipped},
		handedover.With(outboundmessage.DeliveryStateSkipped))
}

func TestCountedIsASentMessageThatWasNotCaptured(t *testing.T) {
	s := sql.Dialect(dialect.Postgres).Select("*").From(sql.Table(outboundmessage.Table))
	handedover.Counted()(s)

	query, args := s.Query()

	assert.Equal(t, `SELECT * FROM "outbound_messages" WHERE "outbound_messages"."delivery_state" = $1 AND NOT "outbound_messages"."captured"`, query)
	assert.Equal(t, []any{outboundmessage.DeliveryStateSent}, args)
}

func TestTheMarketingStreamIsTheBroadcastAndAutomationKinds(t *testing.T) {
	assert.Equal(t, []outboundmessage.Kind{outboundmessage.KindBroadcast, outboundmessage.KindAutomation}, handedover.MarketingKinds())
}
