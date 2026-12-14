package staffmembers

import (
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/staffpermission"
)

var errPermission = validation.Denied("staff: permission required", i18n.ErrorsStaffPermissionRequired).Coded(validation.CodePermissionRequired)

// RequirePermission authorizes an operation against current grants, as loaded for this request.
func RequirePermission(member *ent.StaffMember, permission staffpermission.Permission) error {
	if member == nil || permission == "" || !slices.Contains(member.Permissions, permission) {
		return errPermission
	}
	return nil
}

// RequireOperation authorizes an operation against the permissions the contract declares for it
// (ADR 0230): the member must hold all of them, and an operation with none declared is open to any
// signed-in member. An operation the table does not list is refused to everyone.
func RequireOperation[K comparable](member *ent.StaffMember, table map[K][]staffpermission.Permission, operation K) error {
	required, declared := table[operation]
	if member == nil || !declared {
		return errPermission
	}
	for _, permission := range required {
		if err := RequirePermission(member, permission); err != nil {
			return err
		}
	}
	return nil
}
