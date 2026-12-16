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

// An agent can read the full Needs attention report using its read scope alone.
func TestMCPAttentionGetReturnsTheAPIReport(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeAttentionRead)
	report, err := env.ExternalWithToken(t, bearer).AttentionGet(t.Context())
	require.NoError(t, err)
	require.NotEmpty(t, report.Items)
	want, err := json.Marshal(&report)
	require.NoError(t, err)

	res := call(t, env.MCPClient(t, bearer), "attention_get", nil)
	require.False(t, res.IsError, res.Text)
	assert.JSONEq(t, string(want), res.Text)
}

// The report an agent reads carries the missing Consent statement (ADR 0268), as the API does.
func TestMCPAttentionGetListsAMissingConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)

	res := call(t, env.MCPClient(t, env.ScopedBearerFor(t, fixtures.PostlessID, apitokens.ScopeAttentionRead)), "attention_get", nil)

	require.False(t, res.IsError, res.Text)
	assert.Contains(t, res.Text, `"consentStatementMissing"`)
}
