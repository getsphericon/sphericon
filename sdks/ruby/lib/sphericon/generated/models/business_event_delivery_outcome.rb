# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Outcome of one verified Business event delivery.
      BusinessEventDeliveryOutcome = {
        Ignored: "ignored",
        Pending: "pending",
        Applied: "applied",
        Conflict: "conflict",
        Invalid: "invalid",
        Failed: "failed",
        Discarded: "discarded"
      }.freeze
    end
  end
end
