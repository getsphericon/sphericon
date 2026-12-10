# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # A Channel whose messages track opens and clicks, so a Destination on it can consent to being tracked (ADR 0120)
      EngagementTrackingChannel = {
        Email: "email",
        Sms: "sms",
        Telegram: "telegram"
      }.freeze
    end
  end
end
