package mcpserver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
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
	imported := call(t, manager, "connections_create_customer_import_preview", id)
	require.True(t, imported.IsError)
	assert.Contains(t, imported.Text, "contacts:import")
}
