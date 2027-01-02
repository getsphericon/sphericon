package mcpserver_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestMCPConnectionsEnforceAPIScopesAndRedaction(t *testing.T) {
	env := testhelper.Setup(t)
	id := map[string]any{"connectionId": testhelper.ID(fixtures.ConnectionAcmeVonageID)}
	reader := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeIntegrationsRead))
	read := call(t, reader, "connections_get", id)
	require.False(t, read.IsError, read.Text)
	assert.Contains(t, read.Text, "Acme Vonage account")
	assert.NotContains(t, read.Text, "fixture-account-acme")
	assert.NotContains(t, read.Text, "fixture-secret-acme")
	assert.NotContains(t, read.Text, `"authorization":`)

	checked := call(t, reader, "connections_create_check", id)
	require.True(t, checked.IsError)
	assert.Contains(t, checked.Text, "integrations:write")

	manager := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeIntegrationsWrite))
	imported := call(t, manager, "stream_imports_create_preview", map[string]any{"connectionId": id["connectionId"], "streamId": "people", "syncMode": "backfill", "parameters": map[string]any{}})
	require.True(t, imported.IsError)
	assert.Contains(t, imported.Text, "contacts:import")
}

// An agent manages an import with the operations of the external API, under the same scopes
// (ADR 0350).
func TestMCPRunsImportsUnderTheAPIScopes(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(testhelper.ImportStore{}.Provider()))
	manager := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeIntegrationsWrite))
	// test writes: authorize the store the imports read.
	created := call(t, manager, "connections_create", map[string]any{
		"providerId": testhelper.ImportStore{}.Manifest().GetProviderId(), "name": "Store",
		"authorization": map[string]any{
			"values": map[string]any{"team": "example-team"}, "secrets": map[string]any{"apiKey": "fixture-key"},
		},
	})
	require.False(t, created.IsError, created.Text)
	var account struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal([]byte(created.Text), &account))
	at := func(stream string) map[string]any {
		return map[string]any{"connectionId": account.ID, "streamId": stream}
	}

	for stream, scope := range map[string]string{testhelper.ImportStoreCustomers: "contacts:import", testhelper.ImportStoreEvents: "events:write"} {
		for _, tool := range []string{"stream_imports_get", "stream_imports_list_sync_runs", "stream_imports_start", "stream_imports_pause", "stream_imports_resume"} {
			refused := call(t, manager, tool, at(stream))
			require.True(t, refused.IsError, "%s %s: %s", tool, stream, refused.Text)
			assert.Contains(t, refused.Text, scope, tool)
		}
	}
	orders := at(testhelper.ImportStoreOrders)
	orders["syncMode"], orders["parameters"] = "backfill", map[string]any{}
	// test writes: the import under test.
	saved := call(t, manager, "stream_imports_update", orders)
	require.False(t, saved.IsError, saved.Text)
	started := call(t, manager, "stream_imports_start", at(testhelper.ImportStoreOrders))
	require.False(t, started.IsError, started.Text)
	env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})
	done := call(t, manager, "stream_imports_get", at(testhelper.ImportStoreOrders))
	require.False(t, done.IsError, done.Text)
	assert.Contains(t, done.Text, `"state":"complete"`)
	runs := call(t, manager, "stream_imports_list_sync_runs", at(testhelper.ImportStoreOrders))
	require.False(t, runs.IsError, runs.Text)
	assert.Contains(t, runs.Text, `"runState":"succeeded"`)
}
