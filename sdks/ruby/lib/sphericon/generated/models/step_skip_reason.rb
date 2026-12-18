# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Why a Step is skipped: a send's reasons (SkippedReason's, under the same values), an Enroll step's, a Set field step's and a Notify step's.
      StepSkipReason = {
        Suppressed: "suppressed",
        Unsubscribed_everything: "unsubscribed_everything",
        Unsubscribed_source: "unsubscribed_source",
        Control_group: "control_group",
        Unconfirmed: "unconfirmed",
        No_destination: "no_destination",
        Contact_erased: "contact_erased",
        No_local_time: "no_local_time",
        Frequency_cap: "frequency_cap",
        No_enrollment_key: "no_enrollment_key",
        Cycle: "cycle",
        Active_enrollment: "active_enrollment",
        Once: "once",
        Cooldown: "cooldown",
        Enrollment_ceiling: "enrollment_ceiling",
        Inactive_target: "inactive_target",
        Date_trigger: "date_trigger",
        No_property: "no_property",
        Type_mismatch: "type_mismatch",
        No_field: "no_field",
        No_members: "no_members",
        No_system_sender: "no_system_sender",
        Notify_cap: "notify_cap",
        Render_failed: "render_failed"
      }.freeze
    end
  end
end
