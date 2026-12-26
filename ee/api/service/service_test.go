package service_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/api/service"
	"github.com/getsphericon/sphericon/ee/domain/identity/servicecredentials"
	"github.com/getsphericon/sphericon/ee/eetest"
	serviceapi "github.com/getsphericon/sphericon/ee/gen/service"
	staffeeapi "github.com/getsphericon/sphericon/ee/gen/staffee"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

var (
	primary  = credentials.ServiceCredential.Value(fixtures.ServiceCredentialPrimaryPrefix, fixtures.ServiceCredentialPrimarySecret)
	readOnly = credentials.ServiceCredential.Value(fixtures.ServiceCredentialReadOnlyPrefix, fixtures.ServiceCredentialReadOnlySecret)
)

func TestACredentialCannotActOutsideItsScopes(t *testing.T) {
	env := eetest.Setup(t)
	needsHolds := map[string][]serviceapi.ServiceScope{"NeedsHolds": {serviceapi.ServiceScopeHoldsWrite}, "NeedsNothing": nil}
	security := service.NewServiceSecurity(testhelper.Module[*servicecredentials.Module](env), needsHolds)

	_, err := security.HandleBearerAuth(t.Context(), "NeedsHolds", serviceapi.BearerAuth{Token: readOnly})
	require.ErrorIs(t, err, service.ErrScopeNotCovered, "a valid credential without the scope")

	ctx, err := security.HandleBearerAuth(t.Context(), "NeedsHolds", serviceapi.BearerAuth{Token: primary})
	require.NoError(t, err)
	assert.Equal(t, fixtures.ServiceCredentialPrimaryName, service.CurrentService(ctx).Name)

	_, err = security.HandleBearerAuth(t.Context(), "NeedsNothing", serviceapi.BearerAuth{Token: readOnly})
	require.NoError(t, err, "an operation that needs no scope is open to any valid credential")

	_, err = security.HandleBearerAuth(t.Context(), "NotListed", serviceapi.BearerAuth{Token: primary})
	require.ErrorIs(t, err, service.ErrScopeNotCovered, "an operation with no entry is refused to every credential")
}

// serviceOperations lists every operation the service endpoints serve, from the
// generated handler contract. The contract's NewError, which answers the default Problem
// response of every operation (ADR 0103), is a method of that handler but no operation.
func serviceOperations() []serviceapi.OperationName {
	t := reflect.TypeFor[serviceapi.Handler]()
	names := make([]serviceapi.OperationName, 0, t.NumMethod())
	for method := range t.Methods() {
		names = append(names, method.Name)
	}
	return slices.DeleteFunc(names, func(name string) bool { return name == "NewError" })
}

func TestEveryServiceOperationDeclaresItsScopes(t *testing.T) {
	for _, op := range serviceOperations() {
		_, declared := service.ServiceOperationScopes[op]
		assert.True(t, declared, "%s must have an entry in ServiceOperationScopes, even an empty one", op)
	}
}

func TestNoEndpointMintsOrChangesACredential(t *testing.T) {
	surfaces := map[string][]string{
		"service": serviceOperations(),
		"staff":   methodNames(reflect.TypeFor[staffeeapi.Handler]()),
	}
	for surface, ops := range surfaces {
		require.NotEmpty(t, ops, surface)
		for _, op := range ops {
			for _, banned := range []string{"Credential", "Secret", "Issue", "Rotate", "Revoke"} {
				assert.NotContains(t, op, banned, "the %s surface never mints or changes a credential", surface)
			}
		}
	}
}

func methodNames(t reflect.Type) []string {
	names := make([]string, 0, t.NumMethod())
	for method := range t.Methods() {
		names = append(names, method.Name)
	}
	return names
}
