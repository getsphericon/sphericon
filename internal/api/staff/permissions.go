package staff

import (
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/kernel/staffpermission"
)

// An authenticated operation is denied unless it has a grant here or is explicitly exempt.
var permissions = map[staffapi.OperationName]staffpermission.Permission{
	staffapi.StaffJobsListOperation:                         staffpermission.JobsRead,
	staffapi.StaffJobsGetOperation:                          staffpermission.JobsRead,
	staffapi.StaffJobsRetryOperation:                        staffpermission.JobsRetry,
	staffapi.StaffJobsCancelOperation:                       staffpermission.JobsCancel,
	staffapi.StaffJobsDeleteOperation:                       staffpermission.JobsDelete,
	staffapi.StaffJobsListQueuesOperation:                   staffpermission.JobsRead,
	staffapi.StaffJobsPauseQueueOperation:                   staffpermission.QueuesWrite,
	staffapi.StaffJobsResumeQueueOperation:                  staffpermission.QueuesWrite,
	staffapi.StaffInvitationsListOperation:                  staffpermission.StaffInvitationsRead,
	staffapi.StaffInvitationsCreateOperation:                staffpermission.StaffInvitationsCreate,
	staffapi.StaffInvitationsReissueOperation:               staffpermission.StaffInvitationsCreate,
	staffapi.StaffInvitationsCancelOperation:                staffpermission.StaffInvitationsCancel,
	staffapi.StaffMembersListOperation:                      staffpermission.StaffMembersRead,
	staffapi.StaffMembersGrantOperation:                     staffpermission.StaffGrantsGrant,
	staffapi.StaffMembersRevokeOperation:                    staffpermission.StaffGrantsRevoke,
	staffapi.StaffMembersDisableOperation:                   staffpermission.StaffMembersDisable,
	staffapi.StaffInstanceGetWriteOptionsOperation:          staffpermission.InstanceSettingsWrite,
	staffapi.StaffInstanceGetStateOperation:                 staffpermission.InstanceSettingsRead,
	staffapi.StaffInstancePreviewTelemetryReportOperation:   staffpermission.InstanceSettingsRead,
	staffapi.StaffInstanceSetTelemetryOperation:             staffpermission.InstanceSettingsWrite,
	staffapi.StaffInstanceAcknowledgeNoticeOperation:        staffpermission.InstanceSettingsWrite,
	staffapi.StaffInstanceSetDefaultSendCapOperation:        staffpermission.InstanceSettingsWrite,
	staffapi.StaffInstanceClearDefaultSendCapOperation:      staffpermission.InstanceSettingsWrite,
	staffapi.StaffInstanceGetActivityDestinationOperation:   staffpermission.InstanceActivityDestinationWrite,
	staffapi.StaffInstanceListActivityWorkspacesOperation:   staffpermission.InstanceActivityDestinationWrite,
	staffapi.StaffInstanceSetActivityDestinationOperation:   staffpermission.InstanceActivityDestinationWrite,
	staffapi.StaffInstanceClearActivityDestinationOperation: staffpermission.InstanceActivityDestinationWrite,
	staffapi.StaffInstanceListAuditEntriesOperation:         staffpermission.InstanceAuditLogRead,
	staffapi.StaffSignupItemsListOperation:                  staffpermission.SignupItemsRead,
	staffapi.StaffSignupItemsGetOperation:                   staffpermission.SignupItemsRead,
	staffapi.StaffSignupItemsListVersionsOperation:          staffpermission.SignupItemsRead,
	staffapi.StaffSignupItemsCreateOperation:                staffpermission.SignupItemsWrite,
	staffapi.StaffSignupItemsReorderOperation:               staffpermission.SignupItemsWrite,
	staffapi.StaffSignupItemsUpdateOperation:                staffpermission.SignupItemsWrite,
	staffapi.StaffSignupItemsDeleteOperation:                staffpermission.SignupItemsWrite,
	staffapi.StaffSignupItemsSaveDraftOperation:             staffpermission.SignupItemsWrite,
	staffapi.StaffSignupItemsPublishOperation:               staffpermission.SignupItemsWrite,
}
