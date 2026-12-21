package scopegen

import (
	"fmt"
	"strings"
)

const (
	// workspaceParam is the path parameter that addresses a Workspace on /site.
	workspaceParam = "workspaceId"
	// permissionsExtension is where an operation declares the Permissions it needs: on /site its
	// caller's, on /api an Agent connection's User's.
	permissionsExtension = "x-required-permissions"
	// withheldExtension marks the operation a User withheld by the Two-factor requirement may
	// still call in the Workspace (ADR 0020).
	withheldExtension = "x-allowed-while-withheld"
	// deletedWorkspaceExtension marks the operation that names a Workspace in its deletion window
	// (ADR 0330): the caller holds no live Membership of it, so Access loads none, and the module
	// restores it only for one of its Owners.
	deletedWorkspaceExtension = "x-of-deleted-workspace"
)

// SitePermissions is the /site operation-to-access map (ADR 0061). An operation whose path has a
// workspaceId declares the Permissions it needs (an empty list: any member); one without
// declares none. An operation of a Workspace may be marked as allowed while withheld. An operation
// marked `x-of-deleted-workspace` names a Workspace in its deletion window, which has no Membership: it
// has the path parameter and declares no Permissions, and Access treats it as an operation of no
// Workspace.
//
// `tsp compile` refuses a missing or misplaced declaration first (`@everyOperationDeclares`,
// typespec/lib). The row keeps the two checks whose absence would open an operation, as the last
// guard on the document: a Workspace's operation without Permissions would admit any member, and
// Permissions on an operation of no Workspace would go unenforced. A withheld mark there is left
// out of the row, which the Two-factor requirement does not apply to anyway.
var SitePermissions = Table{
	Spec:    siteSpec,
	Out:     "internal/api/site/access_gen.go",
	Package: "site",
	Imports: []string{
		`siteapi "github.com/getsphericon/sphericon/gen/site"`,
		`"github.com/getsphericon/sphericon/internal/domain/identity/memberships"`,
	},
	Doc: []string{
		"operationAccess is what each operation of /site declares in the contract: whether it",
		"addresses a Workspace, the Permissions its caller's Role must hold there and whether the",
		"Two-factor requirement lets a withheld caller through. An operation with no entry is",
		"refused to everyone.",
	},
	Var:  "operationAccess",
	Type: "map[siteapi.OperationName]access",
	Rows: PerOperation(siteAccess),
}

// siteAccess is the row of one /site operation.
func siteAccess(op Operation) (string, error) {
	perms, declared, err := op.Strings(permissionsExtension)
	if err != nil {
		return "", err
	}
	withheld, err := op.Flag(withheldExtension)
	if err != nil {
		return "", err
	}
	deleted, err := op.Flag(deletedWorkspaceExtension)
	if err != nil {
		return "", err
	}
	key := "siteapi." + op.Name() + "Operation"
	var fields []string
	switch {
	case deleted:
		// A Workspace in its deletion window has no Membership to admit: it declares no Permissions
		// and is no operation of a Workspace for Access.
		if declared || withheld || !op.HasPathParam(workspaceParam) {
			return "", fmt.Errorf("%s is of a deleted Workspace: it names %s in its path and declares no Permissions", op, workspaceParam)
		}
	case !op.HasPathParam(workspaceParam):
		if declared {
			return "", fmt.Errorf("%s declares %s but has no %s in its path: only an operation of a Workspace declares Permissions", op, permissionsExtension, workspaceParam)
		}
	default:
		if !declared {
			return "", fmt.Errorf("%s declares no %s: declare its Permissions in TypeSpec, an empty list for any member", op, permissionsExtension)
		}
		fields = append(fields, "workspace: true")
		if len(perms) > 0 {
			fields = append(fields, "permissions: []memberships.Permission"+names("memberships.Perm", perms))
		}
		if withheld {
			fields = append(fields, "whileWithheld: true")
		}
	}
	return key + ": {" + strings.Join(fields, ", ") + "}", nil
}
