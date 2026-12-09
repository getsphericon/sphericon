# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # The surface that asked for the send a Captured message belongs to
      CapturedMessageSurface = {
        Broadcast: "broadcast",
        Automation: "automation",
        Transactional: "transactional",
        Confirmation: "confirmation",
        Test: "test"
      }.freeze
    end
  end
end
