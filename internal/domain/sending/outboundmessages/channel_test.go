package outboundmessages_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
)

// A Broadcast recipient given up before anything was claimed for it records its message on the
// Broadcast's Channel: Ada's recipient of Pacer's SMS Broadcast fails as an SMS message.
func TestARecipientGivenUpBeforeAClaimRecordsTheBroadcastsChannel(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	b := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastPacerSmsHelloID)
	rec := env.Unscoped.BroadcastRecipient.GetX(ctx, env.RecipientOf(ctx, b.ID, fixtures.ContactPacerAdaID))

	res, err := newModule(env).FailRecipient(ctx, scoped.New(env.DB, fixtures.PacerID), recipientFailure(b, rec, errors.New("content did not render")))

	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Failed, res.Outcome)
	msg := env.Unscoped.OutboundMessage.GetX(ctx, res.MessageID)
	assert.Equal(t, channels.SMS, msg.Channel)
}

// An Outbound message is always on a Channel of its own: none is assumed for a creation that names
// none.
func TestAMessageThatNamesNoChannelIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the creation without a Channel is the operation under test
	err := env.Unscoped.OutboundMessage.Create().SetWorkspaceID(fixtures.AcmeID).SetKind(messagekind.Transactional).
		SetDeliveryState(deliverystate.Pending).SetIdempotencyKey("tx:no-channel").SetDestination("a@example.com").Exec(t.Context())

	require.ErrorContains(t, err, `missing required field "OutboundMessage.channel"`)
	assert.False(t, env.Unscoped.OutboundMessage.Query().Where(outboundmessage.IdempotencyKey("tx:no-channel")).ExistX(t.Context()))
}
