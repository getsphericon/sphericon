# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Where a Broadcast is in its sending
      BroadcastSendState = {
        Draft: "draft",
        Scheduled: "scheduled",
        Sending: "sending",
        Sent: "sent",
        Failed: "failed",
        Cancelled: "cancelled"
      }.freeze
    end
  end
end
