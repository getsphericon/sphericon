# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # How it ended; a skipped Action is an expected outcome, not an error
      RuleActionStatus = {
        Succeeded: "succeeded",
        Failed: "failed",
        Skipped: "skipped",
        Pending: "pending"
      }.freeze
    end
  end
end
