package outboundmessages_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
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
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := newModule(env)
	alice := env.Unscoped.BroadcastRecipient.GetX(ctx, fixtures.BroadcastRecipientParkedAliceID)
	carol := env.Unscoped.BroadcastRecipient.GetX(ctx, fixtures.BroadcastRecipientParkedCarolID)
	bc := env.Unscoped.Broadcast.GetX(ctx, alice.BroadcastID)
	req := broadcastRequest(bc, env.VariantOf(ctx, bc.ID), alice, env.Unscoped.Contact.GetX(ctx, alice.ContactID))

	claimed, err := m.Send(ctx, s, req)
	require.NoError(t, err)
	failed, err := m.FailRecipient(ctx, s, recipientFailure(bc, carol, errors.New("content did not render")))
	require.NoError(t, err)

	require.Equal(t, outboundmessages.Sent, claimed.Outcome)
	require.Equal(t, outboundmessages.Failed, failed.Outcome)
	broadcasts := sendingsource.KindBroadcasts
	assert.Equal(t, &broadcasts, env.Unscoped.OutboundMessage.GetX(ctx, claimed.MessageID).SendingSource, "the claimed message")
	assert.Equal(t, &broadcasts, env.Unscoped.OutboundMessage.GetX(ctx, failed.MessageID).SendingSource, "the message failed before a claim")
}
