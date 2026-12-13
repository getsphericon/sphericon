package testhelper

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
)

// Tracked is what an open or a click token names for the Outbound message id: the message and its
// Workspace, read from its row.
func (env *TestEnv) Tracked(tb testing.TB, messageID int64) messagetoken.Message {
	tb.Helper()
	msg, err := env.Unscoped.OutboundMessage.Get(tb.Context(), messageID)
	require.NoError(tb, err)
	return messagetoken.Message{WorkspaceID: msg.WorkspaceID, ID: msg.ID}
}

// UnsubscribeTokenOf is the token of the unsubscribe link of the Outbound message, minted from its row
// as its send mints it: a text opts its number out of every SMS of the Workspace, any other message
// opts its destination out of its own Sending source, and the link names the Contact, the
// Broadcast and the message. It is for a test about what the link does once followed, whose
// message is a fixture row, so that no send has to produce the text that carries it.
func (env *TestEnv) UnsubscribeTokenOf(tb testing.TB, messageID int64) string {
	tb.Helper()
	msg, err := env.Unscoped.OutboundMessage.Get(tb.Context(), messageID)
	require.NoError(tb, err)
	var source sendingsource.Source
	switch msg.Channel {
	case channels.SMS:
		source = sendingsource.Everything()
	case channels.Email, channels.Telegram:
		source, err = sendingsource.Of(*msg.SendingSource, msg.AutomationID)
		require.NoError(tb, err)
	}
	target := linktarget.Unsubscribe{
		Channel: msg.Channel, Source: source, Destination: msg.Destination, WorkspaceID: msg.WorkspaceID,
		OutboundMessageID: msg.ID,
	}
	if msg.ContactID != nil {
		target.ContactID = *msg.ContactID
	}
	if msg.BroadcastID != nil {
		target.BroadcastID = *msg.BroadcastID
	}
	url, err := env.Tracker.UnsubscribeURL(target)
	require.NoError(tb, err)
	_, token, ok := strings.Cut(url, "/e/u/")
	require.True(tb, ok, "the unsubscribe link %q has no /e/u/ path", url)
	return token
}
