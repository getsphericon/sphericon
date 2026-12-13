package testhelper

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
)

// Tracked is what an open or a click token names for the Outbound message id: the message and its
// Workspace, read from its row.
func (env *TestEnv) Tracked(tb testing.TB, messageID int64) messagetoken.Message {
	tb.Helper()
	msg, err := env.Unscoped.OutboundMessage.Get(tb.Context(), messageID)
	require.NoError(tb, err)
	return messagetoken.Message{WorkspaceID: msg.WorkspaceID, ID: msg.ID}
}
