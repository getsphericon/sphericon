package staffmembers

import (
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/staffpermission"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

var errPermission = validation.Denied("staff: permission required", i18n.ErrorsStaffPermissionRequired).Coded(validation.CodePermissionRequired)

// RequirePermission authorizes an operation against current grants, as loaded for this request.
func RequirePermission(member *ent.StaffMember, permission staffpermission.Permission) error {
	if member == nil || permission == "" || !slices.Contains(member.Permissions, permission) {
		return errPermission
	}
	return nil
}
