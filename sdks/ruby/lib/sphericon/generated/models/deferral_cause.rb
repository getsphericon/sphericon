# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # What a Deferral waits for: the send is not consumed and goes through every check again when it is retried
      DeferralCause = {
        Provider_limit: "provider_limit",
        Send_cap: "send_cap",
        Provider: "provider",
        Sending_window: "sending_window",
        Frequency_cap: "frequency_cap"
      }.freeze
    end
  end
end
