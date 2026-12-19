# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # A capability an installed adapter offers.
      ProviderCapability = {
        EventSource: "eventSource",
        CommerceSync: "commerceSync",
        BusinessEvents: "businessEvents",
        SmsSend: "smsSend",
        DeliveryCallbacks: "deliveryCallbacks",
        SmsCallbackSetup: "smsCallbackSetup",
        TelegramBot: "telegramBot",
        EmailSend: "emailSend",
        HttpApiGuide: "httpApiGuide"
      }.freeze
    end
  end
end
