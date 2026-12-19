package connections_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/vocabulary/ordersubscription"
)

// syncing is a store whose order subscription is active, unpaused and authorized.
func syncing() *ent.Connection {
	return &ent.Connection{
		ExternalAccount: new("store"), OrderSubscriptionState: ordersubscription.Active,
		AuthorizationEncrypted: "sealed",
	}
}

func TestAnActiveAuthorizedStoreSyncsItsOrders(t *testing.T) {
	assert.True(t, connections.SyncsOrders(syncing()))
}

func TestAStoreThatSyncsNoOrders(t *testing.T) {
	cases := map[string]func(c *ent.Connection){
		"no external account":              func(c *ent.Connection) { c.ExternalAccount = nil },
		"a subscription still registering": func(c *ent.Connection) { c.OrderSubscriptionState = ordersubscription.Registering },
		"a subscription released":          func(c *ent.Connection) { c.OrderSubscriptionState = ordersubscription.Inactive },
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
			ExternalAccount: rapid.SampledFrom([]*string{new("store"), nil}).Draw(rt, "account"),
			OrderSubscriptionState: rapid.SampledFrom([]ordersubscription.State{
				ordersubscription.Inactive, ordersubscription.Registering,
				ordersubscription.Active, ordersubscription.Releasing,
			}).Draw(rt, "state"),
			Paused:                 rapid.Bool().Draw(rt, "paused"),
			AuthorizationEncrypted: rapid.SampledFrom([]string{"", "sealed"}).Draw(rt, "authorization"),
		}
		want := c.ExternalAccount != nil && c.OrderSubscriptionState == ordersubscription.Active &&
			!c.Paused && c.AuthorizationEncrypted != ""
		assert.Equal(t, want, connections.SyncsOrders(c))
	})
}
