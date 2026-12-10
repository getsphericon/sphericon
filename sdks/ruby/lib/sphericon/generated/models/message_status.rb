# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Where the message is in its delivery
      MessageStatus = {
        Pending: "pending",
        Sent: "sent",
        Delivered: "delivered",
        Bounced: "bounced",
        Skipped: "skipped",
        Failed: "failed"
      }.freeze
    end
  end
end
