# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Why an endpoint is off. A closed set: `owner` (a member turned it off), `gone` (thereceiver answered 410 Gone) and `persistent_failure` (deliveries failed for longerthan the window). Absent while the endpoint is enabled.
      WebhookDisabledReason = {
        Owner: "owner",
        Gone: "gone",
        Persistent_failure: "persistent_failure"
      }.freeze
    end
  end
end
