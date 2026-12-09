# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # The Channel a Broadcast sends on, fixed when it is created (ADR 0080)
      BroadcastChannel = {
        Email: "email",
        Telegram: "telegram",
        Sms: "sms"
      }.freeze
    end
  end
end
