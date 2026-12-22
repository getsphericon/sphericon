# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # How an attempt was made: `schedule` (the delivery's own attempt or a retry of it), `redelivery` (a kept delivery sent again on request) or `test` (a sample event sent on request).
      WebhookAttemptOrigin = {
        Schedule: "schedule",
        Redelivery: "redelivery",
        Test: "test"
      }.freeze
    end
  end
end
