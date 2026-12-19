package handedover_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/handedover"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
)

// The messages the tests ask about, each a fixture: a skipped Transactional one, a sent Broadcast
// one, a sent Automation one that the Test inbox captured and an unconfirmed Broadcast one.
var asked = []int64{
	fixtures.OutboundMessageSkippedID, fixtures.OutboundMessageGlobexUsageID,
	fixtures.OutboundMessageGlobexAutomationCapturedID, fixtures.OutboundMessageMeterUnconfirmedID,
}

func TestHandedOverAreTheSentAndTheUnconfirmed(t *testing.T) {
	env := testhelper.Setup(t)

	ids, err := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.IDIn(asked...), outboundmessage.DeliveryStateIn(handedover.States()...)).IDs(t.Context())
	require.NoError(t, err)

	assert.ElementsMatch(t, []int64{
		fixtures.OutboundMessageGlobexUsageID, fixtures.OutboundMessageGlobexAutomationCapturedID, fixtures.OutboundMessageMeterUnconfirmedID,
	}, ids)
}

func TestHandedOverWithAnotherStateTakesThatStateToo(t *testing.T) {
	env := testhelper.Setup(t)

	ids, err := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.IDIn(asked...), outboundmessage.DeliveryStateIn(handedover.With(deliverystate.Skipped)...)).IDs(t.Context())
	require.NoError(t, err)

	assert.ElementsMatch(t, asked, ids)
}

func TestCountedIsASentMessageThatWasNotCaptured(t *testing.T) {
	env := testhelper.Setup(t)

	ids, err := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.IDIn(asked...), handedover.Counted()).IDs(t.Context())
	require.NoError(t, err)

	assert.Equal(t, []int64{fixtures.OutboundMessageGlobexUsageID}, ids)
}

func TestTheMarketingStreamIsTheBroadcastsAndTheAutomations(t *testing.T) {
	env := testhelper.Setup(t)

	ids, err := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.IDIn(asked...), outboundmessage.KindIn(handedover.MarketingKinds()...)).IDs(t.Context())
	require.NoError(t, err)

	assert.ElementsMatch(t, []int64{
		fixtures.OutboundMessageGlobexUsageID, fixtures.OutboundMessageGlobexAutomationCapturedID, fixtures.OutboundMessageMeterUnconfirmedID,
	}, ids)
}
