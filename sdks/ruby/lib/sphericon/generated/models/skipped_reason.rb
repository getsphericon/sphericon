# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Why an Outbound message was Skipped: final for its Destination, never retried. The first fiveare Send-eligibility's; a client switches over the list.
      SkippedReason = {
        Suppressed: "suppressed",
        Unsubscribed_everything: "unsubscribed_everything",
        Unsubscribed_source: "unsubscribed_source",
        Control_group: "control_group",
        Unconfirmed: "unconfirmed",
        No_destination: "no_destination",
        Contact_erased: "contact_erased",
        No_local_time: "no_local_time",
        Frequency_cap: "frequency_cap"
      }.freeze
    end
  end
end
