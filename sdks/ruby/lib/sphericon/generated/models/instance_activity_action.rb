# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Instance activity actions recorded in the Workspace selected by Staff.Only the Instance can write these actions. They enter the Activity Workspace as ordinaryEvents and pass through its usual Rule, Automation and Webhook checks.
      InstanceActivityAction = {
        Instance_activitySignup_started: "instance_activity.signup_started",
        Instance_activityEmail_confirmed: "instance_activity.email_confirmed",
        Instance_activityWorkspace_created: "instance_activity.workspace_created",
        Instance_activitySending_domain_verified: "instance_activity.sending_domain_verified",
        Instance_activityAutomation_created: "instance_activity.automation_created",
        Instance_activityAutomation_published: "instance_activity.automation_published",
        Instance_activityBroadcast_created: "instance_activity.broadcast_created",
        Instance_activityBroadcast_sending_started: "instance_activity.broadcast_sending_started"
      }.freeze
    end
  end
end
