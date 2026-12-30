package mcpserver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An agent reads what a Contact was created through, under that name alone.
func TestMCPContactsExportShowsWhatTheContactWasCreatedVia(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.GothamID, apitokens.ScopeContactsExport))

	res := call(t, s, "contact_data_exports_create", map[string]any{"contactId": testhelper.ID(fixtures.ContactGothamEventSourceID)})

	require.False(t, res.IsError, res.Text)
	assert.Contains(t, res.Text, `"createdVia":"event_source"`)
}
