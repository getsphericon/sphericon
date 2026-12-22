# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Why a send is held (a Hold). A hold is reversible and not a failure: a held Broadcast keeps itsstatus and its remaining recipients send once it lifts, and an Automation's email steps wait.
      HoldReason = {
        Workspace_suspended: "workspace_suspended",
        Workspace_pending_deletion: "workspace_pending_deletion",
        Staff_hold: "staff_hold",
        No_integration: "no_integration",
        No_connection: "no_connection",
        Unverified_domain: "unverified_domain",
        Provider_stopped: "provider_stopped",
        Provider_refused: "provider_refused",
        Settings_unusable: "settings_unusable",
        High_bounces: "high_bounces",
        Content_refused: "content_refused"
      }.freeze
    end
  end
end
