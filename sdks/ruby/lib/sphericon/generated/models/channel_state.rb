# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # A Destination's standing on its Channel as a Broadcast meets it (ADR 0213): `none` without aDestination on the Channel, `may_receive` where a Broadcast reaches it, `needs_confirmation` wherethe Channel asks a Confirmation it has not given, `opted_out` where it opted out of everything orof Broadcasts, and `suppressed` where a Suppression stands. An opt-out of one Automation leaves it`may_receive`. On Telegram a Contact reads as the chat that fares best.
      ChannelState = {
        None: "none",
        May_receive: "may_receive",
        Needs_confirmation: "needs_confirmation",
        Opted_out: "opted_out",
        Suppressed: "suppressed"
      }.freeze
    end
  end
end
