# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # The structure that an Automation author may want to review before publishing (ADR 0285)
      AutomationStructuralWarningCode = {
        Purchase_ending_missing: "purchase_ending_missing",
        Send_before_wait: "send_before_wait",
        Repeat_order_skipped: "repeat_order_skipped"
      }.freeze
    end
  end
end
