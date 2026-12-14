# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Where a Message is in its delivery. Open: a client accepts a value it does not know.
      MessageDeliveryState = {
        Pending: "pending",
        Sent: "sent",
        Delivered: "delivered",
        Bounced: "bounced",
        Skipped: "skipped",
        Failed: "failed",
        Unconfirmed: "unconfirmed"
      }.freeze
    end
  end
end
