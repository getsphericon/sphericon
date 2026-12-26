// Package codegen is what the core's generators write from the Enterprise contracts (ee/openapi), and
// the check that what those share with the core agrees: the bounds the core checks on a write and
// the fields it refuses by name.
//
// Governed by ee/LICENSE.
package codegen

import (
	"fmt"

	"github.com/getsphericon/sphericon/internal/scopegen"
)

// The OpenAPI documents of the Enterprise contracts.
const (
	serviceSpec = "ee/openapi/service.openapi.json"
	staffeeSpec = "ee/openapi/staffee.openapi.json"
)

// Tables are the files ee/tools/codegen writes.
var Tables = []scopegen.Table{ServiceScopes, StaffPermissions, CredentialScopes}

// ServiceScopes is the Service operation-to-scopes map (ADR 0026): every operation declares
// `x-required-scopes`, an empty list being one any valid credential may call.
var ServiceScopes = scopegen.Table{
	Spec:    serviceSpec,
	Out:     "ee/api/service/service_scopes_gen.go",
	Package: "service",
	Imports: []string{`serviceapi "github.com/getsphericon/sphericon/ee/gen/service"`},
	Doc: []string{
		"ServiceOperationScopes names the scopes each operation of the service endpoints needs,",
		"as the contract declares them: a credential must carry all of them. An operation with no",
		"entry is refused to every credential; an entry with no scopes is open to any valid credential.",
	},
	Var:  "ServiceOperationScopes",
	Type: "map[serviceapi.OperationName][]serviceapi.ServiceScope",
	Rows: scopegen.PerOperation(func(op scopegen.Operation) (string, error) {
		scopes, err := scopegen.RequiredScopes(op)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("serviceapi.%sOperation: %s", op.Name(), scopegen.Names("serviceapi.ServiceScope", scopes)), nil
	}),
}

// StaffPermissions is the operation-to-permissions map of the Enterprise sections of the Staff console.
var StaffPermissions = scopegen.StaffPermissionTable(staffeeSpec, "ee/api/staff/permissions_gen.go", "staffeeapi", "ee/gen/staffee")

// CredentialScopes is the Service credential scope vocabulary in the module servicecredentials
// (ADR 0026): what a credential may be issued with, from the service contract's ServiceScope enum,
// so the module never imports the service surface's generated code.
var CredentialScopes = scopegen.Table{
	Spec:    serviceSpec,
	Out:     "ee/domain/identity/servicecredentials/scopes_gen.go",
	Package: "servicecredentials",
	Decls: scopegen.Enum{
		Schema: "ServiceScope",
		Doc: []string{
			"Scope is what a Service credential may do on the service endpoints: a value of the",
			"contract's ServiceScope enum, written `resource:verb`.",
		},
		Type:    "Scope",
		Prefix:  "Scope",
		List:    "Scopes",
		ListDoc: []string{"Scopes is the whole vocabulary: a credential is issued with scopes from it only."},
	}.Decls,
}
