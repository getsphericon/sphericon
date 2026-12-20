# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Concrete sending provider
      IntegrationProvider = {
        Smtp: "smtp",
        Ses: "ses",
        Telegram: "telegram",
        Generic: "generic"
      }.freeze
    end
  end
end
