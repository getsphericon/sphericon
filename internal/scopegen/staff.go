package scopegen

import "fmt"

// The OpenAPI documents of the Staff surfaces.
const (
	staffSpec   = "openapi/staff.openapi.json"
	staffeeSpec = "openapi/staffee.openapi.json"
)

// StaffPermissionsMap is the operation-to-permissions map of the core Staff surface (ADR 0230).
var StaffPermissionsMap = staffPermissionTable(staffSpec, "internal/api/staff/permissions_gen.go", "staffapi", "gen/staff")

// StaffeePermissionsMap is the same map for the Enterprise sections of the Staff console.
var StaffeePermissionsMap = staffPermissionTable(staffeeSpec, "ee/api/staff/permissions_gen.go", "staffeeapi", "gen/staffee")

// staffPermissionTable is the map of a Staff surface: every operation that takes the Staff cookie
// declares `x-required-permissions` (`#[]`: any signed-in Staff member), and an operation that
// takes no sign-in declares none and has no entry. `tsp compile` refuses a missing or misplaced
// declaration first (`@everyOperationDeclares("staffPermissions")`); the row is the last guard on
// the document, since an operation with no entry is refused to everyone.
func staffPermissionTable(spec, out, alias, gen string) Table {
	return Table{
		Spec:    spec,
		Out:     out,
		Package: "staff",
		Imports: []string{
			alias + ` "github.com/getsphericon/sphericon/` + gen + `"`,
			`"github.com/getsphericon/sphericon/internal/vocabulary/staffpermission"`,
		},
		Doc: []string{
			"permissions names the Staff permissions each operation needs, as the contract declares them:",
			"a Staff member must hold all of them. An operation with no entry is refused to everyone; an",
			"entry with no permissions is open to any signed-in Staff member.",
		},
		Var:  "permissions",
		Type: "map[" + alias + ".OperationName][]staffpermission.Permission",
		Rows: func(doc Document) ([]string, error) {
			var rows []string
			for _, op := range doc.Operations {
				perms, declared, err := op.Strings(permissionsExtension)
				if err != nil {
					return nil, err
				}
				switch {
				case op.Public && declared:
					return nil, fmt.Errorf("%s declares %s but takes no sign-in: no Staff member holds them", op, permissionsExtension)
				case op.Public:
					continue
				case !declared:
					return nil, fmt.Errorf("%s declares no %s: declare its Staff permissions in TypeSpec, an empty list for any signed-in Staff member", op, permissionsExtension)
				}
				rows = append(rows, fmt.Sprintf("%s.%sOperation: %s", alias, op.Name(), names("staffpermission.", perms)))
			}
			return rows, nil
		},
	}
}
