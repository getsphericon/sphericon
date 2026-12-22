# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # The part of the product that asked for a send: the kind of its Outbound message, or a Test send
      MessageSurface = {
        Broadcast: "broadcast",
        Automation: "automation",
        Transactional: "transactional",
        Confirmation: "confirmation",
        Test: "test",
        Preference: "preference"
      }.freeze
    end
  end
end
