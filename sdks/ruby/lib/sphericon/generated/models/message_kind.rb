# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # What asked for the message. Open: a client accepts a value it does not know.
      MessageKind = {
        Broadcast: "broadcast",
        Automation: "automation",
        Transactional: "transactional",
        Confirmation: "confirmation",
        Preference: "preference"
      }.freeze
    end
  end
end
