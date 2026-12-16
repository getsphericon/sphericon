# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Concrete sending provider
      IntegrationProvider = {
        Smtp: "smtp",
        Ses: "ses",
        Inbox: "inbox",
        Telegram: "telegram",
        Twilio: "twilio",
        SmsHttp: "smsHttp"
      }.freeze
    end
  end
end
