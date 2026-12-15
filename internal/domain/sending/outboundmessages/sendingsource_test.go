package outboundmessages_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// A Broadcast recipient's message names the Broadcasts' Sending source however its send ends: one
// recipient claimed and sent, another given up before anything was claimed for it.
func TestAClaimAndAnEarlyFailureRecordTheSameSendingSource(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	m := newModule(env)
	alice := env.Unscoped.BroadcastRecipient.GetX(ctx, fixtures.BroadcastRecipientParkedAliceID)
	carol := env.Unscoped.BroadcastRecipient.GetX(ctx, fixtures.BroadcastRecipientParkedCarolID)
	bc := env.Unscoped.Broadcast.GetX(ctx, alice.BroadcastID)
	req, err := outboundmessages.BroadcastRecipient(bc, alice, env.Unscoped.Contact.GetX(ctx, alice.ContactID))
	require.NoError(t, err)

	claimed, err := m.Send(ctx, s, req)
	require.NoError(t, err)
	failed, err := m.FailRecipient(ctx, s, outboundmessages.Failure{Recipient: carol, Channel: bc.Channel, Cause: errors.New("content did not render")})
	require.NoError(t, err)

	require.Equal(t, outboundmessages.Sent, claimed.Outcome)
	require.Equal(t, outboundmessages.Failed, failed.Outcome)
	broadcasts := sendingsource.KindBroadcasts
	assert.Equal(t, &broadcasts, env.Unscoped.OutboundMessage.GetX(ctx, claimed.MessageID).SendingSource, "the claimed message")
	assert.Equal(t, &broadcasts, env.Unscoped.OutboundMessage.GetX(ctx, failed.MessageID).SendingSource, "the message failed before a claim")
}
