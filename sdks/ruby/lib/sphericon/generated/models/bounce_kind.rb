# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # The kind of a bounce: `sender` is a Sender rejection, the receiving side refusing the sender or the message rather than the address
      BounceKind = {
        Hard: "hard",
        Soft: "soft",
        Sender: "sender"
      }.freeze
    end
  end
end
