package connections_test

import (
	"testing"

	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// syncing is a Shopify store whose order subscription is active, unpaused and authorized.
func syncing() *ent.Connection {
	return &ent.Connection{
		ProviderID: shopify.ID, OrderSubscriptionState: connection.OrderSubscriptionStateActive,
		AuthorizationEncrypted: "sealed",
	}
}

func TestAnActiveAuthorizedStoreSyncsItsOrders(t *testing.T) {
	assert.True(t, connections.SyncsOrders(syncing()))
}

func TestAStoreThatSyncsNoOrders(t *testing.T) {
	cases := map[string]func(c *ent.Connection){
		"another provider":                 func(c *ent.Connection) { c.ProviderID = "smtp" },
		"a subscription still registering": func(c *ent.Connection) { c.OrderSubscriptionState = connection.OrderSubscriptionStateRegistering },
		"a subscription released":          func(c *ent.Connection) { c.OrderSubscriptionState = connection.OrderSubscriptionStateInactive },
		"paused":                           func(c *ent.Connection) { c.Paused = true },
		"its authorization withdrawn":      func(c *ent.Connection) { c.AuthorizationEncrypted = "" },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			c := syncing()
			change(c)
			assert.False(t, connections.SyncsOrders(c))
		})
	}
}

// A store syncs its orders exactly when each of the four holds, whatever the rest of the row.
func TestSyncsOrdersAgreesWithItsFourConditions(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		c := &ent.Connection{
			ProviderID: rapid.SampledFrom([]providers.ID{shopify.ID, "smtp"}).Draw(rt, "provider"),
			OrderSubscriptionState: rapid.SampledFrom([]connection.OrderSubscriptionState{
				connection.OrderSubscriptionStateInactive, connection.OrderSubscriptionStateRegistering,
				connection.OrderSubscriptionStateActive, connection.OrderSubscriptionStateReleasing,
			}).Draw(rt, "state"),
			Paused:                 rapid.Bool().Draw(rt, "paused"),
			AuthorizationEncrypted: rapid.SampledFrom([]string{"", "sealed"}).Draw(rt, "authorization"),
		}
		want := c.ProviderID == shopify.ID && c.OrderSubscriptionState == connection.OrderSubscriptionStateActive &&
			!c.Paused && c.AuthorizationEncrypted != ""
		assert.Equal(t, want, connections.SyncsOrders(c))
	})
}
