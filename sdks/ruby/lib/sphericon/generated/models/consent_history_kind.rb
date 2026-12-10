# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # What a fact of a Destination's Consent history is (ADR 0141): a Confirmation given, an opt-out of a Sending source, a return to one, a Suppression made or lifted, and an Engagement tracking consent granted or denied
      ConsentHistoryKind = {
        Confirmed: "confirmed",
        Opted_out: "opted_out",
        Returned: "returned",
        Suppressed: "suppressed",
        Suppression_lifted: "suppression_lifted",
        Tracking_granted: "tracking_granted",
        Tracking_denied: "tracking_denied"
      }.freeze
    end
  end
end
