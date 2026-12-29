package mcpserver_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/changesource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A change made over MCP is marked as one made over /api: an API token by its id, an Agent connection by
// its kind alone (ADR 0421).
func TestAToolCallMarksItsChangesWithItsCredential(t *testing.T) {
	for name, tc := range map[string]struct {
		bearer func(*testing.T, *testhelper.TestEnv) string
		want   events.ChangeSource
	}{
		"an API token": {func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.ScopedBearerFor(t, fixtures.HalcyonID, apitokens.ScopeContactsWrite, apitokens.ScopeEventsWrite)
		}, events.ChangeSource{Kind: changesource.APIToken, APITokenID: fixtures.HalcyonCrmTokenID}},
		"an Agent connection": {func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.AgentConnectionBearerIn(t, fixtures.HalcyonID, fixtures.HalcyonOwnerHalEmail, withSend...)
		}, events.ChangeSource{Kind: changesource.AgentConnection}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			s := env.MCPClient(t, tc.bearer(t, env))

			res := call(t, s, "contacts_create", map[string]any{"email": "tool@halcyon.example"})

			require.False(t, res.IsError, res.Text)
			sources := lo.Map(env.QueuedEnvelopes(t, systemevent.ContactCreated), func(e events.Envelope, _ int) events.ChangeSource { return e.ChangeSource })
			assert.Equal(t, []events.ChangeSource{tc.want}, sources)
		})
	}
}
