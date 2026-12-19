package channelstop

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

func TestViaOfReadsAWayOfStoppingAndRefusesAnyOtherValue(t *testing.T) {
	got, err := viaOf(events.UnsubscribedByLink)
	require.NoError(t, err)
	assert.Equal(t, unsubscribe.ViaLink, got)

	_, err = viaOf("carrier-pigeon")
	assert.Error(t, err)
}
