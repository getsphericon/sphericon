package mcpserver_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An agent says whether a Contact's address is verified by the rule of the external API (ADR 0428):
// a new one is not unless the call says so, false takes it back, and a Contact without an address
// has none to verify.
func TestMCPSaysWhetherAContactsAddressIsVerifiedAsTheAPIDoes(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite))
	contactOf := func(tool string, args map[string]any) map[string]any {
		res := call(t, s, tool, args)
		require.False(t, res.IsError, res.Text)
		var contact map[string]any
		require.NoError(t, json.Unmarshal([]byte(res.Text), &contact))
		return contact
	}

	silent := contactOf("contacts_create", map[string]any{"email": "mcp-silent@example.com"})
	verified := contactOf("contacts_create", map[string]any{"email": "mcp-verified@example.com", "emailVerified": true})
	read := contactOf("contacts_get", map[string]any{"contactId": testhelper.ID(fixtures.ContactExportSubjectID)})
	takenBack := contactOf("contacts_update", map[string]any{
		"contactId": testhelper.ID(fixtures.ContactExportSubjectID), "ifMatch": testhelper.ETag(int64(read["revision"].(float64))), "emailVerified": false,
	})
	refused := call(t, s, "contacts_create", map[string]any{"phone": "+14155552671", "emailVerified": true})

	unnamed := call(t, s, "contacts_update", map[string]any{
		"contactId": testhelper.ID(fixtures.ContactExportSubjectID), "ifMatch": testhelper.ETag(int64(takenBack["revision"].(float64))), "emailVerified": true,
	})

	assert.True(t, unnamed.IsError, "a write verifies only the address it names")
	assert.Contains(t, unnamed.Text, "/emailVerified")
	assert.Equal(t, false, silent["emailVerified"])
	assert.Equal(t, []any{"email_not_verified"}, silent["warnings"])
	assert.Equal(t, true, verified["emailVerified"])
	assert.Empty(t, verified["warnings"])
	assert.Equal(t, true, read["emailVerified"])
	assert.Equal(t, false, takenBack["emailVerified"])
	assert.True(t, refused.IsError)
	assert.Contains(t, refused.Text, "/emailVerified")
}
