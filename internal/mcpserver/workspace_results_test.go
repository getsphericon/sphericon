package mcpserver_test

import (
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An agent keeps the Results list with the tools of /api, and the Audit log names its connection.
func TestMCPKeepsTheResultsList(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, apitokens.ScopeResultsRead, apitokens.ScopeResultsWrite))
	ok := func(name string, args map[string]any) string {
		t.Helper()
		res := call(t, s, name, args)
		require.False(t, res.IsError, "%s: %s", name, res.Text)
		return res.Text
	}
	add := func(name, action string) (id string) {
		t.Helper()
		var created struct {
			ID string `json:"id"`
		}
		require.NoError(t, json.Unmarshal([]byte(ok("workspace_results_create", map[string]any{
			"name": name, "matcher": map[string]any{"selection": map[string]any{"kind": "customer", "action": action}},
		})), &created))
		return created.ID
	}
	ok("workspace_results_delete", map[string]any{"resultId": testhelper.ID(fixtures.WorkspaceResultAcmeID)})
	trial := add("Trial", "Trial Started")
	call1 := add("Call", "Call Booked")

	ok("workspace_results_reorder", map[string]any{"ids": []string{call1, trial}})
	var read struct {
		Revision int64 `json:"revision"`
	}
	require.NoError(t, json.Unmarshal([]byte(ok("workspace_results_get", map[string]any{"resultId": call1})), &read))
	ok("workspace_results_update", map[string]any{"resultId": call1, "ifMatch": testhelper.ETag(read.Revision), "name": "Demo"})
	ok("workspace_results_delete", map[string]any{"resultId": trial})
	var list struct {
		Items []map[string]any `json:"items"`
	}
	require.NoError(t, json.Unmarshal([]byte(ok("workspace_results_list", nil)), &list))
	assert.Equal(t, []any{"Demo"}, fieldValues(list.Items, "name"))
	assert.Contains(t, ok("workspace_results_suggestions", nil), "payment_succeeded")

	audited := lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) bool {
		return e.TargetType == "workspace_result"
	})
	require.NotEmpty(t, audited)
	for _, e := range audited {
		assert.Equal(t, events.CredentialAgentConnection, e.Actor.Credential.Kind, e.Action)
		assert.NotEmpty(t, e.Actor.Credential.ClientName, e.Action)
	}
}

// The read scope lists the reading tools alone, and calls no other.
func TestMCPTheResultsReadScopeChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeResultsRead))

	listed := toolNames(listedTools(t, s))

	// The other tools listed are the reads that need no scope.
	assert.ElementsMatch(t, []string{
		"workspace_results_get", "workspace_results_list", "workspace_results_suggestions",
		"me_get", "workspace_control_group_report", "workspace_get", "workspace_sending_rules",
	},
		listed)

	refused := call(t, s, "workspace_results_create", map[string]any{
		"name": "Trial", "matcher": map[string]any{"selection": map[string]any{"kind": "customer", "action": "Trial Started"}},
	})
	assert.True(t, refused.IsError, refused.Text)
}
