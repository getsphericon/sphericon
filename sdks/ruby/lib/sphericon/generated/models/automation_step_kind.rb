# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # A Step's kind: its `type` in the automation.
      AutomationStepKind = {
        Apply_tag: "apply_tag",
        Remove_tag: "remove_tag",
        Enroll: "enroll",
        Http: "http",
        Notify: "notify",
        Set_field: "set_field",
        Record_opt_out: "record_opt_out",
        Email: "email",
        Telegram: "telegram",
        Sms: "sms",
        Wait: "wait",
        Wait_until: "wait_until",
        End_escaped: "end",
        Branch: "branch",
        Split: "split",
        Wait_for_event: "wait_for_event"
      }.freeze
    end
  end
end
