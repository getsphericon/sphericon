package webhookendpoints_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestASelectionOfAKnownChannelIsReadable(t *testing.T) {
	got := webhookendpoints.SelectionOf(systemevent.EmailOpened + ":email")

	assert.False(t, got.Unreadable())
	assert.Equal(t, []channels.Channel{channels.Email}, got.Channels)
}

// A suffix that names no Channel makes the whole selection unreadable: it keeps none of the
// Channels it did read, so no reader mistakes the rest for a narrower or wider subscription.
func TestASelectionWithAnUnknownChannelIsUnreadableAsAWhole(t *testing.T) {
	got := webhookendpoints.SelectionOf(systemevent.EmailOpened + ":email,fax")

	assert.True(t, got.Unreadable())
	assert.Empty(t, got.Channels)
	assert.Empty(t, got.EventType())
}
