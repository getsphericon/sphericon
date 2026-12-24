# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Where a Message is in its delivery: a send Step's states (`pending`, claimed and unanswered;`sent`, accepted by the provider; `skipped`, see `skippedReason`; `failed`, see `failure`;`unconfirmed`) and the provider's reports. `unconfirmed` is final: the provider's answer nevercame, so the message may or may not have gone out; the app never sends it again, it countsagainst every send limit as a sent message does, and a client may send it again with a new`Idempotency-Key`. Open: a client accepts a value it does not know.
      MessageDeliveryState = {
        Pending: "pending",
        Sent: "sent",
        Skipped: "skipped",
        Failed: "failed",
        Unconfirmed: "unconfirmed",
        Delivered: "delivered",
        Bounced: "bounced",
        Undelivered: "undelivered"
      }.freeze
    end
  end
end
