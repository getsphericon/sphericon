# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Outcome of one verified store order delivery.
      StoreOrderEventOutcome = {
        Pending: "pending",
        Applied: "applied",
        Conflict: "conflict",
        Invalid: "invalid",
        Failed: "failed"
      }.freeze
    end
  end
end
