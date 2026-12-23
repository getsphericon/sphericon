package resources_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func endpointOf(eventTypes ...string) webhookendpoints.Endpoint {
	return webhookendpoints.Endpoint{WebhookEndpoint: &ent.WebhookEndpoint{EventTypes: eventTypes, Edges: ent.WebhookEndpointEdges{Health: &ent.WebhookEndpointHealth{}}}}
}

func TestAStoredSelectionIsReadBackAsItsKind(t *testing.T) {
	got, err := (&resources.ConverterImpl{}).WebhookEndpointToResource(endpointOf(systemevent.EmailOpened+":email", "order.paid"))

	require.NoError(t, err)
	system, ok := got.EventTypes[0].OneOf.GetSystemEventSelection()
	require.True(t, ok)
	assert.Equal(t, []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelEmail}, system.Channels)
	customer, ok := got.EventTypes[1].OneOf.GetCustomerEventSelection()
	require.True(t, ok)
	assert.Equal(t, "order.paid", customer.Action)
}

// A stored selection that cannot be read is refused: it is neither shown as fewer Channels than
// are stored nor as a customer's own event, which a client saving it back would subscribe to.
func TestAnUnreadableStoredSelectionIsRefused(t *testing.T) {
	_, err := (&resources.ConverterImpl{}).WebhookEndpointToResource(endpointOf(systemevent.EmailOpened + ":email,fax"))

	assert.ErrorContains(t, err, "the selection is unreadable")
}
