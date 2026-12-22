# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # What to do about a failure: try again, authorize the Connection again, or wait.
      SyncRunAction = {
        Retry_escaped: "retry",
        Authorize: "authorize",
        Wait: "wait"
      }.freeze
    end
  end
end
