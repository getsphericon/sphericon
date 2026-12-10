# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Why a destination is on the suppression (do-not-send) list. An Unsubscribe is not asuppression: it is a separate, per-source opt-out.
      SuppressionReason = {
        Bounce: "bounce",
        Soft_bounce_run: "soft_bounce_run",
        Complaint: "complaint",
        Manual: "manual"
      }.freeze
    end
  end
end
