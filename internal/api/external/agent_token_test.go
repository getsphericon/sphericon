package external_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An Agent connection's token was issued for /mcp (ADR 0016): the tool call /mcp dispatches is
// served, and the same token sent to /api from outside is refused, whether or not the request is
// authenticated early for its Idempotency-Key.
func TestAnAgentConnectionsTokenReachesTheAPIOnlyThroughMCP(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, authorScopes...)

	_, dispatched := env.ExternalOverMCP(t, bearer).BroadcastsList(t.Context(), externalapi.BroadcastsListParams{})
	_, direct := env.ExternalWithToken(t, bearer).BroadcastsList(t.Context(), externalapi.BroadcastsListParams{})
	keyed := env.ExternalVia(t, bearer, externalapi.WithRequestEditor(func(_ context.Context, req *http.Request) error {
		req.Header.Set("Idempotency-Key", "agent-key")
		return nil
	}))
	// test writes: the create is the operation under test: it is refused
	_, withKey := testhelper.CreateEmailBroadcast(t.Context(), keyed, &externalapi.CreateEmailBroadcastInput{Name: "By a script"})

	require.NoError(t, dispatched)
	for _, err := range []error{direct, withKey} {
		refused := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
		assert.Contains(t, refused.Detail.Or(""), "/mcp only")
	}
}

// A User's own key and the Workspace's are issued for /api and stay so.
func TestAPersonalTokenAndAnAPITokenReachTheAPI(t *testing.T) {
	env := testhelper.Setup(t)

	scopes := []apitokens.Scope{apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite}
	_, personal := env.ExternalWithToken(t, env.PersonalBearer(t, fixtures.MemberMaryEmail, scopes...)).BroadcastsList(t.Context(), externalapi.BroadcastsListParams{})
	_, workspaces := env.ExternalWithToken(t, env.ScopedBearer(t, scopes...)).BroadcastsList(t.Context(), externalapi.BroadcastsListParams{})

	require.NoError(t, personal)
	require.NoError(t, workspaces)
}
