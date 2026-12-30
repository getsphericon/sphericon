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
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A change made over MCP with an API token carries the token, as one made over /api does, and one made
// through an Agent connection carries none (ADR 0420).
func TestAToolCallMarksItsChangesWithTheAPITokenAlone(t *testing.T) {
	for name, tc := range map[string]struct {
		bearer func(*testing.T, *testhelper.TestEnv) string
		want   events.ChangeSource
	}{
		"an API token": {func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.ScopedBearerFor(t, fixtures.HalcyonID, apitokens.ScopeContactsWrite, apitokens.ScopeEventsWrite)
		}, events.ChangeSource{APITokenID: fixtures.HalcyonCrmTokenID}},
		"an Agent connection": {func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.AgentConnectionBearerIn(t, fixtures.HalcyonID, fixtures.HalcyonOwnerHalEmail, withSend...)
		}, events.ChangeSource{}},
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
