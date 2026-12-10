# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # SES's status of a custom MAIL FROM domain: whether it found the domain's MX record
      MailFromStatus = {
        Pending: "pending",
        Success: "success",
        Failed: "failed",
        Temporary_failure: "temporary_failure"
      }.freeze
    end
  end
end
