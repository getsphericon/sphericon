# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Lifecycle status. Broadcasts created here are always drafts.
      BroadcastStatus = {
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
