package broadcasts

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Sends already recorded under the stored key format must still deduplicate after an upgrade, so
// the format is pinned here: a recipient's key names the recipient alone.
func TestARecipientRequestKeepsTheStoredKeyFormat(t *testing.T) {
	b := &ent.Broadcast{ID: 3, Channel: channels.Email}
	rec := &ent.BroadcastRecipient{ID: 42, BroadcastID: 3, ContactID: 9}

	req, err := recipientRequest(b, rec, &ent.Contact{ID: 9})

	require.NoError(t, err)
	assert.Equal(t, "broadcast:42", req.Key)
	assert.Equal(t, "broadcast:42", recipientFailure(b, rec, assert.AnError).Key, "the failure of the recipient is recorded under the same key")
}
