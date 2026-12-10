package staff

import (
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/kernel/staffpermission"
)

var permissions = map[staffeeapi.OperationName]staffpermission.Permission{
	staffeeapi.StaffWorkspacesListOperation:         staffpermission.WorkspacesRead,
	staffeeapi.StaffWorkspacesGetOperation:          staffpermission.WorkspacesRead,
	staffeeapi.StaffWorkspacesSuspendOperation:      staffpermission.WorkspaceSendingSuspend,
	staffeeapi.StaffWorkspacesUnsuspendOperation:    staffpermission.WorkspaceSendingResume,
	staffeeapi.StaffWorkspacesExemptOperation:       staffpermission.WorkspaceAbuseWrite,
	staffeeapi.StaffWorkspacesUnexemptOperation:     staffpermission.WorkspaceAbuseWrite,
	staffeeapi.StaffWorkspacesSetHoldOperation:      staffpermission.WorkspaceHoldsWrite,
	staffeeapi.StaffWorkspacesClearHoldOperation:    staffpermission.WorkspaceHoldsWrite,
	staffeeapi.StaffWorkspacesSetSendCapOperation:   staffpermission.WorkspaceSendCapsWrite,
	staffeeapi.StaffWorkspacesClearSendCapOperation: staffpermission.WorkspaceSendCapsWrite,
	staffeeapi.StaffWorkspaceAuditListOperation:     staffpermission.WorkspaceAuditLogRead,
	staffeeapi.StaffSignupSurveyCountsOperation:     staffpermission.SignupSurveyRead,
	staffeeapi.StaffSignupSurveyGetOperation:        staffpermission.SignupSurveyRead,
}
