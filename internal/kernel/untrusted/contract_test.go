package untrusted_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/untrusted"
)

// The external contract marks a field that may be null, an anyOf with null, and a reference that
// stands beside its mark (ADR 0222).
func TestWrapMarksTheValuesTheExternalContractMarks(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromFile("../../../openapi/external.openapi.json")
	require.NoError(t, err)
	schemas := doc.Components.Schemas

	credential := untrusted.Wrap(map[string]any{
		"kind": "agent_connection", "tokenId": nil, "tokenName": "Claude", "clientName": injection, "clientHost": nil,
	}, schemas["AuditCredential"])
	kept := untrusted.Wrap(map[string]any{"name": "Signed Up", "properties": map[string]any{"plan": injection}}, schemas["KeptEvent"])

	assert.Equal(t, map[string]any{
		"kind": "agent_connection", "tokenId": nil, "tokenName": "Claude",
		"clientName": map[string]any{"untrusted_data": injection}, "clientHost": nil,
	}, credential)
	assert.Equal(t, map[string]any{"untrusted_data": map[string]any{"plan": injection}}, kept.(map[string]any)["properties"])
}
