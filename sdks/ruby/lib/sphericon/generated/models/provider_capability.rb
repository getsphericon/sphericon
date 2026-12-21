# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # A capability an installed adapter offers.
      ProviderCapability = {
        SmsSend: "smsSend",
        DeliveryCallbacks: "deliveryCallbacks",
        HookSetup: "hookSetup",
        TelegramBot: "telegramBot",
        EmailSend: "emailSend"
      }.freeze
    end
  end
end
