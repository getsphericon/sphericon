import "../../../../typespec/lib/main.tsp";

namespace Sphericon;

/**
 * The Staff permissions the operation needs (ADR 0230), as `x-required-permissions`: the signed-in
 * Staff member must hold all of them. `#[]`: any signed-in Staff member may call it.
 */
extern dec requiresStaffPermissions(
  target: Reflection.Operation,
  permissions: valueof StaffPermission[]
);

/** An action granted directly to a Staff member on an Instance resource. */
enum StaffPermission {
  instanceSettingsRead: "instance_settings.read",
  instanceSettingsWrite: "instance_settings.write",
  signupItemsRead: "signup_items.read",
  signupItemsWrite: "signup_items.write",
  instanceAuditLogRead: "instance_audit_log.read",
  instanceActivityDestinationWrite: "instance_activity_destination.write",
  signupSurveyRead: "signup_survey.read",
  jobsRead: "jobs.read",
  jobsRetry: "jobs.retry",
  jobsCancel: "jobs.cancel",
  jobsDelete: "jobs.delete",
  queuesWrite: "queues.write",
  workspacesRead: "workspaces.read",
  workspaceSendingSuspend: "workspace_sending.suspend",
  workspaceSendingResume: "workspace_sending.resume",
  workspaceHoldsWrite: "workspace_holds.write",
  workspaceSendCapsWrite: "workspace_send_caps.write",
  workspaceAbuseWrite: "workspace_abuse.write",
  workspaceAuditLogRead: "workspace_audit_log.read",
  staffInvitationsRead: "staff_invitations.read",
  staffInvitationsCreate: "staff_invitations.create",
  staffInvitationsCancel: "staff_invitations.cancel",
  staffMembersRead: "staff_members.read",
  staffMembersDisable: "staff_members.disable",
  staffGrantsGrant: "staff_grants.grant",
  staffGrantsRevoke: "staff_grants.revoke",
}
