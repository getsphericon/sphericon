# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # The Provider's status of a custom MAIL FROM domain, independent of the app's DNS check
      MailFromStatus = {
        Pending: "pending",
        Success: "success",
        Failed: "failed",
        Temporary_failure: "temporary_failure"
      }.freeze
    end
  end
end
