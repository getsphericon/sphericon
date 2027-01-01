package external_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An Agent connection's token was issued for /mcp (ADR 0016): the tool call /mcp dispatches is served.
func TestAnAgentConnectionsTokenReachesTheAPIThroughMCP(t *testing.T) {
	env := testhelper.Setup(t)
	agent := env.ExternalOverMCP(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, authorScopes...))

	_, err := agent.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{})

	require.NoError(t, err)
}

// The same token sent to /api from outside is refused.
func TestAnAgentConnectionsTokenIsRefusedByTheAPIFromOutside(t *testing.T) {
	env := testhelper.Setup(t)
	direct := env.ExternalWithToken(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, authorScopes...))

	_, err := direct.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{})

	refused := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Contains(t, refused.Detail.Or(""), "/mcp only")
}

// The refusal holds also when the request is authenticated early for its Idempotency-Key.
func TestAnAgentConnectionsTokenIsRefusedWithAnIdempotencyKeyToo(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, authorScopes...)
	keyed := env.ExternalVia(t, bearer, externalapi.WithRequestEditor(func(_ context.Context, req *http.Request) error {
		req.Header.Set("Idempotency-Key", "agent-key")
		return nil
	}))
	form := &externalapi.CreateEmailBroadcastInput{Name: "By a script"}

	// test writes: the create is the operation under test: it is refused
	_, err := testhelper.CreateEmailBroadcast(t.Context(), keyed, form)

	refused := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Contains(t, refused.Detail.Or(""), "/mcp only")
	created, err := env.Unscoped.Broadcast.Query().Where(broadcast.Name("By a script")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, created)
}

// A User's own key and the Workspace's are issued for /api and stay so.
func TestAPersonalTokenAndAnAPITokenReachTheAPI(t *testing.T) {
	scopes := []apitokens.Scope{apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite}
	for name, bearer := range map[string]func(*testing.T, *testhelper.TestEnv) string{
		"a Personal token": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.PersonalBearer(t, fixtures.MemberMaryEmail, scopes...)
		},
		"the Workspace's token": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.ScopedBearer(t, scopes...)
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			api := env.ExternalWithToken(t, bearer(t, env))

			_, err := api.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{})

			require.NoError(t, err)
		})
	}
}
