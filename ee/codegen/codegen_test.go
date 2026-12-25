package codegen_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/codegen"
)

const serviceDoc = `{"paths":{
 "/usage":{"get":{"operationId":"ServiceUsage_list","x-required-scopes":["usage:read"]}},
 "/holds":{"put":{"operationId":"ServiceHolds_set","x-required-scopes":["holds:write","usage:read"]}},
 "/identity":{"get":{"operationId":"ServiceIdentity_get","x-required-scopes":[]}}}}`

func TestGenerateEmitsOneRowPerOperationWithItsScopes(t *testing.T) {
	src, err := codegen.ServiceScopes.Generate([]byte(serviceDoc))
	require.NoError(t, err)

	out := string(src)
	require.Contains(t, out, "Code generated")
	require.Regexp(t, `ServiceUsageListOperation:\s+\{serviceapi.ServiceScopeUsageRead\},`, out)
	require.Regexp(t, `ServiceHoldsSetOperation:\s+\{serviceapi.ServiceScopeHoldsWrite, serviceapi.ServiceScopeUsageRead\},`, out)
	require.Regexp(t, `ServiceIdentityGetOperation:\s+nil,`, out)
}

func TestGenerateRefusesAnOperationThatDeclaresNoScopes(t *testing.T) {
	_, err := codegen.ServiceScopes.Generate([]byte(`{"paths":{"/x":{"get":{"operationId":"Service_list"}}}}`))

	require.ErrorContains(t, err, "Service_list")
}

func TestGenerateCredentialScopesWritesTheServiceVocabularyIntoItsModule(t *testing.T) {
	src, err := codegen.CredentialScopes.Generate([]byte(`{"components":{"schemas":{
	 "ServiceScope":{"type":"string","enum":["usage:read","holds:write"]}}}}`))
	require.NoError(t, err)

	out := string(src)
	require.Contains(t, out, "package servicecredentials")
	require.NotContains(t, out, "import")
	require.Regexp(t, `ScopeHoldsWrite\s+Scope = "holds:write"`, out)
	require.Regexp(t, `var Scopes = \[\]Scope\{\s+ScopeUsageRead,\s+ScopeHoldsWrite,\s+\}`, out)
}

func TestTheContractsAgreeWithTheCore(t *testing.T) {
	require.NoError(t, codegen.Check("../.."))
}
