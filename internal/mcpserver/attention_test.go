package mcpserver_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An agent can read the full Needs attention report using its read scope alone.
func TestMCPAttentionGetReturnsTheAPIReport(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeAttentionRead)
	report, err := env.ExternalWithToken(t, bearer).AttentionGet(t.Context())
	require.NoError(t, err)
	require.NotEmpty(t, report.Response.Items)
	want, err := json.Marshal(&report.Response)
	require.NoError(t, err)

	res := call(t, env.MCPClient(t, bearer), "attention_get", nil)
	require.False(t, res.IsError, res.Text)
	assert.JSONEq(t, string(want), res.Text)
}
