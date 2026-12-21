namespace Sphericon;

/** Instance activity actions recorded in the Workspace selected by Staff.
 * Only the Instance can write these actions. They enter the Activity Workspace as ordinary
 * Events and pass through its usual Rule, Automation and Webhook checks.
 */
enum InstanceActivityAction {
  signup_started: "instance_activity.signup_started",
  email_confirmed: "instance_activity.email_confirmed",
  workspace_created: "instance_activity.workspace_created",
  sending_domain_verified: "instance_activity.sending_domain_verified",
  automation_created: "instance_activity.automation_created",
  automation_published: "instance_activity.automation_published",
  broadcast_created: "instance_activity.broadcast_created",
  broadcast_sending_started: "instance_activity.broadcast_sending_started",
}
