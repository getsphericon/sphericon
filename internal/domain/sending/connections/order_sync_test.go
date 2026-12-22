package connections_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
)

// syncing is a store whose order subscription is active, unpaused and authorized.
func syncing() *ent.Connection {
	return &ent.Connection{
		ExternalAccount:        new("store"),
		AuthorizationEncrypted: "sealed",
	}
}

func TestAnActiveAuthorizedStoreIsReconciled(t *testing.T) {
	assert.True(t, connections.Reconcilable(syncing(), true))
}

func TestAStoreThatIsNotReconciled(t *testing.T) {
	cases := map[string]func(c *ent.Connection){
		"no external account":         func(c *ent.Connection) { c.ExternalAccount = nil },
		"paused":                      func(c *ent.Connection) { c.Paused = true },
		"its authorization withdrawn": func(c *ent.Connection) { c.AuthorizationEncrypted = "" },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			c := syncing()
			change(c)
			assert.False(t, connections.Reconcilable(c, true))
		})
	}
}

// A store is reconciled exactly when each of the four holds, whatever the rest of the row.
func TestReconcilableAgreesWithItsFourConditions(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		c := &ent.Connection{
			ExternalAccount:        rapid.SampledFrom([]*string{new("store"), nil}).Draw(rt, "account"),
			Paused:                 rapid.Bool().Draw(rt, "paused"),
			AuthorizationEncrypted: rapid.SampledFrom([]string{"", "sealed"}).Draw(rt, "authorization"),
		}
		active := rapid.Bool().Draw(rt, "active subscription")
		want := c.ExternalAccount != nil && active && !c.Paused && c.AuthorizationEncrypted != ""
		assert.Equal(t, want, connections.Reconcilable(c, active))
	})
}
