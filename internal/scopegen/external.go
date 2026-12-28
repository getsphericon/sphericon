package scopegen

import (
	"fmt"
	"slices"
)

// ExternalScopes is the external API's operation-to-scopes map (ADR 0061): every operation
// declares `x-required-scopes`, an empty list being one any valid token may call, and every scope
// it names must be an ApiTokenScope.
var ExternalScopes = Table{
	Spec:    externalSpec,
	Out:     "internal/api/external/external_scopes_gen.go",
	Package: "external",
	Imports: []string{
		externalImport,
		`"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"`,
	},
	Doc: []string{
		"ExternalOperationScopes names the scopes each operation of the external API needs, as the",
		"contract declares them (ADR 0061): an API token must carry all of them. An operation with no",
		"entry is refused to every token; an entry with no scopes is open to any valid token.",
	},
	Var:  "ExternalOperationScopes",
	Type: "map[externalapi.OperationName][]apitokens.Scope",
	Rows: externalRows,
}

// organizationScopesExtension is where an operation of an Organization declares the scopes an
// Organization token needs (ADR 0412), in place of scopesExtension.
const organizationScopesExtension = "x-required-organization-scopes"

// ExternalOrganizationScopes is the map of the external API's operations of an Organization to the
// Organization token scopes each needs. It is how the security handler tells which credential an
// operation takes.
var ExternalOrganizationScopes = Table{
	Spec:    externalSpec,
	Out:     "internal/api/external/organization_scopes_gen.go",
	Package: "external",
	Imports: []string{
		externalImport,
		`"github.com/getsphericon/sphericon/internal/domain/identity/organizationtokens"`,
	},
	Doc: []string{
		"ExternalOrganizationScopes names the scopes each operation of an Organization needs, as the",
		"contract declares them (ADR 0412). Such an operation takes an Organization token and refuses",
		"every other credential; every other operation refuses an Organization token.",
	},
	Var:  "ExternalOrganizationScopes",
	Type: "map[externalapi.OperationName][]organizationtokens.Scope",
	Rows: externalOrganizationRows,
}

// externalOrganizationRows checks every scope an operation of an Organization declares against the
// OrganizationTokenScope enum.
func externalOrganizationRows(doc Document) ([]string, error) {
	known, err := enumValues(doc, "OrganizationTokenScope")
	if err != nil {
		return nil, err
	}
	var rows []string
	for _, op := range doc.Operations {
		scopes, declared, err := op.Strings(organizationScopesExtension)
		if err != nil {
			return nil, err
		}
		if !declared {
			continue
		}
		for _, s := range scopes {
			if !slices.Contains(known, s) {
				return nil, fmt.Errorf("%s requires %q, which is no OrganizationTokenScope", op, s)
			}
		}
		rows = append(rows, fmt.Sprintf("externalapi.%sOperation: %s", op.Name(), Names("organizationtokens.Scope", scopes)))
	}
	return rows, nil
}

// externalRows checks every scope an operation declares against the ApiTokenScope enum. An
// operation of an Organization is no API token's and has no row.
func externalRows(doc Document) ([]string, error) {
	known, err := enumValues(doc, "ApiTokenScope")
	if err != nil {
		return nil, err
	}
	var rows []string
	for _, op := range doc.Operations {
		if _, ofOrganization, err := op.Strings(organizationScopesExtension); err != nil {
			return nil, err
		} else if ofOrganization {
			continue
		}
		scopes, err := RequiredScopes(op)
		if err != nil {
			return nil, err
		}
		for _, s := range scopes {
			if !slices.Contains(known, s) {
				return nil, fmt.Errorf("%s requires %q, which is no ApiTokenScope", op, s)
			}
		}
		rows = append(rows, fmt.Sprintf("externalapi.%sOperation: %s", op.Name(), Names("apitokens.Scope", scopes)))
	}
	return rows, nil
}

// ExternalPermissions is the map from an external operation to the Permissions an Agent connection's User
// must hold in their current Role to call it (ADR 0061: an Agent connection can do what its scopes and
// its User's Role allow). An operation that mirrors a /ui action gated by a Permission its
// scopes do not already need to be granted declares `x-required-permissions`; one that declares
// none has no entry. Every Permission named must be in the contract's Permission enum.
var ExternalPermissions = Table{
	Spec:    externalSpec,
	Out:     "internal/api/external/external_permissions_gen.go",
	Package: "external",
	Imports: []string{
		externalImport,
		`"github.com/getsphericon/sphericon/internal/domain/identity/memberships"`,
	},
	Doc: []string{
		"ExternalOperationPermissions names the Permissions an Agent connection's User must hold in their",
		"current Role to call an operation of the external API, as the contract declares them (ADR",
		"0061). An API token of the Workspace has no User and skips them; an operation with no entry",
		"needs none beyond its scopes.",
	},
	Var:  "ExternalOperationPermissions",
	Type: "map[externalapi.OperationName][]memberships.Permission",
	Rows: externalPermissionRows,
}

// externalPermissionRows checks every Permission an operation declares against the Permission enum.
func externalPermissionRows(doc Document) ([]string, error) {
	known, err := enumValues(doc, "Permission")
	if err != nil {
		return nil, err
	}
	var rows []string
	for _, op := range doc.Operations {
		perms, _, err := op.Strings(permissionsExtension)
		if err != nil {
			return nil, err
		}
		for _, p := range perms {
			if !slices.Contains(known, p) {
				return nil, fmt.Errorf("%s requires %q, which is no Permission", op, p)
			}
		}
		if len(perms) > 0 {
			rows = append(rows, fmt.Sprintf("externalapi.%sOperation: %s", op.Name(), Names("memberships.Perm", perms)))
		}
	}
	return rows, nil
}

// enumSchema is a schema of the contract as the tables read it: the values of an enum and the
// extension a grantable scope enum carries. Any other schema decodes to neither.
type enumSchema struct {
	Enum   []any        `json:"enum"`
	Grants *[]scopeRule `json:"x-grant-permissions"`
	// Statuses is the HTTP status of each code of the ProblemCode enum.
	Statuses *[]statusRule `json:"x-statuses"`
}

// values are the string values of the enum.
func (s enumSchema) values() []string {
	var out []string
	for _, v := range s.Enum {
		if str, ok := v.(string); ok {
			out = append(out, str)
		}
	}
	return out
}

// enumValues are the values of the enum name of the document, refused when there are none.
func enumValues(doc Document, name string) ([]string, error) {
	schemas, err := componentSchemas[enumSchema](doc.Raw)
	if err != nil {
		return nil, err
	}
	return requiredValues(schemas, name)
}

// requiredValues are the values of the enum name among schemas, refused when there are none.
func requiredValues(schemas map[string]enumSchema, name string) ([]string, error) {
	values := schemas[name].values()
	if len(values) == 0 {
		return nil, fmt.Errorf("the document has no %s enum", name)
	}
	return values, nil
}
