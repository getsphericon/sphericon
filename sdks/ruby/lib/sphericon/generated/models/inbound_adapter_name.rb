# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # The Inbound adapter names, as an Integration's provider lists the ones it takes
      InboundAdapterName = {
        Ses: "ses",
        Postmark: "postmark",
        Mailgun: "mailgun",
        Twilio: "twilio",
        Generic: "generic",
        Telegram: "telegram"
      }.freeze
    end
  end
end
