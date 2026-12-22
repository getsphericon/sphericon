package events_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The System events the bus records are exactly the contract's SystemEventAction, generated into
// systemevent.Actions: every bus type whose events are stored as Events, but for a customer's
// collected event, which carries its own action.
// A new contract System event, on either side, fails here until the other side has it too.
func TestEverySystemEventIsTheContracts(t *testing.T) {
	recorded := lo.Filter(registry.Names(), func(name string, _ int) bool {
		return !registry.IsUnprojected(name) && name != events.NameCollected
	})

	assert.ElementsMatch(t, systemevent.Actions, recorded)
	for _, action := range recorded {
		capability, known := systemevent.ForAction(action)
		require.True(t, known, "missing capability for %s", action)
		assert.Equal(t, registry.KeptOnErasure(action), capability.Erasure == "anonymize", action)
		assert.Contains(t, registry.WebhookTypes(), action)
		assert.True(t, capability.Allows(systemevent.UseHistory, nil), action)
		assert.True(t, capability.Allows(systemevent.UseWebhook, nil), action)
	}
	assert.False(t, registry.KeptOnErasure("purchase"), "a customer's own action is deleted on a Contact's Erasure")
}
